package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/pvnkmnk/netrunner/backend/internal/database"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

// setupTestDBForAuth creates an in-memory SQLite database for complete test isolation
func setupTestDBForAuth(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	database.Migrate(db)
	return db
}

func TestRegister_ReturnsSameCreatedResponseWithoutSessionCookie(t *testing.T) {
	db := setupTestDBForAuth(t)
	app := fiber.New()
	handler := NewAuthHandler(db)
	hashCalls := 0
	handler.passwordHasher = func(password []byte, cost int) ([]byte, error) {
		hashCalls++
		assert.Equal(t, BcryptCost, cost)
		assert.Equal(t, "correct-horse-battery-staple", string(password))
		return []byte("test-password-hash"), nil
	}
	app.Post("/register", handler.Register)

	body, err := json.Marshal(map[string]string{
		"email":    "register-no-session@example.com",
		"password": "correct-horse-battery-staple",
	})
	if !assert.NoError(t, err) {
		return
	}

	var firstResponseBody []byte
	for attempt := 0; attempt < 2; attempt++ {
		req := httptest.NewRequest("POST", "/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if !assert.NoError(t, err) {
			return
		}
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		assert.Empty(t, resp.Header.Values("Set-Cookie"))

		responseBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !assert.NoError(t, err) {
			return
		}
		if attempt == 0 {
			firstResponseBody = append([]byte(nil), responseBody...)
		} else {
			assert.Equal(t, firstResponseBody, responseBody, "new and already-registered emails should receive the same response")
		}

		decoder := json.NewDecoder(bytes.NewReader(responseBody))
		var response map[string]string
		if !assert.NoError(t, decoder.Decode(&response)) {
			return
		}
		assert.Equal(t, map[string]string{"status": "ok"}, response)

		var trailing any
		assert.ErrorIs(t, decoder.Decode(&trailing), io.EOF)
	}
	assert.Equal(t, 2, hashCalls, "new and duplicate registrations must both perform password hashing")
}

func TestRegister_ConcurrentEmailInsertRaceReturnsCreatedWithoutSessionCookie(t *testing.T) {
	db := setupTestDBForAuth(t)
	const email = "registration-race@example.com"
	competitorInserted := false
	var competitorInsertErr error
	callbackName := "test:registration-race-insert"
	err := db.Callback().Query().After("gorm:query").Register(callbackName, func(tx *gorm.DB) {
		if competitorInserted || tx.Statement.Table != "users" || tx.RowsAffected != 0 {
			return
		}
		competitorInserted = true
		competitorInsertErr = db.Create(&database.User{
			Email:        email,
			PasswordHash: "competing-hash",
			Role:         "user",
		}).Error
	})
	if !assert.NoError(t, err) {
		return
	}
	t.Cleanup(func() { _ = db.Callback().Query().Remove(callbackName) })

	handler := NewAuthHandler(db)
	handler.passwordHasher = func([]byte, int) ([]byte, error) {
		return []byte("registration-hash"), nil
	}
	app := fiber.New()
	app.Post("/register", handler.Register)
	body, err := json.Marshal(map[string]string{
		"email":    email,
		"password": "correct-horse-battery-staple",
	})
	if !assert.NoError(t, err) {
		return
	}
	req := httptest.NewRequest("POST", "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if !assert.NoError(t, err) {
		return
	}
	defer resp.Body.Close()
	assert.True(t, competitorInserted, "the test must insert a competing account after the duplicate lookup")
	assert.NoError(t, competitorInsertErr)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Empty(t, resp.Header.Values("Set-Cookie"))
	var response map[string]string
	assert.NoError(t, json.NewDecoder(resp.Body).Decode(&response))
	assert.Equal(t, map[string]string{"status": "ok"}, response)
	var count int64
	assert.NoError(t, db.Model(&database.User{}).Count(&count).Error)
	assert.Equal(t, int64(1), count, "the competing registration should be the only user row")
}

func TestAuthFlow(t *testing.T) {
	db := setupTestDBForAuth(t)
	app := fiber.New()
	auth := NewAuthHandler(db)

	app.Post("/register", auth.Register)
	app.Post("/login", auth.Login)
	app.Get("/protected", auth.AuthMiddleware, func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	// Use UUID-based email for test isolation
	email := "test-" + uuid.New().String() + "@example.com"
	password := "correct-horse-battery-staple"

	// 1. Register
	regPayload := map[string]string{
		"email":    email,
		"password": password,
	}
	body, _ := json.Marshal(regPayload)
	req := httptest.NewRequest("POST", "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	assert.Equal(t, 201, resp.StatusCode)

	// 2. Login
	loginPayload := map[string]string{
		"email":    email,
		"password": password,
	}
	body, _ = json.Marshal(loginPayload)
	req = httptest.NewRequest("POST", "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	assert.Equal(t, 302, resp.StatusCode)

	// Extract cookie
	var cookieStr string
	for _, c := range resp.Cookies() {
		if c.Name == SessionCookie {
			cookieStr = c.Value
		}
	}
	assert.NotEmpty(t, cookieStr)

	// 3. Protected
	req = httptest.NewRequest("GET", "/protected", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookie, Value: cookieStr})
	resp, _ = app.Test(req)
	assert.Equal(t, 200, resp.StatusCode)
}
