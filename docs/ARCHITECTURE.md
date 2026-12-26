# Djinn NETRUNNER — Architecture & Contracts

This document defines the runtime contracts and invariants for NETRUNNER, especially the worker/DB correctness model.

## Services
- **caddy**: Edge proxy and TLS termination.
- **PostgreSQL**: System-of-record for jobs, logs, metadata, and concurrency primitives, and the database this project develops and verifies against (ADR 0004). **SQLite (WAL)** backs the reduced-capability NetrunnerLite edition.
- **ops-web (Go/Fiber)**: Management API + server-rendered templates + HTMX UI; WebSockets for console streaming (fanout filtered by job_id subscription, Phase 8).
- **ops-worker (Go)**: Background job orchestrator with native goroutine concurrency, heartbeats, and reaper.
- **slskd**: Acquisition daemon with bounded download slots.

## Core Services (Go)
The worker orchestrates multiple specialized services:
- **WatchlistService**: Manages automated discovery sources (Spotify, RSS, Last.fm, Discogs, local files).
- **ArtistTrackingService**: Monitors artists for new releases via MusicBrainz.
- **ReleaseMonitorService**: Periodic background task that checks monitored artists for new releases.
- **AcquisitionHandler**: Processes acquisition jobs - downloads files via slskd, enriches with metadata.
- **ScannerService**: Scans and indexes local music library, extracts metadata and AcoustID fingerprints.
- **MusicBrainzService**: Client for MusicBrainz API with caching.
- **AcoustIDService**: Audio fingerprinting lookup (Chromaprint/fpcalc) for metadata enrichment.
- **CacheService**: Persistent shadow cache for external API responses (MusicBrainz/Spotify/AcoustID).
- **NotificationService**: Webhook and SMTP email dispatcher for job completion events and quota warnings.
- **DiskQuotaService**: Calculates library disk usage and checks quota thresholds.
- **SlskdService**: Client wrapper for the slskd daemon (Soulseek download API).
- **SpotifyService**: Spotify client with background token refresh and caching.
- **DiscogsService**: Discogs API client for cover art, genre, and year enrichment.
- **GonicClient**: Subsonic API client for library streaming.
- **NavidromeClient**: Alternative Subsonic-compatible client with scan trigger fallback.
- **ProfileService**: Manages quality profile CRUD and defaults.
- **LyricsService**: Fetches synced/plain lyrics from LRCLIB for post-import enrichment.
- **TranscoderService**: Audio transcoding for format conversion post-import.
- **YtdlpService**: Direct download fallback when Soulseek acquisition is unavailable.

## Core Data Model
### Tables (minimum)
- **jobs**: Durable job records (state machine + execution metadata).
- **jobitems**: Durable units of work; MUST be created before execution (deterministic plan).
- **joblogs**: Append-only console lines for each job.
- **acquisitions**: Provenance and final-path record for imported items.
- **metadata_cache**: Persistent shadow cache for external API responses.
- **watchlists**: Automated discovery source configurations.
- **schedules**: Cron-based scheduling for the job a scope needs — a watchlist's `sync`, or a library's `scan`/`enrich`. The job type names the scope (`sync` → watchlist, `scan`/`enrich` → library), so exactly one of `watchlist_id`/`library_id` is set and the other is NULL.
- **monitored_artists**: Artist tracking configuration.
- **tracks**: Indexed local library tracks.

## API Endpoints
### Watchlists
- `GET /api/watchlists` - List all watchlists
- `POST /api/watchlists` - Create new watchlist
- `DELETE /api/watchlists/:id` - Delete watchlist
- `POST /api/watchlists/:id/sync` - Trigger manual sync

### Artists (Monitoring)
- `GET /api/artists` - List monitored artists
- `POST /api/artists` - Add artist to monitoring
- `DELETE /api/artists/:id` - Remove artist monitoring

