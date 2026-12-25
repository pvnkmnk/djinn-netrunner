package api

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/pvnkmnk/netrunner/backend/internal/config"
	"github.com/pvnkmnk/netrunner/backend/internal/database"
	"github.com/pvnkmnk/netrunner/backend/internal/services"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	SessionCookie = "session_id"
	SessionTTL    = 7 * 24 * time.Hour
	BcryptCost    = 12
)

type AuthHandler struct {
	db *gorm.DB

	// passwordHasher is a test seam; nil uses bcrypt.GenerateFromPassword.
	passwordHasher func([]byte, int) ([]byte, error)

	// bootstrapAdminEmail is the address configured as BOOTSTRAP_ADMIN_EMAIL.
	// Registration still hardcodes the user role; this is applied immediately
	// afterwards by services.BootstrapAdmin, which owns the promotion and its
	// one-way bookkeeping. The bootstrap at boot covers accounts that already
	// exist, so without this hook an operator who sets the address before
	// registering would never become an admin.
	bootstrapAdminEmail string

	// bootstrapAdminSecret is BOOTSTRAP_ADMIN_SECRET: the out-of-band proof that
	// the operator meant this promotion for that person. Registration is the one
	// place a stranger can present it, so it is checked here. Empty means the
	// bootstrap is off, and then no code is accepted at all.
	bootstrapAdminSecret string

	// minPasswordLength is the floor registration enforces. Zero means the
	// package default, so a zero-valued handler - which every test that builds
	// one as a struct literal produces - still enforces a policy rather than
	// silently accepting anything.
	minPasswordLength int
}

// DefaultMinPasswordLength is the floor used when nothing is configured.
// Aliased rather than restated: config.ValidatePassword is the single source of
// truth for both bounds, and all three password-accepting routes call it.
const DefaultMinPasswordLength = config.DefaultMinPasswordLength

// NewAuthHandlerWithPolicy returns a handler that enforces minLength at
// registration, and arms the bootstrap with the configured address and secret.
// Pass 0 for DefaultMinPasswordLength.
func NewAuthHandlerWithPolicy(db *gorm.DB, bootstrapAdminEmail, bootstrapAdminSecret string, minLength int) *AuthHandler {
	if minLength < 1 {
		minLength = DefaultMinPasswordLength
	}
	return &AuthHandler{
		db:                   db,
		bootstrapAdminEmail:  bootstrapAdminEmail,
		bootstrapAdminSecret: bootstrapAdminSecret,
		minPasswordLength:    minLength,
	}
}

func NewAuthHandler(db *gorm.DB) *AuthHandler {
	return &AuthHandler{db: db}
}

func (h *AuthHandler) hashRegistrationPassword(password string) ([]byte, error) {
	if h.passwordHasher != nil {
		return h.passwordHasher([]byte(password), BcryptCost)
	}
	return bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
}

// NewAuthHandlerWithBootstrapAdmin returns a handler that promotes the account
// registered with bootstrapAdminEmail to admin, but only when the registration
// also presents bootstrapAdminSecret. Both are required to arm the bootstrap:
// the address names the account, the secret proves the operator meant it, and
// with an empty secret nothing is promoted at all.
func NewAuthHandlerWithBootstrapAdmin(db *gorm.DB, bootstrapAdminEmail, bootstrapAdminSecret string) *AuthHandler {
	return &AuthHandler{db: db, bootstrapAdminEmail: bootstrapAdminEmail, bootstrapAdminSecret: bootstrapAdminSecret}
}

