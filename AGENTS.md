# Agents Guide — NetRunner

> Shrunk 2026-12-22 from the 102 KB predecessor; full prior text
> preserved verbatim in `docs/agents-history.md` — read its matching
> section for detail this file only points at. Local worktree copies
> may diverge: inspect branch/status/untracked in each copy, never
> reset/overwrite a dirty worktree.

## Orientation

Go music-acquisition/library-ops: watchlist ingest, slskd acquisition,
enrichment, libraries, Fiber v3 + HTMX. Go 1.27.5; govulncheck v1.8.0
pinned. **Wave 0 held by owner A-z** — pointer only: check owner/Linear
current state before wave work. Read `docs/ARCHITECTURE.md` first;
`codemap.md` retired, don't cite/recreate. CodeGraph first for
architecture/impact if present, then source. Search `rg`, rewrite `sd`,
never `grep`/`sed` (scripted pipes excepted); `sd` in-place/silent/
exit-0 always: verify. Local code/docs/tests read-write; compose/prod
env/credentials operator-reviewed. Auth session-cookie (`user`/`admin`),
not JWT. Entry `backend/cmd/{server,worker,cli,agent}`, layers
`internal/{api,services,database,agent,interfaces,integration,testutil}`.
Known queued items (pointer only, Linear is current state):
DJI-690 startScan false-success, DJI-705 loopback-bind.

## Setup & commands

Run `mise status` first: it lists this project's tools, tasks, and env (declared in `mise.toml`); `mise run check` is the pre-PR gate.

Host-run: `fnox exec -- mise run server` (web API + console) / `fnox exec -- mise run worker` (background acquisition worker). fnox injects secrets into that one process only; runtime env rides the `server`/`worker` task, and project `[env]` is intentionally empty so agent and test shells stay clean.

```bash
cp .env.example .env  # DATABASE_URL, SLSKD_API_KEY; JWT_SECRET recommended
cd backend && go mod download && go vet ./...  # vet before every PR
cd backend && go test ./cmd/... ./internal/config ./internal/database ./internal/services ./internal/agent # core
cd backend && go test ./... && go build ./cmd/server ./cmd/worker ./cmd/cli ./cmd/agent
docker compose up -d; ./scripts/deploy.sh [--release]; ./scripts/smoke.sh
DATABASE_URL=postgres://... python scripts/postgres_gate.py # refuses skips
govulncheck ./...  # pinned install, never @latest (docs/go.md)
```