### Schedules
A schedule has no owner of its own: it inherits one from the watchlist or library it runs against, which is also what a non-admin's list, toggle, edit and delete are filtered by.
- `GET /api/schedules` - List all schedules
- `POST /api/schedules` - Create schedule; `job_type` names the scope, so `sync` needs `watchlist_id` and `scan`/`enrich` need `library_id`. A pair the job type cannot use (a `scan` with a `watchlist_id`) is refused with the column it wanted rather than ignored.
- `PATCH /api/schedules/:id` - Update schedule (cron, timezone, enabled; the job type and its scope are not editable)
- `PATCH /api/schedules/:id/toggle` - Enable or disable, answering with the schedule card
- `DELETE /api/schedules/:id` - Delete schedule

### Dashboard
- `GET /` - Main dashboard (server-rendered)
- `GET /partials/stats` - Stats partial (HTMX)
- `GET /partials/watchlists` - Watchlists partial (HTMX)

### Console
- `GET /partials/console-jobs` - Options for `#console-job-picker`: the caller's queued and running jobs (an admin sees everyone's, capped at 25)
- `POST /console/attach` - Resolve the picked job, check ownership, and render the console region. Every refusal and every failure is a **200 that renders a partial** — htmx swaps only 2xx, so a 4xx would leave the pane naming whatever job it was attached to before.

## UI/UX Contract
- Authenticated routes and HTMX partial endpoints rely on `AuthMiddleware`-populated `c.Locals("user")` for authorization context.
- The UI remains server-rendered + HTMX-first; client JS is limited to modal flow, console controls, CSRF headers, and responsive nav toggling.
- Console and operations pages must remain keyboard-navigable with visible focus states and clear loading/empty/error feedback.

### WebSocket
- `WS /ws/jobs/:job_id` - Per-job log streaming (filtered to specific job)
- `WS /ws/events` - System-wide event stream (admin-only)