// Register handles user registration
func (h *AuthHandler) Register(c fiber.Ctx) error {
	var payload struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		// EnrollmentCode is the operator's BOOTSTRAP_ADMIN_SECRET, presented to
		// claim the configured admin account. Both encodings are tagged: the
		// browser posts JSON, and a form poster has to work too.
		EnrollmentCode string `json:"enrollment_code" form:"enrollment_code"`
	}

	if err := c.Bind().Body(&payload); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	if payload.Email == "" || payload.Password == "" {
		return c.Status(400).JSON(fiber.Map{"error": "email and password are required"})
	}

	// Enforced here, on the server, and the message names the limit: the
	// playtest registered with a three-character password, got a 201 and a
	// session, and nothing in the product ever said a floor existed. A browser
	// hint is not a policy, and this endpoint is reachable by anything.
	//
	// Both bounds come from config.ValidatePassword -- the same call the two
	// admin routes make, so the three cannot drift apart. It lives there
	// because the floor is in runes and the ceiling is in bytes, and a policy
	// whose two halves are counted in different units is easy to get wrong when
	// it is copy-pasted between handlers.
	//
	// Checked BEFORE the duplicate lookup, so the answer depends only on the
	// request and never on whether the account exists: registration must stay
	// enumeration-safe.
	if v := config.ValidatePassword(payload.Password, h.minPasswordLength); v != nil {
		return c.Status(400).JSON(v.JSON())
	}

	// Validate and normalize email format using net/mail.ParseAddress (RFC 5322)
	addr, err := mail.ParseAddress(payload.Email)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid email format"})
	}
	payload.Email = strings.ToLower(strings.TrimSpace(addr.Address))

	// Every valid registration does the same expensive password-hashing work
	// before account lookup, so the duplicate path does not skip bcrypt cost 12.
	hashedPassword, err := h.hashRegistrationPassword(payload.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to hash password"})
	}

	// Check if user exists — return the same response to prevent user enumeration.
	// Use case/whitespace-insensitive matching for legacy non-normalized data.
	var existing database.User
	if err := h.db.Where("LOWER(TRIM(email)) = ?", payload.Email).First(&existing).Error; err == nil {
		slog.Info("Duplicate registration attempt", "email", payload.Email, "ip", c.IP())
		return c.Status(201).JSON(fiber.Map{"status": "ok"})
	}

	user := database.User{
		Email:        payload.Email,
		PasswordHash: string(hashedPassword),
		Role:         "user", // Hardcoded to prevent privilege escalation during registration
	}

	// The lookup above can race with another registration. Let the unique email
	// index arbitrate atomically and treat its conflict as the same acknowledgement.
	result := h.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "email"}},
		DoNothing: true,
	}).Create(&user)
	if result.Error != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to create user"})
	}
	if result.RowsAffected == 0 {
		slog.Info("Duplicate registration attempt", "email", payload.Email, "ip", c.IP())
		return c.Status(201).JSON(fiber.Map{"status": "ok"})
	}

	// A correct enrollment code is recorded on the account, whatever address it
	// registered with. That record is the proof the boot-time trigger requires,
	// and registration is the only place it can come from - a boot has no code
	// to compare, so it promotes on the account's word or not at all.
	//
	// Compared through services so the check stays constant-time, and so an
	// unconfigured secret matches nothing: a disabled bootstrap must not read as
	// "any code will do".
	enrolled := services.VerifyBootstrapSecret(payload.EnrollmentCode, h.bootstrapAdminSecret)
	if enrolled {
		if err := services.MarkBootstrapEnrolled(h.db, user.ID); err != nil {
			// Not fatal: the account exists and is usable, and a later registration
			// or boot can establish the proof again.
			slog.Error("Failed to record the enrollment proof",
				"email", user.Email, "error", err)
		}
	}

	// An operator who configured BOOTSTRAP_ADMIN_EMAIL before registering is
	// promoted as soon as the account exists - but ONLY when this registration
	// also presented the matching enrollment secret. Failure here must not fail
	// the registration: the account is already created and usable, and the
	// proof just recorded lets the next boot finish the promotion.
	//
	// The secret is what makes the address insufficient on its own. Promoting on
	// the address alone handed the admin role to whoever registered it first,
	// which needs no proof of control of the mailbox and no knowledge beyond an
	// address that is usually published.
	if enrolled && h.bootstrapAdminEmail != "" &&
		services.NormalizeBootstrapEmail(h.bootstrapAdminEmail) == user.Email {
		result, err := services.BootstrapAdmin(h.db, h.bootstrapAdminEmail)
		if err != nil {
			slog.Error("Bootstrap admin failed during registration",
				"email", user.Email, "error", err)
		} else {
			services.LogBootstrapResult(result)
		}
	}

	return c.Status(201).JSON(fiber.Map{"status": "ok"})
}

// Login handles user login
func (h *AuthHandler) Login(c fiber.Ctx) error {
	var payload struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.Bind().Body(&payload); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	// Normalize email before DB lookup
	addr, err := mail.ParseAddress(payload.Email)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}
	payload.Email = strings.ToLower(strings.TrimSpace(addr.Address))

	var user database.User
	// Use case/whitespace-insensitive match for transitional safety with legacy non-normalized data.
	if err := h.db.Where("LOWER(TRIM(email)) = ? AND disabled_at IS NULL", payload.Email).First(&user).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(payload.Password)); err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	// Create session
	sessionID, err := generateSessionID()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to generate session id"})
	}

	expiresAt := time.Now().Add(SessionTTL)
	session := database.Session{
		SessionID: sessionID,
		UserID:    user.ID,
		ExpiresAt: expiresAt,
		IP:        c.IP(),
		UserAgent: c.Get("User-Agent"),
	}

	if err := h.db.Create(&session).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to create session"})
	}

	// Update last login
	now := time.Now()
	h.db.Model(&user).Update("last_login_at", &now)

	// Set cookie with security best practices
	// SECURITY: SameSite=Strict prevents CSRF (no cross-site top-level GET navigations)
	// Secure flag set dynamically: false for local HTTP dev, true for HTTPS behind Caddy.
	// Fiber v3: c.Scheme() reads X-Forwarded-Proto when TrustProxy is on (see the
	// TrustProxyConfig allowlist in cmd/server/main.go), while c.Protocol() is the wire
	// protocol ("HTTP/1.1") -- under v2 Protocol() returned the scheme, so this matched.
	secure := c.Scheme() == "https"
	c.Cookie(&fiber.Cookie{
		Name:     SessionCookie,
		Value:    sessionID,
		Expires:  expiresAt,
		HTTPOnly: true,
		Secure:   secure,
		SameSite: "Strict",
		Path:     "/",
	})

	// Return JSON for API requests, HTML redirect for browser form submissions
	acceptHeader := c.Get("Accept")
	if strings.Contains(acceptHeader, "application/json") || strings.Contains(acceptHeader, "application/*+json") {
		return c.JSON(fiber.Map{"status": "ok"})
	}
	return c.Redirect().Status(302).To("/")
}