**mise tasks are the canonical wrappers** — `vet`, `test`, `test:all`,
`build`, `server`, `worker`, `integration`, `smoke`, `e2e`, `validate` — they set env
asset paths/`ENVIRONMENT` correctly; prefer them over raw `go`
invocations. Setup detail: README Development Setup (PR #402).
`CONFIG_ENV` selects `config.<env>.yaml`; compose pins mode per deploy
path. Host-run: repo root only, ambient `DATABASE_URL` (repo `.env` =
containers only). Top-5 (rest runbook): feature minimal handler+
service+model+tests; bug failing test first, smallest patch; migration
DB section; deps get/tidy/vet/test/govulncheck, never let tidy bump
`go` directive; deploy compose build + health curl. No production
machinery to make one test deterministic — file the seam.

## E2E (Playwright) — read docs/runbook.md first

`bash scripts/e2e.sh test`; Playwright owns stack, local reuse ~4s/spec.
`npx playwright` from `e2e/` only. **`await getCsrfToken()`** or all
403. CSRF 403 can pass wrong assertions vacuously: send `csrf_` token;
`maxRedirects:0` for 302; `waitForURL` for htmx push. Compiled
binaries+baked templates: rebuild after changes, reuse hides stale,
`--build` may not recreate (mutation: `--no-cache --force-recreate`);
`env -u CI` for shared-stack probes. Jobs PascalCase, read both
casings. Unique `scope_type:scope_id`/job (empty scope requeues
forever); same-scope serial. Failed lifecycle ~5m → ≥7m deadline,
terminal state only. `DECLARED_SKIPS` exact both ways, no conditional
skip. Local DB persists, owner scoping hides fixtures; probes pass
standalone. Egress assert proxy markers not URL. `fake-slskd`: keep name
`netrunner-slskd`, re-stage at enqueue, unique FLAC tags, decoys differ
artist AND album, never tag `slskd/slskd:latest`. Mutation restores snapshot, **never `git checkout --`**;
output to file. Dispatch new workflows post-merge.

## API & data contracts

Login 302+Set-Cookie empty body; `csrf_` any request, refresh `-b`+`-c`,
not httpOnly (session is). JSON PascalCase. Public health/auth
(rate-limited); partials/API session; profile writes admin; Subsonic
`.view` required. Routes `app.GetRoutes()` by method. `api`→`config`
only. **Bootstrap DJI-641:** email≠person — secret ≥16 constant-time
(empty disables, prod refuses address-only) + durable
`bootstrap_enrolled_at` nullable/no-default (default invents proof);
registration-only gate defers hole one restart; test both triggers.
Health keys conditional bar `database`. Console ownership before
socket URL, refusals 200+partial. Schedule job_type+one matching
scope, owner inherited. Repins: digest everywhere, byte-verify.
Schema `Migrate`+AutoMigrate; **`ops/db/init/` docs not live** — prove
on real DB. MCP writes may partial-row. **OpenSubsonic traps:**
spec re-pin pending; registration returns 201 with no session;
OpenSubsonic 1.16.1 is the protocol pin; Navidrome 0.66.0 is the
proposed server benchmark target only, not tested evidence.

## Database drivers

`DATABASE_URL` auto-detects. **Develop on Postgres (ADR 0004); SQLite =
NetrunnerLite**: single-writer, emulated locks (15-min expiry, not
cross-process), no `FILTER`, no NOTIFY. Postgres advisory locks +
NOTIFY installed by `Migrate` each boot (`queued`→`opswakeup`,
`job_logs`→`opsevents`). SQLite-green ≠ evidence for claims/locks/
wakeups/aggregate SQL. Dev DB `docker compose up -d postgres` at
literal `127.0.0.1:${PG_HOST_PORT:-5432}` (not `localhost`/`::1`);
e2e-postgres has no host port. Migration tests apply the file's real
DDL (duplicated DDL can't fail); skip ≠ pass — `postgres_gate.py`
(24 required; parse `REQUIRED`, exact names) refuses skips. SQL/GORM
column names can split (`monitor_eps`/`monitor_e_ps`): pin
`gorm:"column:..."`, reconcile pre-AutoMigrate. Read `Migrate` before
job-state columns.

## Pitfalls

Windows Python writes cp1252 default: `encoding="utf-8"` or Go
`illegal UTF-8`; heredoc escapes mangle — `chr(92)+"n"`/line-index.
Pongo2 bools `True/False`, nil ptr truthy, `|escape` doubles, **`|safe`
banned** (+`truncate*_html`), single-line comments. Inline script/style
dead under CSP — app.js/styles.css, never relax. Untagged JSON drops:
tag model+input, `form:` tags, empty select string+parse, never
`uuid.Nil` FK. `c.Is("form")` always false. Modals `HX-Trigger:
closeModal`; whole-region swaps. Assert parsed tree not substrings.
Fiber limiter/no Redis, Caddy not Nginx; Spotify callback localhost
unless `SPOTIFY_REDIRECT_URI`; `assert.Regexp` string is 3rd arg;
page/section headers both pinned by specs. `A&&B&&CMD &` backgrounds all.

## Safety — SSRF, secrets, privacy, destructive

Fetch boundaries separated: `ALLOW_PRIVATE_TARGETS` only trusted
operator mesh clients, never user feed URLs. RSS/Bandcamp strict
direct-fetch, ignore `ALLOW_PRIVATE_TARGETS`/`PROXY_URL`, recheck
redirects; yt-dlp/egress-proxy separate, independently tested. Trace
user URLs DNS→dial/proxy→redirects→response; enforce at actual
resolution (preflight insufficient behind proxy); nil/zero deps stay
strict; tests: denied targets never reach proxy, limits post-
decompression, cancellation stops DNS/body, refusal≠network error.
Secrets: Linear token `~/.linear_token` 0600/env, never repo `.env`
(injected into containers); never print values (names via
`env|cut -d= -f1`); mask flagged lines in reports (report becomes a
finding; `docs/SECRET_SCAN_FINDINGS.md`, scanning is habit not gate).
Compose precedence shell>`--env-file`>`.env` (exports override e2e);
`POSTGRES_PASSWORD` first-init only; prod hard-fails missing
`JWT_SECRET`/Subsonic password (forgeable token otherwise). Read
`docs/ops.md` before compose/Infisical/secrets (`SECRETS_MANIFEST.md`).
Owner-scoped libraries/artists: others' fixtures read missing —
re-point, don't recreate; probe users kept, pruning manufactures
defects. **Never `git reset --hard origin/master`** (uncommitted work
unrecoverable): `checkout master && pull --ff-only`. `down -v` only
intended volume reset. Sweeps must spare siblings/sidecars (`.lrc`,
images move with audio). Identity: not-found≠query-failed — abort on
failure, never guess destination.

## PR / Linear / merge — read docs/linear.md, docs/runbook.md first

Branch `master`. **Owner merge gate: merges need A-z's explicit
per-batch say-so** — green CI/review is not merge authorization.
Bot reviews: CodeRabbit is manual (`@coderabbitai review`, ~1/hr
rate), Sourcery runs automatically. Review exact head SHA; pre-merge refresh CI/reviews/
threads/bot comments; approvals on final head; pending/failed required
checks or unresolved actionable findings block (rate-limited bot =
neither approval nor blocker). Merge `--merge --match-head-commit
<sha>`, never squash/rebase, no default branch deletion; verify merge
SHA + Linear read-back, no duplicate links. Suite failure: rerun PR
SHA vs clean base, classify introduced/pre-existing/environmental.
`go vet -tags integration ./...` pre-push. Linear: `orca linear issue
<id> --full --json` one ticket (comments; `linear.py` can't),
`linear.py project-body` bodies; state moves at PR open — Done≠merged,
check `gh pr view`; reconcile from merged commit same pass, post hash;
never hand-attach PRs. Status moves only from triage/backlog/unstarted
when target named by user/trusted instruction.

## Product facts; baseline traps

No webfont loads (all named fonts fall back; `PRODUCT.md`). Read what
a service decode drops before extending. Ambiguous artist = picker,
never `results[0]` (bare API auto-accept is deliberate). Failed≠empty
search (502 vs 404). Postgres role/db `musicops` (password from
container, don't guess); `immich_pgdata` is Immich's. Local gate hangs
in NOTIFY tests here — attribute at master worktree, PR job is
authority. Exported `PORT=0`/`ENVIRONMENT`/`CONFIG_ENV` break config
tests environmentally — clear, don't fix config. `:memory:` SQLite:
no FK enforcement, pooled conns = separate DBs; file DSN in TempDir.

## Pointers — read before the named work

`docs/linear.md` Linear/webhooks/MCP · `docs/go.md` toolchain/build/
test/templates · `docs/pipeline.md` acquisition/scan/tagging ·
`docs/ops.md` compose/egress/Infisical · `docs/runbook.md` tasks/E2E/
mutation/PR/shell/Orca · `docs/skills.md` skills/deps (`.slim` Fiber
clone is v2, app v3 — use module cache; nested `.gitignore` hides trees).