## Concurrency + Correctness Invariants
1. **Contention-Safe Claims**: Jobs and jobitems are claimed using `FOR UPDATE SKIP LOCKED` (PostgreSQL) or atomic status updates (NetrunnerLite's SQLite path) to prevent duplicate claims.
2. **Explicit Exclusivity**: Per-scope locks (file-based or DB-level advisory locks) prevent multiple workers from executing the same scope (e.g., syncing the same playlist) simultaneously.
3. **Deterministic Work Plans**: `jobitems` are created before execution; retries resume without re-deriving metadata.
4. **Fair Scheduling**: Round-robin task selection across active jobs to prevent starvation.
5. **Authoritative Heartbeats**: Running jobs update `heartbeat_at` frequently; the reaper uses this to detect and recover from worker crashes.
6. **Event-Driven Wakeup**: on PostgreSQL, `database.Migrate` installs the NOTIFY sender on every boot — a job entering `queued` publishes on `opswakeup` (the worker's `listenForWakeup`) and a `job_logs` insert on `opsevents` (the console's log fan-out). NetrunnerLite has no `NOTIFY` and polls on a 5-second loop. The `ops/db/init/02-functions.sql` bootstrap is documentation, not a live step.

## Agentic Interface (MCP)
NetRunner implements an embedded **Model Context Protocol (MCP)** server at `backend/cmd/agent`. This allows AI agents to:
- **Probe System**: Check connectivity and resource health (`probe_system`).
- **Manage Watchlists**: Add, list, or trigger sync on automated discovery sources (`add_watchlist`, `list_watchlists`, `sync_watchlist`).
- **Monitor Pipeline**: View real-time job logs and statuses (`list_jobs`, `get_job_logs`).
- **Search Library**: Query the combined Gonic and local indices (`search_library`).
- **Manage Libraries**: Scan or add library paths (`scan_library`, `add_library`).
- **Manage Artists**: List monitored artists (`list_monitored_artists`).
- **Manage Jobs**: Cancel or retry jobs (`cancel_job`, `retry_job`).
- **Query System**: Get stats summaries, quality profiles, and configured libraries (`get_stats`, `list_quality_profiles`, `list_libraries`).

## Security Posture

### Session & Auth
- **Session tokens**: 128-bit cryptographically random (crypto/rand), hex-encoded, stored in DB with 7-day TTL.
- **Cookie security**: `HttpOnly` enabled, `SameSite=Strict`, `Secure` flag set dynamically based on protocol (HTTPS in prod, HTTP for local dev).
- **Password storage**: bcrypt hashing (no plaintext).
- **Auth rate limiting**: Fiber rate limiter on `/api/auth/login` and `/api/auth/register` (default: 10 req/min) with port-stripped IP keys; `X-Real-IP` only trusted from private/loopback sources.

### CSRF Protection
- **Double-submit cookie pattern**: JS reads `csrf_` cookie and attaches it as `X-CSRF-Token` header on all HTMX and Fetch requests.
- CSRF cookie uses SameSite=Strict; CookieSecure not explicitly set (follows cookie middleware defaults — prod deployments behind TLS should verify this is applied).
- No server-rendered hidden CSRF input fields (forms rely entirely on JS header injection).

### XSS Prevention
- **Pongo2 templates**: the engine autoescapes. `templates.NewPongo2` never disarms it, and pongo2's autoescape path *is* the `escape` filter, so `{{ x | escape }}` is a redundant second pass (`&amp;amp;`) rather than the mechanism — no template uses it (`templates/escaping_test.go` is the guard). `| safe` and `truncatechars_html`/`truncatewords_html` suppress escaping and are banned.
- **WebSocket log streaming**: Uses `html.EscapeString()` before broadcasting to clients.
- **Scope**: Track metadata (title, artist, album, genre, composer, cover URLs), artist names, watchlist names, library names, profile names, schedule names, search strings, file paths, SourceType, and all aria-label/hx-confirm attributes that include user data are escaped.
- **Escaping is on by default, so the defect to catch is its removal**: `{% autoescape off %}` (or `| safe`) is what turns a database row back into markup, which is why the escape guard asserts the *absence* of those spellings rather than the presence of `| escape`.

### Email Validation
- Registration uses `net/mail.ParseAddress` for RFC 5322 validation.
- Emails are canonicalized (lowercased, trimmed) before DB storage and lookup.

### SQL Injection Prevention
- All database queries use **GORM parameterization** — no raw SQL string concatenation in production code paths.
- User-supplied filter/sort values are validated against whitelists before use in queries.

### File Path Traversal
- Library paths validated with `filepath.IsAbs()` + `filepath.Clean()` before use.
- Scanner uses `filepath.WalkDir` under the validated library root — no symlink escalation risk from the validated path boundary.

### SSRF / Outbound HTTP
- Outbound HTTP behavior is **client- and path-specific**, not one universal transport or destination policy. The source links and focused tests below describe implementation paths; they do not establish which configuration or proxy is active in a deployment.
- **Operator-configured service clients:** [`NewSafeProxyAwareHTTPClient`](../backend/internal/services/safe_http.go#L392-L445) is used for configured service/provider clients, including [slskd](../backend/internal/services/slskd_service.go#L299-L312) and [MusicBrainz](../backend/internal/services/musicbrainz_service.go#L56-L68). With `ALLOW_PRIVATE_TARGETS=false`, its direct path checks addresses at dial time; when `PROXY_URL` is set, it checks the requested hostname before forwarding to the proxy, but that pre-check is not the same as enforcing the destination at the proxy's eventual resolution/connection. With `ALLOW_PRIVATE_TARGETS=true`, this constructor skips destination checks. Treat that bypass only as appropriate for trusted, operator-configured service-mesh destinations; do not pass user-controlled URLs to these clients. [`NewProxyAwareHTTPClient`](../backend/internal/services/safe_http.go#L376-L390) provides proxy routing without a destination validator, so proxy-awareness alone does not imply destination enforcement.
- **yt-dlp source and redirect preflight, then egress proxy:** [`YtdlpService.DownloadAudio`](../backend/internal/services/ytdlp_service.go#L80-L118) checks the source hostname, walks its redirect chain through the guarded direct transport, and hands yt-dlp the resolved URL. This preflight cannot see later network requests or redirects made by yt-dlp after handoff. When `YTDLP_PROXY` is set, the downloader receives `--proxy`; the [release Compose overlay](../docker-compose.release.yml#L38-L77) wires that variable to an `egress-proxy`, whose [Squid rules](../ops/squid/squid.conf#L1-L37) deny non-global destinations and restrict allowed domains. This is a separate yt-dlp egress path, not a policy shared by every proxy-aware Go client.
- **User-controlled RSS and Bandcamp URLs:** [`NewRSSProvider`](../backend/internal/services/rss_provider.go#L20-L35) fetches the configured RSS feed with a strict direct client from [`safe_http.go`](../backend/internal/services/safe_http.go#L448-L475): it ignores `ALLOW_PRIVATE_TARGETS` and `PROXY_URL`, validates each redirect, and uses the guarded direct dial path. RSS-provided cover-art URLs use [`SafeGet`](../backend/internal/services/safe_http.go#L477-L527), which also uses the guarded transport and does not follow redirects. An RSS item link—such as a Bandcamp track page—is stored as the job item's `SourceURL` and reaches yt-dlp only through the [fallback after a Soulseek miss](../backend/internal/services/sync_handler.go#L124-L144) and [`stageYtdlpFallback`](../backend/internal/services/acquisition_pipeline.go#L225-L255); it follows the yt-dlp path above, not the RSS feed client. The [RSS wiring tests](../backend/internal/services/rss_provider_test.go#L394-L518) and [yt-dlp preflight tests](../backend/internal/services/ytdlp_service_test.go#L123-L218) exercise those distinctions.
- `docker-compose.yml` no longer has `extra_hosts: ["host.docker.internal:host-gateway"]` (removed in Cycle 5).

### OOM Prevention
- Cover art and RSS response bodies are capped at **10 MiB** before processing.
- Cover art uses `io.LimitReader`; RSS uses a bounded HTTP response reader.
- File size limits on upload/scan paths where applicable.

### Credential Leakage
- Subsonic clients (gonic, navidrome) use **token-based auth** (`t` + `s` params) instead of password in query string (`p` param); clients should prefer this mode and use HTTPS for all Subsonic traffic.
- Legacy account-password `p` authentication is accepted only over verified external HTTPS: direct TLS when the raw socket peer is not in `SUBSONIC_TRUSTED_PROXY_CIDRS`, or exactly one `X-Forwarded-Proto: https` from an allowlisted peer. The allowlist defaults empty and must not be inferred from Fiber's broader proxy trust ranges; TLS on the proxy-to-origin hop does not prove the external scheme.
- Application logs and authentication error responses must not contain credential values. The checked-in Caddy access log redacts Subsonic query parameters `p`, `t`, and `s`; the broader access-log hardening follow-up remains tracked under DJI-697.

### Vulnerability Scanning
- `govulncheck ./...` reports **no reachable vulnerabilities**.

### Dependency Security
- Go module dependencies vetted via `go mod verify` and periodic `govulncheck` runs.
- No known-CVE dependencies in the dependency tree (as of last audit).

## DB Connection Model
PostgreSQL is the development and production target; that connection is pooled and takes real session-level advisory locks. The SQLite path — which backs the reduced-capability NetrunnerLite edition — uses the same unified GORM connection with its own tuning:
- **WAL Mode**: Enabled for high-concurrency read/write operations.
- **Busy Timeout**: Configured to 5000ms to prevent locking issues.
- **Synchronous**: Set to `NORMAL` for performance while maintaining crash-safety.