// Logout handles user logout
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	sessionID := c.Cookies(SessionCookie)
	if sessionID != "" {
		h.db.Where("session_id = ?", sessionID).Delete(&database.Session{})
	}

	c.ClearCookie(SessionCookie)

	// The sign-out control is a plain form post, so a browser must be sent to
	// the signed-out dashboard it will actually render. This decision is
	// wantsHTMLPage alone, not shouldRenderPage: the route lives under /api,
	// but its browser caller is the chrome of the page you are standing on,
	// and the criterion is that a person ends up back at the signed-out
	// dashboard. API and htmx callers still get the JSON acknowledgement.
	if wantsHTMLPage(c) {
		return c.Redirect().Status(fiber.StatusFound).To("/")
	}
	return c.JSON(fiber.Map{"status": "ok"})
}

func (h *AuthHandler) GetDB() *gorm.DB {
	return h.db
}

// OptionalAuthMiddleware loads user context when a valid session exists but
// does not reject unauthenticated requests. Use on routes that serve both
// authenticated and guest visitors (e.g. the dashboard landing page).
func (h *AuthHandler) OptionalAuthMiddleware(c fiber.Ctx) error {
	sessionID := c.Cookies(SessionCookie)
	if sessionID == "" {
		return c.Next()
	}

	if user, ok := h.authenticatedUser(sessionID); ok {
		c.Locals("user", user)
	}
	return c.Next()
}

// AuthMiddleware protects routes.
//
// A browser asking for a page is redirected to sign-in with the page it wanted
// remembered, so a bookmark, a refresh or a shared deep link lands on the login
// page and returns to where it was going. Everything else - the JSON API,
// Subsonic, htmx fragments - keeps the 401 JSON body it has always returned.
func (h *AuthHandler) AuthMiddleware(c fiber.Ctx) error {
	sessionID := c.Cookies(SessionCookie)
	if sessionID == "" {
		return h.rejectUnauthenticated(c)
	}

	user, ok := h.authenticatedUser(sessionID)
	if !ok {
		return h.rejectUnauthenticated(c)
	}

	// Store user in context
	c.Locals("user", user)
	return c.Next()
}

// Me returns the authenticated management principal and the expiry of the
// session presented in the session cookie. Credentials and session material
// are deliberately not part of this response.
func (h *AuthHandler) Me(c fiber.Ctx) error {
	user, ok := currentUserFromLocals(c)
	if !ok {
		return writeAPIError(c, fiber.StatusUnauthorized, "unauthorized", "not authenticated")
	}
	var session database.Session
	err := h.db.Where("session_id = ? AND user_id = ? AND expires_at > ?", c.Cookies(SessionCookie), user.ID, time.Now()).First(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return writeAPIError(c, fiber.StatusUnauthorized, "unauthorized", "not authenticated")
	}
	if err != nil {
		// A connection or query fault is not a signed-out session: a 401 here
		// tells a contract-following client to log in again while the account
		// is fine and the database is not.
		slog.Error("auth me: session lookup failed", "error", err)
		return writeAPIError(c, fiber.StatusInternalServerError, "internal_error", "session lookup failed")
	}
	return c.JSON(fiber.Map{
		"id":         user.ID,
		"email":      user.Email,
		"role":       user.Role,
		"expires_at": session.ExpiresAt,
	})
}

// authenticatedUser resolves a live session to an enabled principal. A
// disabled account invalidates all of its sessions without requiring a
// cleanup sweep, so every request observes the account state immediately.
func (h *AuthHandler) authenticatedUser(sessionID string) (database.User, bool) {
	var user database.User
	err := h.db.Joins("JOIN sessions ON sessions.user_id = users.id").
		Where("sessions.session_id = ? AND sessions.expires_at > ? AND users.disabled_at IS NULL", sessionID, time.Now()).
		First(&user).Error
	return user, err == nil
}

// rejectUnauthenticated answers a request that has no valid session.
func (h *AuthHandler) rejectUnauthenticated(c fiber.Ctx) error {
	if shouldRenderPage(c) {
		return redirectToSignIn(c)
	}
	return writeAPIError(c, fiber.StatusUnauthorized, "unauthorized", "not authenticated")
}

func generateSessionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
