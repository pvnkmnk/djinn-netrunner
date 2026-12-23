# NetRunner AGENTS.md — staging companion (moved material)

> DRAFT staging file, not deployed. Source: GitHub `AGENTS.md`
> 102,214 B / 1,546 lines, fetched 2026-12-22. Three-way divergence
> (plan 101,809 B; four worktrees 101,396 B; home clone 103,760 B) —
> reconcile master before deploying anything derived from this.
> Purpose: preserve, verbatim, everything condensed out of the shrunk
> draft `AGENTS.md` beside this file, organized under its intended
> `docs/` destination. This is **not** the final docs split: sections
> below still need editing/dedup against the global master (verify
> per-client global load before deleting any local safety rule) and
> against each other when split. Condensed sections (orientation,
> E2E, API/DB, pitfalls, product facts, baseline) are also reproduced
> in full here so no trap was dropped by condensation; their shrunk
> form stays in AGENTS.md.
>
> Map: runbook = orientation/setup/E2E/common tasks/GitHub-CI/
> mutation/shell/Orca/baseline; go = API/DB/pitfalls/toolchain/build-
> test; linear = Linear x3; pipeline = acquisition/tagging/product
> stories; ops = compose/Infisical; skills = skills/deps.

## Intended destination: docs/runbook.md — header/refresh log, orientation, setup, E2E, common tasks (remainder beyond top-5), GitHub/CI/PR, mutation harnesses, shell tooling, Orca CLI, baseline traps

<!-- verbatim source lines 1-232 -->

# Agents Guide — NetRunner

> Condensed 2026-09-18 (reference prose compressed; every lesson kept).
> Refreshed 2026-10-02: single-escape invariants, guard/mutation discipline,
> Linear state kept in step with merges.
> Refreshed 2026-10-08: Orca's `linear` CLI is the ticket surface (it reads
> comments, which `scripts/linear.py` cannot); secret-scan findings recorded and
> triaged; no gofmt gate means committed violations are possible; the P-DJI-29
> wave order now runs NR01-NR28.
> Refreshed 2026-10-14: the toolchain is Go 1.27.2 on Fiber v3 and
> `govulncheck` is pinned at v1.8.0; the Postgres gate is 24 required tests;
> the migrator installs the NOTIFY sender, the console attaches to a picked
> job, and a schedule names a job type and a library scope; a
> project-directory clean landed, so the checkout is master-only.
> Refreshed 2026-11-22: toolchain is Go 1.27.5 (CI, Docker and go.mod pins
> agree), mcp-go v1.6.0, klauspost/compress v1.20.2; `govulncheck` stays
> pinned at v1.8.0 and reports 0 reachable vulnerabilities.

## Orientation

NetRunner is a Go music-acquisition and library-operations platform: watchlist
ingest (Spotify, Last.fm, ListenBrainz, RSS, local), acquisition jobs through
slskd (Soulseek), metadata enrichment, local libraries, Fiber + HTMX UI.

- **Never reach for `grep` or `sed`: use `rg` (ripgrep) and `sd`.** This is a
  standing rule, not a preference. `grep`/`sed` are acceptable only in scripted,
  piped work where `rg`'s ignore rules or `sd`'s in-place rewrite would get in
  the way. `sd` rewrites files **in place** and prints nothing, so verify the
  write; `rg` is the search tool (`-n` line numbers, `-g '*.go'` glob, `-c`
  counts, `-l` names only) and honours `.gitignore`. Both are installed. Full
  detail and the edge cases: "Shell tooling: `rg` and `sd`, not `grep` and
  `sed`" below.
- **Before any task, read `docs/ARCHITECTURE.md`** for architecture, entry
  points, and data flow; for deep work, read the area's own docs where they
  exist. The per-directory `codemap.md` files were retired on 2026-10-11:
  they no longer exist, so do not cite them or recreate them.
- **Use CodeGraph for architecture questions, symbol discovery, caller/dependency tracing, and change-impact analysis.** If `graphify-out/` exists, treat questions about the codebase, architecture, file relationships, or project content as graph queries first. Ask focused questions and retrieve only what the task needs. Refresh the index after relevant code changes. Read the actual source before editing; use ordinary search when the graph does not answer the question. Keep lasting design decisions in the repository's architecture docs.
- **Autonomy:** read-write for local code/docs/tests/non-destructive tooling;
  runtime/deployment changes (compose, prod env, credentials) are
  operator-reviewed.
- **Auth is session-cookie based** (`session_id`, roles `user`/`admin`
  checked at handler/service boundaries) — NOT the older JWT-first design.
  This is the source of truth for API behavior.
- Entry points: `backend/cmd/{server,worker,cli,agent}`; layers:
  `internal/api` (Fiber handlers), `internal/services` (logic),
  `internal/database` (GORM models/migrations), `internal/agent`
  (transport-agnostic facade for MCP+CLI), `internal/interfaces`
  (`WatchlistProvider`, `SpotifyClientProvider`), `internal/integration`
  (tagged tests), `internal/testutil` (test doubles). Ops in `ops/`
  (compose, `caddy/` reverse proxy, `db/` init+migrations, `web/` Pongo2
  templates + static JS); `e2e/` Playwright; `scripts/` helpers;
  `.github/workflows/` (Go CI + coverage, Docker to GHCR publish, E2E, integration, scheduled
  mutation checks, PRGuard/PR-Sentry);
  `conductor/` removed (content in Linear).

## Setup & commands

```bash
cp .env.example .env        # DATABASE_URL, SLSKD_API_KEY; JWT_SECRET recommended
cd backend && go mod download
cd backend && go vet ./...  # and before every PR
cd backend && go test ./cmd/... ./internal/config ./internal/database ./internal/services ./internal/agent   # core suite
cd backend && go test ./... # full non-tagged suite
cd backend && go build ./cmd/server ./cmd/worker ./cmd/cli ./cmd/agent
cd backend && go run ./cmd/server   # auto-runs migrations; worker/agent/cli likewise
docker compose up -d                # full stack; logs: docker compose logs -f netrunner[-slskd]
./scripts/deploy.sh [--release] [--profile x]  # documented bring-up; resolves APP_VERSION (git tag, else `dev`) into .env
./scripts/integration-tests.sh test # or, from backend/: go test ./internal/integration/... -tags=integration -v
./scripts/smoke.sh                  # smoke gate vs a running stack (--dev | --release; release is the default, 28 checks)
./scripts/smoke-test.sh             # self-contained: up netrunner-smoke (:18081/:18443/:18444), health/auth/CRUD checks, down
./scripts/validate.sh            # (Windows PowerShell: ./scripts/validate.ps1)
DATABASE_URL=postgres://... python scripts/postgres_gate.py  # the DB-gated tests vs Postgres; refuses a run where any skipped
python scripts/test_postgres_gate.py  # the gate's own rules, offline (fixtures, no database)
govulncheck ./...                   # CI fails on reachable CVEs; install the pin (see "Go toolchain & dependencies"), never @latest
```

Key env vars (full list in `.env.example`): `DATABASE_URL` (postgres:// or
SQLite path), `SLSKD_API_KEY` (required for acquisition), `JWT_SECRET`
(set explicitly for stable restarts), `MUSIC_LIBRARY` (default
`./music_library`), `GONIC_USER`/`GONIC_PASS` (conditional), docker-only
`POSTGRES_PASSWORD`, `SLSKD_USERNAME`/`SLSKD_PASSWORD`; test-only
`SKIP_INTEGRATION_TESTS`, `SKIP_NETWORK_TESTS`; integration vars
(`INTEGRATION_*`, `SLSKD_TEST_*`) per `scripts/integration-tests.sh`.
`CONFIG_ENV` selects `config.<env>.yaml` over `config.yaml` (multi-environment
YAML config); compose pins `ENVIRONMENT`/`CONFIG_ENV` per deploy path — the
deploy path, not `.env`, decides the mode (dev base pins development, the
release overlay pins production).

## E2E (Playwright)

Entry point: `bash scripts/e2e.sh test` from the repo root (or `bash ../scripts/e2e.sh test` from `e2e/`) — **Playwright owns the
stack lifecycle**: `webServer` runs `e2e/setup-test-db.sh`
(build/create-DB/start/seed, `.env.e2e` materialised from the checked-in
`.env.e2e.example`), `globalTeardown` tears down only when `CI=true`.
Full run ~5 min / a few hundred tests (skip counts move as parked specs get
unparked). `reuseExistingServer: !process.env.CI` — local
runs reuse the stack, so single-spec iteration is ~4s instead of ~4min.

- **After backend/frontend changes, rebuild the stack first** — it runs
  compiled binaries, not live source:
  `docker compose --env-file ../.env.e2e -f ../docker-compose.yml -f ../docker-compose.e2e.yml up -d --build`.
- **CRITICAL: run `npx playwright` from `e2e/`** — from repo root it resolves
  to a global playwright (version mismatch) with the cryptic error
  `"test.describe() called from async test.describe() block"`.
- **CRITICAL: `getCsrfToken()` is async — `await` it.** An un-awaited call
  yields `"[object Promise]"` and every request 403s (DJI-441: 29 missed
  awaits in `auth.spec.ts`). The #1 cause of auth E2E failures.
- Auth fixtures (`authenticatedPage`, `adminPage`) login via `/api/auth/*`;
  POSTs need the CSRF token from the `csrf_` cookie; the e2e overlay raises
  the rate limit to 1000 req/min.
- **A 403 on a POST may be the CSRF gate, not the behavior under test** — and
  it can make wrong assertions pass vacuously (a cross-owner probe "passed" on
  a CSRF-403). Send the cookie's token on every deliberate mutating request so
  the asserted status is specific (DJI-434).
- htmx pushes the URL with the swap: assert the pushed URL with
  `await page.waitForURL(...)` — `page.url()` right after `waitForResponse`
  races the push and sees the pre-swap URL (DJI-499).
- Templates are baked into the e2e image, not bind-mounted — a browser-level
  mutation check needs an image rebuild; pin page/partial contracts in Go
  handler tests and use Playwright for the end-to-end proof.
- The fixture's admin promotion (`docker exec e2e-postgres psql ...` via
  execFileSync resolving `DOCKER_BIN` → PATH → Docker Desktop default) works
  on Windows shells since #252 — the earlier bare-`docker` PATH reliance
  only worked where docker was already resolvable.
- **Live worker-driven specs need the e2e worker wired to the test DB** —
  the e2e overlay's `ops-worker` overrides `DATABASE_URL` to `musicops_test`
  (base file points it at `musicops`, which nothing creates) and sets
  `YTDLP_PROXY`. `egress-refusal.spec.ts` is the first worker-exercising spec.
- **The Job model has no json tags** — `/api/jobs/` returns `"ID"`/`"State"`;
  poll specs must read both casings or terminal-state detection never fires.
- Acquisition jobs need a **unique `scope_type:scope_id`**: the advisory lock
  key is a hash of that pair, so every empty-scope job contends on one key —
  a leaked lock requeues them forever ("Scope locked, requeueing").
  Production jobs are always scoped; seed helpers must be too.
- **Claiming is fair as of #541, but contention is still serial per scope.**
  `claimCandidates` filters out queued jobs sharing a running job's scope, and
  `claimAndProcess` walks the batch, so a blocked job can no longer starve newer
  ones. Two queued jobs with the *same* scope are still one-at-a-time by design
  — give a test or seed helper distinct scopes or it will look hung.
- An acquisition item's full failed lifecycle is ~5 min (max_attempts ×
  retry backoff); a spec asserting terminal state needs a ≥7 min deadline and
  must break ONLY on the terminal state — breaking on a log line races the
  retry scheduler. Also note `example.com` is NXDOMAIN on this home network's
  DNS filter; `httpbin.org` resolves.
- **The egress boundary (DJI-501)**: worker `YTDLP_PROXY` → squid sidecar
  (`ops/squid/`); healthcheck is `bash -c '< /dev/tcp/127.0.0.1/3128'` (the
  image has no `squidclient` and dash lacks `/dev/tcp` — the healthcheck
  string must invoke bash explicitly). A refusal probe must assert
  proxy-specific markers (`Tunnel connection failed|ProxyError`), never the
  URL — the attempt line contains the URL, which makes the assertion
  vacuous. Local runs seed probes via the gated
  `POST /api/test/seed-fallback-refusal`; clean probe rows between runs (the
  spec does not delete them). Seeds accept an optional `peer` spec
  (forwarded to the fake's `/roster` surface), so on-demand peers need no
  fixture-code change.
- The `reuseExistingServer: !CI` shortcut hides stale code: a rebuilt seed
  endpoint never reaches a running stack (Playwright skips setup when healthy).
  After backend/template changes, `docker compose --env-file ../.env.e2e -f
  ../docker-compose.yml -f ../docker-compose.e2e.yml up -d --build ops-web
  ops-worker` (from `e2e/`) before trusting a run against new code.
- **GA-gap probes** (`e2e/tests/ga-probes.spec.ts`, PR #259) drive three live
  clauses: Soulseek-entrance wrong-work refusal, success path → library, and
  guard refusal of the documentation-address probe (was multi-hop
  post-handover refusal; #392 made the guard refuse the probe's address, so
  the post-handover boundary proof moved to `egress-refusal.spec.ts`). `POST /api/test/seed-*` endpoints (gated
  `E2E_ENABLE_TEST_API`) create the items and accept `max_attempts` so a
  deterministic probe skips the ~5-min retry ladder.
- **`ops/fake-slskd`** replaces slskd in the e2e overlay — keep the container
  name `netrunner-slskd` (overlay renames break `SLSKD_URL`'s DNS resolution).
  It re-stages its peer file **at enqueue time**: the pipeline's terminal
  discard deletes staged bytes, so startup-only staging leaves later runs
  stat-failing. Fixture FLACs carry a unique comment tag (deterministic ffmpeg
  bytes hit the hash-duplicate path on rerun); a decoy must disagree with the
  request on **both** artist and album axes — one equal axis reads as
  "duplicate recording", not refusal.
- The multi-hop flip endpoint is **request-shaped, not a counter**: the
  guard's pre-handover walk sends `Range: bytes=0-0` (yt-dlp sends none), so
  answer that with 200 and everything else with 302→RFC1918. A counter gets
  consumed by attempt 1 and attempt 2's walk records the *pre-flight* refusal
  — the wrong layer, catchable only by asserting the wording. (Since #392 the
  guard refuses the probe's documentation address before any walk, so no spec
  exercises the flip any more — the endpoint stays as the fixture, and the
  post-handover boundary proof lives in `egress-refusal.spec.ts`.)
- The e2e test endpoints live in `internal/api/testapi` (mounted only when
  `E2E_ENABLE_TEST_API`); **seeds self-declare their fixture artists to
  cleanup** (request artist + peer TAG artist), so cleanup needs no edits for
  a new clause — and its roster is add-only, never trimmed (DJI-502).
- The e2e overlay tags the slskd stand-in `netrunner/fake-slskd:e2e` — never
  build it under `slskd/slskd:latest` (that shadowed the real image and later
  earlier bring-ups ran a python stand-in as netrunner-slskd, DJI-503).
- Compose publishes postgres as `127.0.0.1:${PG_HOST_PORT:-5432}:5432`;
  host-side client URLs must follow `PG_HOST_PORT` (DJI-504).
- `scripts/mutation-check.sh <gate|boundary|success>` automates mutation proofs:
  snapshot the file, mutate, expect spec FAIL, restore **from the snapshot,
  not `git checkout --`** (the latter wipes unrelated uncommitted work), then
  require a passing control run. Route Playwright output to a file — exit
  codes through `tail` pipelines see tail's status, not playwright's.
- Automated mutation proofs cover the **identity gate**
  (`scripts/mutation-check.sh gate` — mutates `download_gate.go`; the
  Soulseek wrong-work probe must fail; the yt-dlp entrance's gate proof is
  the Go test `TestAcquisitionHandler_ExecuteItem_YtdlpFallbackIsGatedToo`,
  which fails when the gate call is removed) and the **egress boundary**
  (`boundary` — removes `YTDLP_PROXY`; the egress boundary spec must fail),
  re-proven weekly by `.github/workflows/mutation.yml`. Browser behavior
  mutations (remove admin gate) still need an image rebuild + spec run
  (templates are baked into the image) — see Linear DJI-434.
- **A workflow that has never run may fail on its first scheduled fire.**
  Dispatch `workflow_dispatch`-able workflows once right after merge: the
  mutation workflow needed three runner-only fixes before its first green
  run (2026-09-19, run 35471332835), none reproducible locally.
- **Actions sets `CI=true` ambiently**: Playwright invocations that pass
  locally flip `reuseExistingServer` to false on a runner and refuse the
  already-running stack ("port 8080 already used"). A harness sharing one
  long-lived stack across phases must strip CI for its probe runs
  (`env -u CI npx playwright ...`).
- **`compose up -d --build` may not recreate a container**: a rebuild that
  lands on the same image id (layer-cache hit) prints "Built" but leaves
  the old container "Running" — a "mutated" build silently serves the
  stale binary. Mutation phases need `compose build --no-cache` +
  `up -d --force-recreate` (proven by run 35470657152's false pass).

- **`DECLARED_SKIPS` in `scripts/e2e_gate.sh` is exact in BOTH directions** —
  a new skip fails the run, and a declared skip that stops running fails it too
  ("remove them from DECLARED_SKIPS; coverage changed"). A CONDITIONAL
  `test.skip` therefore cannot be expressed at all: assert the failure with a
  message naming the third party instead of skipping on its outage.
- **A local run reuses the stack AND its database**, so rows written through the
  real API survive into the next run — and CI recreates the DB per run, so it
  never sees this class of failure. Owner scoping hides it: a fixture left by
  another session's user reads as *missing* data, not extra, which is the harder
  direction to diagnose. Duplicate rows for one MBID are not rejected per-MBID.

<!-- verbatim source lines 355-409 -->

## Common tasks

1. **New feature:** locate the layer (api/services/database), minimal
   handler+service+model changes, extend `*_test.go` in that package, then
   `go vet ./...` + `go test ./...`.
2. **Bug fix:** reproduce with a targeted test
   (`go test ./<pkg> -run <Test> -v`), trace handler→service→database,
   smallest safe patch + regression test, re-run package then broader suite.
3. **Migration/schema change:** update `models.go`; SQL-specific
   transformations go in `ops/db/init/migrations/`; ensure `database.Migrate`
   handles the transition; validate both driver paths when available.
   - **The migration file needs a Postgres test that duplicates its DDL** --
     precedent `backend/internal/database/artist_provenance_migration_test.go`,
     followed by `bootstrap_enrolled_at_migration_test.go`. Reading the file
     proves it parses, not that its statements do what the comment claims.
     The monitor-EPs migration went the other way on 2026-10-14:
     `monitor_eps_migration_test.go` reads and applies
     `ops/db/init/migrations/2026_10_08_002_reconcile_monitor_eps_column.sql`
     itself, because a duplicated copy is a guard that cannot fail -- inverting
     the collapse UPDATE in the file left both of its tests green (measured 2026-10-14).
      `setupPostgresForMigration` must `t.Skip` when `DATABASE_URL` is empty,
      unreachable or non-postgres: 20 tests in `internal/database` alone skip
      cleanly (exit 0) with no database (106 top-level tests pass, 20 skip, 0
      fail; measured 2026-10-14), and a skip is not a pass. CI enforces
      that now -- `scripts/postgres_gate.py` (the `postgres` job in
      `.github/workflows/ci.yml`) runs the 24 required tests across four packages
      against a real
      Postgres and refuses a run where one skipped, vanished or failed. The count is
     written in more than one place -- `REQUIRED` plus its own header comment in
     `scripts/postgres_gate.py`, `AGENTS.md` (twice) and the CHANGELOG -- and the
     figure can be stale in the file that owns the list ("18 of 181" until
     2026-10-14, when the list held 20 of 106 pass + 20 skip). Derive it by parsing
     `REQUIRED`, and use the *exact* test names: a probe with a guessed name
     (`..._ReconcilesDriftedColumns` for `..._Postgres`) reports ABSENT and reads as
     a gate the new test never joined. Locally,
      start a database with
      `docker compose -f docker-compose.integration.yml up -d integration-db`
      (publishes `15432`, db `netrunner_integration`, user/pass
      `testuser`/`testpass`) and run the same script against it; its own rules
      are tested offline by `python scripts/test_postgres_gate.py`.
   - Adding `DEFAULT now()` to such a column is the mutation that proves the
     guard: it must fail (`a default would let a bare INSERT invent an
     enrollment proof`).
4. **Dependency update:** `go get`, `go mod tidy`, then vet/test/build +
   `govulncheck`.
5. **Deploy/full stack:** set env, `docker compose up -d --build`, check
   `curl localhost:8080/api/health`, follow logs.

**Do not add production machinery to make one test deterministic.** When making a
browser spec hermetic starts needing a cache service, new wiring and new
endpoints, that is scope the task did not ask for: say plainly which assertion
depends on a third party, ship the honest version, and file the seam as its own
ticket. Reviewers unpick the detour first — and unrequested extras inside an
otherwise-good change are the thing to flag before anything else.

<!-- verbatim source lines 545-602 -->

## Consolidated workspace learnings (merged from DevWorks base, 2026-09-18)

> Repo-specific operational scar tissue. Where an entry overlaps a section
> above it adds nuance rather than replacing it.

### GitHub, CI & review workflow

- **`gh api` accepts neither `-o` nor `-w`** — use `--silent` / `--jq`.
  `gh pr checks --json name,state` reports **UPPERCASE** states
  (`PENDING`/`IN_PROGRESS`/`SUCCESS`), so poll for the uppercase set.

- Default branch is `master`, not `main`.
- **Never `git reset --hard origin/master` to sync after a merge — it silently
  destroys the user's uncommitted work.** Unstaged edits are never written to the
  object store, so there is no `git fsck` recovery. `git checkout master && git
  pull --ff-only` carries them across safely. An earlier note here said
  `reset --hard` was safe *because* master only fast-forwards; that is exactly
  the assumption that costs the most when it is wrong.
- Review each PR against an exact head SHA; any new commit makes earlier
  reviews/checks stale. Immediately before merging, refresh required CI, team
  reviews, unresolved threads, inline comments, and PR conversation including
  bot comments. Verify actionable findings and their resolution.
  All required team approvals must be recorded on that final head. Pending or
  failed required checks, missing required team approvals, or unresolved
  actionable findings block; a skipped/rate-limited bot run is neither approval
  nor a standalone blocker under the owner's merge rule. Merge with `--merge`,
  never squash or rebase. Use `gh pr merge <PR> --merge --match-head-commit
  <reviewed-sha>` so GitHub refuses the merge if the PR head has changed; if it
  refuses, repeat the head review and check refresh.
  Don't request branch deletion by default. Verify the merged state and merge
  SHA, then read back the linked Linear update without creating duplicate PR
  links.
- If a full suite fails on a PR, run the same command on the exact PR SHA and a
  clean target-base under comparable conditions. Record both SHAs and classify
  the failure as introduced, pre-existing, or environmental; a focused-test
  pass alone does not clear the full-suite failure.
- The `integration` CI job can fail in ~26s with `connection reset by peer`
  pulling Navidrome from Docker Hub — a registry flake that hits docs-only
  commits too. Re-run the workflow instead of debugging the diff.
- `internal/integration/*_test.go` sits behind `//go:build integration`, so
  `go test ./...` never compiles it: changing a shared signature passes
  locally and fails CI. Run `go vet -tags integration ./...` (or
  `go test -tags integration -run XXNONE ./internal/integration/...`) before
  pushing.
- `gh workflow run e2e.yml --ref <feature-branch>` works even though the
  workflow watches only `master`: `workflow_dispatch` needs the workflow on
  the *default* branch, not the dispatched ref — how to prove workflow-only
  changes without merging first.
- When a bot leaves a review thread open and won't flip it (`@coderabbitai
  resolve` replies can lag), resolve directly via GraphQL: get the thread id
  from `reviewThreads`, then `gh api graphql -f query='mutation {
  resolveReviewThread(input: {threadId: "PRRT_..."}) { thread { isResolved } }
  }'`.
- CodeRabbit is **manual here** (`@coderabbitai review`) and its OSS allowance
  is roughly one review per hour. A check reading `pass` can mean "rate
  limited" rather than reviewed — read the comment body, and don't hold a
  merge open indefinitely waiting for it.

<!-- verbatim source lines 890-991 -->

### Ad-hoc mutation harnesses

Beyond `scripts/mutation-check.sh`, one-off harnesses written to prove a
specific claim carry four traps, all of which inflate the score:

- **`[setup failed]` / `build failed` is VOID, not caught.** A mutation that
  does not compile fails every case including the control, and a harness that
  counts that as a catch reports 19/19 while proving nothing.
- **Every mutation must still compile.** Deleting `return f(tx, …)` inside a
  closure leaves `missing return` and voids the run — replace it with
  `return nil` so the mutation is semantic, not syntactic.
- **Include the package path in `go test`** (`./internal/api/ ./cmd/server/`).
  Omitting it makes every case fail via `[setup failed]`, i.e. all VOID.
- **Carry a benign CONTROL that must pass**, and re-anchor after any refactor —
  a stale anchor silently matches zero times and reads as a caught mutation.
- **Take the test name from `split()[2]`, not `split()[1]`.**
  `--- FAIL: TestName (0.00s)` splits to `['---', 'FAIL:', 'TestName', …]`, so
  `split()[1]` is the literal `FAIL:` — no mutation can then be classified
  caught and the run scores 0/3 with the intended test in fact failing.
- **A MISSED proves nothing until you confirm the mutant broke the invariant.**
  Substituting a 12-character password for a 12-rune floor still passes: that
  mutation measured nothing, it did not find a gap in the guard.
- **A guard over a script's *text* cannot see what the script produced at
  runtime.** Comparing a seeded bcrypt hash to the expected password is green
  while the seed skips an existing row and the database keeps the old value.

- **A hand-written package list is the weakest link in a harness.**
  `PKGS = ["./internal/services", "./internal/api"]` omits
  `backend/internal/api/templates`, which reads the same templates off disk — so
  the harness reported `10/10 mutations caught; both controls green` while that
  package failed four tests on the very file M8 mutates. A green tick means
  "those packages"; CI reads it as "the promise". Derive the list or declare
  the exclusion in the docstring.

A guard for "must *not* do X" needs an assertion of **absence**
(`assert.NotContains`), not just presence. Flipping `renderAdoptionOffer(c,
library, false)` to `true` passes any test that only asserts the offer is there.

- **A per-binding assertion can mask a mutation.** "the probe value rendered"
  passes when a second field carries the same string, so assert globally —
  e.g. *every* rendered `&` begins an entity.
- **A guard claiming "every template" must fail when a template has no row.**
  A table that renders one file and never counts the rest is the same blind
  spot as the five-guard suite DJI-545 replaced.
- **`go test` runs a vet subset, so a mutation that merely fails the COMPILER or
  vet is VOID, not caught.** Replacing a `fmt.Sprintf(msg, a, b)` with a
  constant string leaves unused args, vet rejects it, every case "fails", and
  the harness scores it as a catch. Mutate the whole `Sprintf(...)` expression,
  or the whole `if` block plus the import it needed, so the mutant still builds.
- **A mutation that removes only *part* of an `if` -- its body, or its guard --
  can leave an orphan brace and score `VOID (does not compile)`.** Replacing
  `if user.BootstrapEnrolledAt == nil { ... }` with the body's statements left
  a dangling `}` and the harness reported VOID on the mutation that mattered.
  Delete the whole block including both braces, or mutate the condition alone
  (`if user.BootstrapEnrolledAt == nil {` -> `if false {`); then re-check the
  mutated line with `rg -n` before trusting the verdict.
- **A boundary fixture must assert its own size before it is used as one.** A
  ten-word "passphrase" landed on 71 bytes and the test passed because the
  server accepted it — a green assertion measuring the wrong side of the line.
- **Prove the restore byte-identical BEFORE the control run.** A harness that
  mutates, rebuilds, and restores in a `finally` will happily run the control
  against a still-mutant tree, and the control passes for the wrong reason.

### Shell tooling: `rg` and `sd`, not `grep` and `sed`

- The user's standing preference: **`rg` over `grep`, `sd` over `sed`**. Both
  are installed (`rg` 15.2.0, `sd` 1.0.0).
- **`sd` rewrites files IN PLACE by default — there is no `-i` flag, and `-p` /
  `--preview` is the dry run.** It prints nothing and exits 0 whether it
  matched or not, so a bare `sd foo bar file.go` is an unverifiable write. That
  is the opposite of `sed`, where a bare `s///` only prints to stdout.
- `sd` preserves CRLF when it does rewrite a file, and with no file argument it
  reads stdin (`sed` stays usable for scripted, piped, non-interactive work —
  the CRLF patchers in `scripts/` rely on that).
- `rg` is the search tool here: `rg -n` for line numbers, `-g '*.go'` to glob,
  `-c` to count per file, `-l` filenames only. It honours `.gitignore`, so the
  large untracked `.agents/skills/` tree costs nothing.

### Orca CLI (`orca`)

- Two surfaces, one stack: `orca tab` drives your **already-running** app for
  exploring; `agent-browser` opens its own CDP session with the widest
  instrumentation (har, video, trace, axe-core, `vitals`). The shipping
  artifact is still a Playwright spec -- explore with Orca, pin it with
  Playwright, and reach for `agent-browser` only when a spec fails and you
  need the *why*.
- **Orca refs (`eN`) go stale the moment the DOM changes, so a `click` that
  reveals a form cannot be followed by a `fill` in the same invocation** --
  the fill silently misses. Re-run `snapshot` after each click, then fill.
- `orca linear issue <ID> --full --json` puts comments at **`result.comments`,
  not `issue.comments`**; the issue is `result.issue`, children
  `result.children`, relations `result.relations`, and there is no `parent`
  key. `orca linear create` has answered a transient `linear_network_error`
  GraphQL 503 -- `sleep 20` and retry, don't redesign around it.
- The Windows tool guide lives **outside the checkout** at
  `C:\Users\idols\DevWorks\agent-tool-guide-windows.md`, so searching the repo
  for it finds nothing. It carries the command-ownership table (which install
  owns `gh`/`go`/`docker`/`orca`/`agent-browser`), the
  two-installs-of-one-tool traps (`agent-browser` is npm-owned while mise
  ships a skills-less copy that wins PATH), and the browser-surface split
  above. Read it before improvising a tool.

<!-- verbatim source lines 1530-1546 -->

## Baseline verification traps

Two checks that look like they pass but do not:

- **The Postgres role is `musicops`, not `netrunner`** — `psql -U netrunner`
  fails with `role does not exist` and reads like a broken container. The role
  and database are both `musicops` (`docker-compose.yml:33-34`), but the
  **password is `${POSTGRES_PASSWORD}` from `.env`**, not `musicops`. Read it
  from the running container rather than guessing:
  `docker exec netrunner-postgres printenv | sed -n 's/^POSTGRES_PASSWORD=//p'`.
- **The volume `immich_pgdata` is not a NetRunner leak.** It belongs to the
  Immich compose project. A `pgdata`-outside-compose check must exclude it, or
  it reports a phantom leak forever.
- **Dev-stack probe users are kept on purpose across sessions** — pruning an old
  owner's rows can manufacture the very defect under test (deleting the job of
  the user with no successor creates the owner-less job DJI-583 reports). Add
  fixtures; don't sweep old ones.

## Intended destination: docs/go.md — API & data contracts, database drivers, pitfalls, Go toolchain, build/test/integration

<!-- verbatim source lines 233-354 -->

## API & data contracts (non-obvious)

- HTTP API is HTMX-first: `POST /api/auth/login` answers **302 + Set-Cookie
  with an empty body**; the `csrf_` cookie is minted by *any* request (even a
  404 like `GET /login`) — refresh it with BOTH `-b` and `-c` or the session
  cookie gets wiped. `csrf_` must NOT be `httpOnly` (the double-submit
  pattern reads `document.cookie` and echoes it as `X-CSRF-Token`); the
  *session* cookie is the httpOnly one.
- **`api` may import `config`; `config` never imports `api`.** There is no
  import cycle, so `config.BcryptMaxPasswordBytes` and
  `config.MinPasswordLength` are the single source of truth for the password
  bounds and any handler may read them directly instead of re-deriving a
  constant.
- **Playwright's `page.request` follows redirects**, so a handler that answers
  `302 + Set-Cookie` reports `200` and an assertion on the 302 fails against
  correct code. Pass `maxRedirects: 0` to see the real status.
- **JSON responses use PascalCase fields** (`ID`, `Name`, `SourceType`) —
  E2E must check `response.ID`, not `response.id`.
- Public: `/api/health` (no auth), `/api/auth/{register,login,logout}`
  (rate-limited). Pages under `/`, protected pages and `/partials/*` (HTMX)
  and `/api/*` CRUD groups require a session; profile writes are admin-only.
- **`BOOTSTRAP_ADMIN_EMAIL` proves an address, not a person (DJI-641).** The
  role is granted at registration only when the registrant also presents
  `BOOTSTRAP_ADMIN_SECRET` (>= `config.MinBootstrapSecretLength`, 16), and
  that proof is recorded durably as `users.bootstrap_enrolled_at`. A boot has
  no code to compare, so without the column a restart promotes whoever holds
  the address -- **gating only the registration trigger defers the hole by one
  restart**, measured live before the fix. The secret is compared
  constant-time (`services.VerifyBootstrapSecret`); an empty configured secret
  disables the bootstrap rather than meaning "any code"; production refuses to
  load with the address set and the secret missing. The two triggers are
  different code paths, so a change to one needs a test for the other -- and
  `bootstrap_enrolled_at` is nullable with no default on purpose.
  `GET /api/health` reports `database` unconditionally; `slskd` needs an API
  key, `disk` needs the library path, `gonic`/`navidrome` need their URL —
  assert the contract (every reported key carries a `status`), not a fixed
  key set. WebSocket: `/ws/events`, `/ws/jobs/:job_id`. Subsonic `/rest/*`
  requires the `.view` suffix. Route assertions should read
  `app.GetRoutes()` (filter by method — middleware shows as `USE`).
- When repinning a protocol/spec artifact, update the version and digest in the
  generator and all contract/docs copies, search for stale copies, regenerate
  and verify byte-for-byte output. Coverage claims must identify the actual
  route/handler and tests/counts; don't overstate what they prove.
- **The console streams a job the caller picked (DJI-562).** `GET
  /partials/console-jobs` fills `#console-job-picker` with the caller's
  queued and running jobs (an admin sees everyone's, capped at 25), and `POST
  /console/attach` resolves the picked job, checks ownership *before* any
  socket URL is rendered, and answers with the console region. Every refusal
  and every failure is a **200 that renders a partial**: htmx swaps only 2xx,
  so a 4xx would leave the pane naming whatever job it was attached to
  before.
- **A schedule names the job it runs, and the job type names the scope.**
  `POST /api/schedules` takes `job_type` (`sync`/`scan`/`enrich`) plus exactly
  one of `watchlist_id` (for `sync`) or `library_id` (for `scan`/`enrich`); a
  pair the type cannot use is refused 400 with the column it wanted. A
  schedule has no owner of its own — it inherits one from that scope, which
  is what a non-admin's list/toggle/edit/delete filter on.
- CLI (`netrunner-cli`): `status`, `config list`, `watchlist
  list|add|sync|import`, `library list|add|scan|prune|rm`, `profile
  list|add|rm|set-default`, `stats summary|jobs|library`.
- MCP tools (`backend/cmd/agent`, stable v0.0.1): 20 tools — read-only
  probes (`probe_system`, `read_config`, `list_*`, `get_stats`,
  `search_library`, `get_job_logs`) and stateful ones (`update_config`,
  `add_watchlist`, `sync_watchlist`, `enqueue_acquisition`, `bootstrap`
  (runs AutoMigrate, safe to retry), `scan_library`, `add_library`,
  `cancel_job`, `retry_job`). All return `mcp.CallToolResultError` on
  failure; read-only tools leave no partial state, write tools may leave a
  partially created row if a follow-up step fails.
- Models (GORM, `backend/internal/database/models.go`): `User`(1:N
  `Session`), `QualityProfile`, `Watchlist`, `Schedule`, `Job`(1:N
  `JobItem`,`JobLog`), `Acquisition`, `Library`(1:N `Track`),
  `MonitoredArtist`(1:N `TrackedRelease`), `MetadataCache`, `SpotifyToken`,
  `Lock`, `Setting`, `PeerReputation`. Schema sources:
  `ops/db/init/01-schema.sql` + `02-functions.sql` + `migrations/*.sql`;
  runtime `database.Migrate(db)` + AutoMigrate. **Measured 2026-10-08: no
  compose file mounts `ops/db/init/`** (`rg "db/init"` finds only docs and one
  Go test comment) and `01-schema.sql` defines just five tables -- `jobs`,
  `jobitems`, `joblogs`, `acquisitions`, `sources`, with no `users` and no
  `monitored_artists`. Read those files as the documented bootstrap path, not
  as a live mirror of the schema; a migration that has to land gets proved
  against a real database (see Common tasks 3).
- `interfaces.WatchlistProvider`:
  `FetchTracks(ctx, watchlist) ([]map[string]string, string, error)`,
  `ValidateConfig(config string) error`;
  `interfaces.SpotifyClientProvider`: `GetClient(ctx, userID)`.

## Database drivers

Driver auto-detects from `DATABASE_URL` (`.db` → SQLite WAL, `postgres://`
→ Postgres). **SQLite is single-writer only**: no `pg_try_advisory_lock`
(`TableLockManager` emulates via a `locks` table inside a transaction —
locks expire after 15 min, not cross-process-safe), no `FILTER (WHERE ...)`
(agent stats queries fail), GORM AutoMigrate only, `LiteFSGuard` checks
`/litefs/.primary`. Postgres: pooling, real session-level advisory locks,
`LISTEN/NOTIFY` job wakeup and console fan-out: the sender is two plpgsql
functions and their triggers, installed in one transaction by
`database.Migrate` on every boot (see `backend/internal/database/notify.go`)
— a job entering `queued` publishes on `opswakeup` for the worker's
listener, a `job_logs` insert on `opsevents` for the console's fan-out. The
`ops/db/init/02-functions.sql` bootstrap is documentation, not a live step:
no compose file mounts it and it attaches to a `joblogs` table the runtime
schema has not had for a long time. NetrunnerLite has no `NOTIFY` and keeps
polling, so this is a real edition difference.
Schema comes from the SQL bootstrap + AutoMigrate. The
`WorkerOrchestrator` takes advisory locks per scope ID before processing;
if `MaxConcurrentJobs > 1` with SQLite the worker warns at startup — use
Postgres for concurrent production workloads.

**Develop against Postgres (ADR 0004, 2026-10-09).** SQLite remains supported
as the reduced-capability **NetrunnerLite** edition, but it is no longer the
default we optimise for: "green on SQLite" is not evidence for a change that
touches claims, locks, wakeups, or aggregate SQL — check those on Postgres
before calling the change done. The dev database is the compose service:
`docker compose up -d postgres` (project `djinn-netrunner`, container
`netrunner-postgres`, publishing `127.0.0.1:${PG_HOST_PORT:-5432}:5432`), and
Infisical `dev`'s `DATABASE_URL` points at it. **Use the literal `127.0.0.1`,
not `localhost`** — `localhost` resolves to `::1` first here, the publish is
IPv4-only, and the server would dial nothing (the slskd health check already
logs `dial tcp [::1]:5030` for the same reason). The e2e overlay's
`e2e-postgres` publishes **no** host port, so a host run needs this service, not
the e2e one.

<!-- verbatim source lines 410-544 -->

## Pitfalls & Gotchas

- **Python's `open(path, "w")` defaults to the Windows locale encoding
  (cp1252), not UTF-8.** Writing an em-dash through it lands the single byte
  `0x97`, and the symptom is a *Go compile error* — `illegal UTF-8 encoding`
  — not a Python `UnicodeEncodeError`. Pass `encoding="utf-8"` explicitly on
  every write; the existing stdout/read rule below does not cover this, because
  reading decodes fine and the damage only appears in the file. Byte-probe with
  `py -c "d=open(f,'rb').read(); print([b for b in d if b>127])"` when a
  patch script rewrites a Go source file containing prose.

- **A `write_file`/heredoc round-trip mangles `"\n"` inside a Python patch
  script**, so the patcher ships with a real newline where an escape was meant
  (or vice versa). Build such literals from `chr(92) + "n"` / `chr(9)`, or
  mutate by LINE INDEX instead of by string anchor — that removes the whole
  class of quoting trap without depending on the writer's escaping.
- Prior-guide corrections: auth is session-cookie (not JWT+RBAC); rate
  limiting uses Fiber limiter defaults (no Redis); reverse proxy is Caddy
  (`ops/caddy/Caddyfile`), not Nginx; explicit `"admin"` role checks exist —
  keep consistent unless doing a coordinated RBAC refactor.
- `database.Migrate` contains PostgreSQL enum-to-text conversions; read it
  before modifying job state columns.
- `backend/entrypoint.sh` is a single-process bootstrap (dirs, logs, exec);
  compose runs `ops-web`/`ops-worker` as separate services with `command`
  overrides. Debug locally with `go run ./cmd/server|worker`.
- Spotify OAuth defaults the callback to
  `http://localhost:8080/api/auth/spotify/callback` unless
  `SPOTIFY_REDIRECT_URI` is set.
- **Pongo2 renders Go bools as `True`/`False`** (capitalized) — use
  `{% if field %}true{% else %}false{% endif %}` for lowercase (broke E2E on
  `Lossless: True`).
- **Pongo2 truthiness calls a nil pointer true**: it resolves the pointer
  to its zero value, so `{% if field %}` cannot guard a nullable one. A
  zero UUID made Add modals read "Edit" (nil the id out, as
  `libraries.go` does, or pass an explicit `IsNew`); a nil `*time.Time`
  reached the `date` filter and 500'd the whole list (`filter input
  argument must be of type 'time.Time'`) — such fields need a Go-side
  label (`Schedule.NextRunLabel`, `MonitoredArtist.LastScanLabel`).
- **pongo2's autoescape path *is* the `escape` filter** (`variable.go`), and
  `NewPongo2` never disarms it — so `{{ x | escape }}` is a *second* pass
  (`&amp;amp;`) and `|e` has the same effect. `| safe` is the opposite case: it
  *suppresses* autoescaping (`FilterApplied("safe")`), so it is never redundant
  and is the one filter that can turn a database row back into markup — ban it.
  The exemption is `AsSafeValue`, not a Go `template.HTML`, which pongo2 knows
  nothing about. `truncatechars_html`/`truncatewords_html` also return
  `AsSafeValue`, so a ban list must name both spellings.
- **`encoding/json` silently drops fields without JSON tags** — `source_uri`
  ≠ `SourceURI` (case-insensitive fallback doesn't cover underscores); both
  model AND input struct need tags (DJI-437).
- **HTMX only swaps 2xx responses** — 4xx/5xx paths no-op silently unless
  something renders them. `app.js`'s `htmx:responseError` handler shows the
  server's message inside the modal (or the region for a failed load) and
  discriminates on `requestConfig.verb`: the section regions also carry
  `hx-get`, so the target's attributes cannot tell a failed save from a
  failed load (DJI-438).
- **The CSP refuses htmx's own indicator styles.** htmx 1.9.10 injects
  `.htmx-indicator{opacity:0}` as an inline `<style>` block at DOMContentLoaded
  (unless `includeIndicatorStyles: false`). This app sends `style-src 'self'`,
  which refuses inline style *elements*, so htmx's copy never applies and any
  `.htmx-indicator` stays visible forever — the permanent "Searching…" on the
  browse page. The pair is now declared in `styles.css`, which `'self'` allows.
  Same rule for any `style="..."` attribute: it needs `'unsafe-hashes'` or
  `'unsafe-inline'`, so move it to a stylesheet instead of relaxing the policy.
- **A class merely *mentioned* in the CSS is not a styled class.** After `3734d90`
  the only surviving `.btn` in `styles.css` was inside a `:focus-visible` list and
  inside the `prefers-reduced-motion` block, so any "does this class appear in the
  stylesheet" check said yes while the button had no appearance at all. `declaredClasses`
  in `stylesheet_coverage_test.go` only counts an *unconditional* declaration, skips
  reduced-motion blocks and `@keyframes` bodies, and is why the deletion is caught
  rather than argued about.
- **Balanced tags are not a valid structure, and a browser spec asserts that a
  button exists, never what is printed inside it.** #344 shipped an artist card
  whose Sync button's opening tag was never closed: four `<button`, four
  `</button>`, so a tag-balance check passes on the defect that actually
  shipped. An HTML parser auto-closes the outer button at the inner one, so
  Sync rendered as an empty box -- its `aria-label` gave it an accessible name,
  which is exactly why the accessibility snapshot looked correct -- and its
  `Sync` text became an orphan sibling of the buttons. The full e2e suite
  passed. Assert on the PARSED tree, not on substrings: parse the pongo2 output
  with `golang.org/x/net/html` in `backend/internal/api/templates` and check
  each button has text and none is nested inside another. Playwright cannot
  cover this class; a spec asserts the control exists and what it posts.
- **`ops/web/templates` and `styles.css` drift silently** — Playwright asserts
  behaviour, and a raw native `<button>` passes every behavioural assertion.
  `TestTemplateClassesHaveStylesheetRules` is the gate. Classes with no rule must be
  added to `intentionallyUnstyled` with a reason; that register fails the build if an
  entry gains a rule or stops being used, so it cannot rot into a blanket exemption.
- **Every modal-bearing handler — create *and* update — must set
  `HX-Trigger: closeModal`** before returning its partial (DJI-440), or an
  edit leaves the modal open over an already-updated list. `hx-on:submit`
  cannot replace it: the native submit event has no `detail.successful`,
  and this app ships **htmx 1.9.10**, so htmx 2's `hx-on::after-request`
  does not exist here either.
- **Pongo2 `{# #}` comments cannot span lines** — keep template comments
  single-line.
- **Feature pages are pinned by their specs**: every page keeps a
  `.page-header h2`, and its region partial keeps the `.section-header` copy
  with the Add button, so the title legitimately appears twice. Deduping
  either one is a spec change, not a tidy — it needs all seven partials and
  five specs together, or it breaks 11 tests.
- **`c.Is("form")` is always false**: Fiber's MIME table has a `json` key
  but no `form` key, so the check never matches (it hid the
  unchecked-checkbox handling for watchlists, profiles and schedules). Test
  the header — `strings.HasPrefix(c.Get(fiber.HeaderContentType),
  fiber.MIMEApplicationForm)`, see `isFormPost` in `auth_context.go`.
- **Inline `<script>` never runs here**: `main.go` and the Caddyfile both
  set `script-src 'self'`, so script inside a template is dead code in every
  environment — handlers belong in `ops/web/static/js/app.js`.
- **Form posts need `form:` tags beside `json:`**, and an empty `<select>`
  cannot unmarshal into a `uuid.UUID` (the decoder fails the *whole* body,
  so the error reads `invalid request body`, not the field). Take such
  fields as `string` and parse; `uuid.Nil` also cannot be stored where a
  foreign key exists, so "use the global default" has to resolve the
  default row (`WatchlistHandler.resolveFormProfileID`, `artists.Add`).
- **A mutation response renders the whole region partial**, so its swap
  target must be the region with `innerHTML` (`#X-region`, as `/playlists`
  and `/jobs` already did). Targeting the region's inner `#X-list` with
  `outerHTML` nests a second region inside the first — a duplicate Add
  button and section title on every save.

- **`assert.Regexp(t, rx, str)` takes the string to match as the THIRD
  argument.** Passing the message there makes the guard compare your message
  against its own pattern and fail for a reason unrelated to the code under
  test. When an exact substring will do, use `assert.Contains` instead.
- **A template guard asserting "no attribute X" by substring false-positives on
  attribute VALUES.** `hx-include="closest [role='listitem']"` contains `role=`,
  so `assert.NotContains(openTag, "role=")` fails on correct markup. Match an
  attribute as `(?:^|\s)role="` — whitespace before it, and the quoting it takes.

- **`A && B && CMD &` backgrounds the entire chain**, not just `CMD`. In a
  probe that captures a file hash, renames the file, starts a server and
  restores it, the `&` swept the hash and the rename into a subshell: the
  foreground compared its restore against an *empty* variable and reported
  the mismatch as `ENV_MISMATCH`. Background the one long-running command.

<!-- verbatim source lines 603-654 -->

### Go toolchain & dependencies

- CI pins `go 1.27.5` (setup-go) and the Docker builder
  (`golang:1.27.5-alpine`) agree, `backend/go.mod` is
  `go 1.27.5`, and the framework is **Fiber v3**
  (`github.com/gofiber/fiber/v3 v3.5.0`) — the v2→v3 move is what put
  `c.Scheme()` and `middleware/static` + the `adaptor` package in
  `cmd/server/main.go`, so a cookbook snippet written against v2 usually does
  not compile. Never let `go get`/`go mod tidy` bump the `go` directive —
  check it LAST, after tidy (any module requiring a newer Go forces it up).
- The `test` workflow runs govulncheck and fails CI on reachable CVEs.
  Downgrading transitive deps to appease the directive reintroduces CVEs —
  keep master's dep versions and add new libs at releases the pinned Go
  satisfies.
- **A pinned tool's PATCH level matters as much as its minor, and a pin the
  runner's Go cannot satisfy fails as a *phantom* scan.** Two measurements,
  both from `.github/workflows/ci.yml` (2026-10-14):
  * `govulncheck` is **pinned**, not `@latest` (`@v1.8.0`). The step that ran
    `@latest` while `go-version: 1.25.13` was pinned fetched the `go1.26.9`
    toolchain v1.8.0 requires and died verifying it (`reading
    https://sum.golang.org/lookup/...: 404 Not Found`, exit 1) in the
    *Vulnerability scan* step — nothing was scanned and nothing in the diff
    was involved (E2E and Integration were green on the same commit).
  * On Go **1.27.0** the scan reported 11 stdlib findings whose fix is
    **go1.27.2** (`net/http`, `net/http/internal/http2`, `html/template`,
    `crypto/tls`, `net/textproto`); the 1.27.2 pin clears them. The
    `go-version` pin must be >= the newest `Fixed in: go1.x.y` the scan
    reports for the standard library, or the job fails on findings the
    toolchain itself carries.
  Read a release's `go` directive before bumping a pin
  (`curl -s https://proxy.golang.org/golang.org/x/vuln/@v/v1.8.0.mod`), move
  the pin and `go-version` together, and treat every `@latest` install step
  as the same hazard.
- **Secret scanning is a habit here, not a gate.** No workflow runs `gitleaks`
  or `trufflehog`; the only reference is `gitleaks git --staged --redact` in
  `docs/superpowers/plans/2026-10-07-artist-provenance-and-repoint.md`, and a
  staged scan never sees history. A full-history scan finds **15 items across 8
  commits**, all pre-dating 2026-10-08 and all harmless once read: 9 are false
  positives (agent index files mapping a source path to a 32-hex content hash —
  the rule's `auth` keyword matches the *filename*, e.g.
  `"backend/internal/api/auth.go": "fc7beb7b…"`), 3 are the literal placeholder
  `admin:PASS` in a curl example, 2 are the checked-in `e2e-` test key, and 1 is
  spotDL's publicly-published OAuth client secret in `spotify_spdc.go` (real,
  third-party, not rotatable by us). Detail and the allowlist decision:
  `docs/SECRET_SCAN_FINDINGS.md`. One trap found the hard way: **a report that
  quotes a flagged line becomes a finding itself** — Sourcery's check failed on
  that document's first revision because it reproduced the runbook's curl line.
  Mask the value and say in the text that you masked it.
- Runner Go installs can be transiently corrupted (`compile: version X does
  not match go tool version Y` in stdlib internals unrelated to your diff) —
  re-run before debugging.

<!-- verbatim source lines 992-1169 -->

### Build, test & integration

- **The `:memory:` SQLite test DB does not enforce foreign keys**, so a
  zero-UUID/FK violation passes the unit test and only fails on the live
  Postgres stack; assert the resolved value, not merely "not 400".
- **Templates, CSS and JS are baked into the images** (no bind mounts): a
  template or `app.js` change is invisible until
  `up -d --build`, and the running container's copy is what the browser gets.
- CI has no `gofmt` gate (the lint job is disabled pending
  golangci-lint support for the pinned Go line); `go vet ./...` is the gate,
  and `gofmt -w` would
  flip this repo's CRLF Go files to LF — format-check an LF copy instead
  (`cp f .art/f.go`, then `gofmt -l` / `gofmt -d` on the copy) -- and **strip the
  CR first** (`tr -d '\r' < f > f.go`): a plain `cp` of a CRLF file leaves the
  copy CRLF, and `gofmt -l` then reports *every* line as changed, which buries
  the real hunks and makes a clean file look violated.
- **The local Postgres gate refuses on this machine, and it is the NOTIFY tests,
  not your diff.** `pq.Listener.Listen` never returns here (goroutine blocked in
  `sync.Cond.Wait`, `lib/pq/notify.go:570`, reached from `newNotifyListener`), so
  `./cmd/worker`'s `TestListenNotifyInterop` and both `./internal/api` sender tests
  *hang* until the gate's per-package timeout -- which reads as "the api package is
  slow" and costs 20 minutes before it fails. `pg_stat_activity` says which side is
  stuck: one connection `idle` in `ClientRead` with the test binary at ~0 CPU means
  the Go side, not the database. Attribute it in a detached worktree at master
  (`git worktree add --detach /c/tmp/wt <sha>`); the PR's `postgres` job (~30s on a
  runner) is the authority for tests that pass there and hang here.
- **Because there is no gofmt gate, a committed file can carry a violation.**
  `main.go` held two (an unaligned `KeyLookup:` and a tab before a trailing
  comment) and `artist_card_actions_test.go` was missing its final newline until
  2026-10-08. When `git status` shows whitespace-only noise, run `gofmt -d` on
  **both** the HEAD blob (`git show :path`) and the working copy: the working
  copy is not necessarily the damaged one.
- **A `git status` entry whose blob is identical is a stale stat cache, not an
  edit.** `git hash-object f` equals `git rev-parse :f` while `git status` still
  lists `f` as modified — usually after a patch script rewrote the file with the
  same bytes. `git update-index --refresh` may not clear it; `git add -- f`
  does, and stages nothing because the content matches.

- **`backend/internal/api/templates` is a separate package whose tests read
  `ops/web/templates/**` off disk.** `go test ./internal/api`, and any `-run`
  filter that names a package, will not run it — that gap shipped a red `test`
  job while local filtered runs were green. Name the package, or run `./...`.
- **`go test` caches a mutated template, because the template is not part of
  the cache key.** The test binary is a function of the Go sources only; the
  pongo2 templates are read off disk at runtime. A mutation harness that
  breaks a template and omits `-count=1` gets
  `ok .../internal/api/templates (cached)` on the broken tree — the most
  expensive way to prove nothing (found proving the DJI-619 Sync-button fix).
  Every template-mutating check runs with `-count=1`.
- **`internal/api/acceptance_test.go` sits behind `//go:build integration`,
  and no CI job passes that tag for `internal/api`** — the `test` job runs
  `go test $(go list ./... | grep -v /integration/)` with no tags, and the
  integration workflow runs `./internal/integration/...` only. Its five
  `TestAcceptance_*` tests (library CRUD, artist CRUD, schedule CRUD, role
  isolation, dashboard scoping) therefore never run in CI. Measured
  2026-10-14: `go vet -tags integration ./...` exits 0 and
  `go test -tags integration ./internal/api -run TestAcceptance` passes, so
  they are live-but-unrun rather than broken — run them by hand when touching
  ownership scoping. (The comment in that file saying Toggle is uncovered is
  stale: `TestSchedulesOwnership_CoversLibraryScopes` toggles the owner's row
  and asserts the flip, and asserts a stranger's 404.)
- **A migration's SQL and GORM's AutoMigrate can disagree on a column name.**
  `ops/db/init/migrations/2026_03_04_006_artist_tracking.sql` declares
  `monitor_eps` while AutoMigrate derived `monitor_e_ps` for the same field
  (`MonitorEPs` in `models.go`), so a database bootstrapped from the SQL file
  got one, the other, or both: GORM wrote `monitor_e_ps` while `monitor_eps`
  stayed at its NOT NULL DEFAULT TRUE, and anything reading the SQL name saw a
  setting nobody chose. Reconciled 2026-10-14 (DJI-635, answering DJI-618):
  the model now carries `gorm:"column:monitor_eps"`, `database.Migrate` calls
  `reconcileMonitorEPsColumn` **before** AutoMigrate (it is additive, so it
  would otherwise add a second column and keep the stale one's value -- where
  both exist the GORM-written one wins, because that is where the writes were),
  and `ops/db/init/migrations/2026_10_08_002_reconcile_monitor_eps_column.sql`
  repairs an `ops/db/init/` bootstrap by hand. Held by a test that reads the
  column name out of the SQL file rather than restating it, plus a
  Postgres-gated migration test in the gate -- and by that test's inverse, which
  is the lesson: the SQL file is the documented bootstrap path, not a live
  mirror of the schema, so prove a schema change against a real database
  (Common tasks 3).
- **`internal/services` can exceed go test's default 10m0s.** One ffprobe-backed
  download-probe test ran 9m46s on a loaded box while the package totals 177s
  unloaded and CI's whole `test` job 5m24s, so `panic: test timed out` there is
  a wall-clock hazard, not a failure: use `go test ./internal/services -timeout 30m`.
- **Line endings are mixed per-file in this repo**: most files are CRLF but
  `acquisition_pipeline.go` (among others) is LF. Detect the dominant ending
  before patch-scripting and preserve it — forcing CRLF onto an LF file
  corrupts it (CRCRLF), and str_replace anchors written with the wrong ending
  silently match nothing. An editor-style rewrite is the trap that actually
  bit: `artists.go` (pure LF) came back all-CRLF as a **916-line phantom
  diff** whose only real change was 2 lines (2026-10-07 artist-provenance
  plan; ledger in `.superpowers/`). Re-apply such an edit from the file's own
  bytes, preserving its endings, and check the diff size — a phantom diff
  hides the real one.
- `py -c "print(...)"` with emoji/box-drawing output dies with cp1252
  `UnicodeEncodeError` (MSYS pipes it fine) — start such scripts with
  `sys.stdout.reconfigure(encoding='utf-8', errors='replace')`. Same for
  reading JSON from `gh api` (codebot names contain emoji): use
  `io.open(..., encoding='utf-8')`, never the cp1252 default.
- **`write_file` can report success while the file never lands** (seen twice:
  `backend/_patch/dji501_fix_overlay.py`). After a write that later steps
  depend on, `ls` the path before running it — and prefer direct
  `str_replace` edits for one-off fixes when a script keeps failing to write.
- `PORT=0` is exported by this environment, making
  `go test ./internal/config` fail (`TestLoad_Defaults: cfg.Port = "0", want
  "8080"`). Run Go tests as `PORT= go test ...` — environmental, not a repo
  bug; don't "fix" config.go.
- **`ENVIRONMENT=production` and `CONFIG_ENV=production` are exported too**, and
  they fail the same package for a different reason, so clearing only `PORT`
  leaves three tests red and reads as a code bug. Measured 2026-10-07:
  `TestLoad_Defaults: cfg.Environment = "production", want "development"`,
  `TestLoad_ConfigEnvDefaultsToEnvironment`, and `TestLoad_JWTSecretAutoGenerated`
  (production without `JWT_SECRET` refuses to load). The whole set clears with
  `env -u ENVIRONMENT -u CONFIG_ENV -u PORT go test ./internal/config` -> `ok`.
  Check what the shell actually exports before believing a config failure:
  `env | grep -E '^(ENVIRONMENT|CONFIG_ENV|PORT|NETRUNNER)'`.
- **A probe must establish every precondition it asserts.** The ga-probes
  refusal probe asserted a library existed (correctly — its `toHaveLength(0)`
  over an empty list passes vacuously) but registered none, so it died on its
  own guard when `scripts/mutation-check.sh` ran it alone on a fresh DB. The full
  e2e suite passed on a library an earlier spec left behind: **an ordered suite
  hides a missing precondition, and only the isolated run finds it.** This was
  the third weekly `Mutation checks` failure in a row, each cycle's *control*
  run red. Run any probe standalone (`--grep <title>`, `env -u CI`) before
  believing it.
- The scanner indexes with a 4-goroutine pool, so a `:memory:` SQLite test
  DB gives each pooled connection its own database ("no such table"). Use a
  file-backed DSN under `t.TempDir()` closed via `t.Cleanup` — Windows
  refuses to remove the directory while the DB file is open.
- `cmd/cli` tests swap package globals (`db`, `cfg`, `jsonOutput`, `osExit`).
  Stub `osExit` before any test that can reach `handleError`, or the real
  `os.Exit` kills the test binary mid-run. `setupTestDB`'s `:memory:` is
  unsafe there for the same pooled-connection reason — file-backed DSN under
  `t.TempDir()`.
- `acquisitionPipeline` test fixtures must set `ctx: context.Background()`:
  the probe stage calls `context.WithTimeout(p.ctx, ...)`, which **panics**
  (`context.WithDeadlineCause`) on a nil parent — the failure surfaces as a
  crashed stage, not an assertion.
- ffmpeg/ffprobe are mise-installed; several tests skip without them
  (`requireProbeTools`). Two PATH layers needed: the WinGet Links dir (so
  mise *shims* can find mise itself — without it every shim dies with
  `mise-shim: failed to execute mise: program not found`) and
  `.exe`-suffixed shim copies in a PATH dir (Go's `exec.LookPath` only
  accepts PATHEXT extensions). Recipe:
  `mkdir -p ~/.ffbin && cp .../mise/shims/ffmpeg ~/.ffbin/ffmpeg.exe && cp .../mise/shims/ffprobe ~/.ffbin/ffprobe.exe`
  then
  `PATH="/c/Users/idols/AppData/Local/Microsoft/WinGet/Links:$HOME/.ffbin:$PATH"`.
  ffmpeg 9.0.1.
- Full `internal/services` suite takes ~65–95s (longer when ffmpeg is
  reachable and probe tests stop skipping).
- Integration suite: bring up `docker-compose.integration.yml` (services
  `netrunner-postgres/navidrome/slskd-integration/app`, app on port 18080),
  run with `INTEGRATION_TESTS=1 INTEGRATION_BASE_URL=http://localhost:18080`.
  Without the env vars, tests are excluded by build tags or fail with
  misleading connection-refused.
- Integration mock slskd contract: download polls must return state
  `"Completed, Succeeded"` (exact string — `IsSucceeded` requires it) and
  search `"state":"Completed"`, else waits burn full budgets (30s search,
  75s download). This exact quirk once caused a pipeline E2E skip.
- Integration smoke tests (`TestSmoke_Library_CRUD`, `TestSmoke_Quota_Warning`)
  delete the library at `/app/music` first — leftover demo libraries there
  fail with `update or delete on table "libraries" violates foreign key
  constraint "fk_tracks_library"`. Delete those rows (`DELETE FROM tracks
  WHERE library_id IN (SELECT id FROM libraries WHERE path='/app/music')`,
  then the library) before suspecting a regression.
- Libraries and monitored artists are owner-scoped (`owner_user_id`): a
  fixture from an earlier session's user is invisible to a new session's API
  calls (`{"error":"artist not found"}`, empty Subsonic `getIndexes`) —
  re-point ownership (`update monitored_artists set owner_user_id=<id>`)
  instead of recreating fixtures. Library creation at an existing path is
  idempotent for the same owner (200, same id) and 409 + HTMX error partial
  for another owner's path (used to be a bare 500).
- Route-table assertions read `app.GetRoutes()` (method + full path), not
  endpoint probes; group middleware appears as a `USE` route, so filter by
  method before asserting no endpoint exists under a prefix. Subsonic's
  `.view` suffix deserves assertion across the whole `/rest` family — a
  violation surfaces as `Cannot GET` (missing-route message), not a naming
  error.

## Intended destination: docs/linear.md — Linear CLI, webhooks, MCP quirks (read before Linear work)

<!-- verbatim source lines 655-889 -->

### Linear: `orca linear` for one ticket, `scripts/linear.py` for a project body

`orca linear` is the Orca app's Linear integration and the fastest surface for a
single ticket: `orca linear issue <id> --full --json` returns the description,
**comments**, children, attachments, relations and activity in one call. That is
the thing `scripts/linear.py` cannot do at all — it has **no comment-read
command**, so DJI-560's three-comment thread was unreadable from this repo until
the Orca CLI existed.

Verbs: `issue`, `search`, `list`, `list-issues`, `save-issue`, `status set`,
`assignee set|clear`, `priority set|clear`, `estimate set|clear`,
`due-date set|clear`, `label add|remove|set`, `comment add`, `attach`, `create`,
`relation add|remove`, `project list`, `team list|states|labels|members`.

- `--current` resolves the worktree's **linked** issue and fails with
  `linear_no_linked_issue` when the worktree was never linked (this one is not),
  so pass an explicit id.
- `orca linear project` is list-only; a **project body** still needs
  `linear.py project-body`.
- `comment add` and `save-issue` take `--body-file <path|->`; as with a body,
  compare against the read-back rather than what you sent.
- Writes are single-attempt. `linear_write_unconfirmed` carries either a
  replayable `writeId` (retry once, same body and the explicit ids it carries —
  never swap them for `--current`) or a read-back instruction; never reuse a
  `writeId` from another command's error.
- Status moves: start-of-work is allowed only from `triage`/`backlog`/
  `unstarted`, and only when the target state was named by the user or a trusted
  non-Linear instruction. Otherwise leave the state and say so.
- Version-matched guide: `orca skills get orca-linear` — the bundled skill names
  are `orca-linear` and the legacy `linear-tickets`, but the CLI namespace is
  `linear`.

`scripts/linear.py` is still how a project body is edited, and the MCP connector
still works for one-off lookups — but three of its behaviours make it the wrong
tool for anything load-bearing.

**`ProjectUpdateInput.content` is a separate field from `description`.**
`description` is the ~127-char one-line summary; the body is `content`, also
readable as `project.documentContent.content` (58KB for P-DJI-28). Editing a
project body is a read-modify-write of ONE field — `linear.py project-body`
prints a diff, writes, then re-reads. Never resend a whole description: it is a
blind write that no test can inspect.

**Linear normalises markdown on write.** A table separator sent as `| --- |`
stores as `| -- |`, and a trailing newline is stripped. Compare against what came
BACK, not what you sent — `project-body` warns when they differ, and that warning
is expected, not a failure.

**A body read back from the API is markdown, not elements.** A mention is
`[DJI-546](https://linear.app/djinnet/issue/DJI-546/...)`; `<issue>` /
`<pull-request>` are the connector's rendering. Flatten `[x](url)` to `x` before
asserting structure.

**Only a full `linear.app` URL becomes a link, and only in a body.** Measured
by writing the same four forms to a project body and to a comment and reading
back what Linear stored:

| written | project body | comment |
| --- | --- | --- |
| bare `DJI-591` | plain text | plain text |
| bare inside prose | plain text | plain text |
| `owner/repo#317` | plain text | plain text |
| `https://linear.app/.../DJI-593` | **becomes a link** | plain text |

So a resend MUST carry full URLs; bare identifiers and `owner/repo#NNN` render as
dead text. (An earlier entry here claimed the opposite — it was inferred from a
probe where a URL was present, and misattributed the linking.) The two surfaces
differ, so do not assume a form that links in one links in the other. A
`<pull-request>` element whose label disagrees with the PR is still normalised to
the PR title; the URL form sidesteps that.

**GraphQL field names and variable types are validated before execution.** Each of
these cost a 400 before it was pinned down:
  * `ProjectFilter` has NO `identifier` field (only `id`, `name`, `slugId`, ...).
    `project(id: "P-DJI-28")` takes a human identifier directly, so prefer it.
  * `project.id` is `ID`-typed: declaring `$pid: String` is a validation error.
  * `Query.issues` has no `project`/`state` argument — they belong in `filter:`.
  * **`IssueCreateInput` and `ProjectCreateInput` want OPPOSITE team fields.**
    The project needs `teamIds` (an ARRAY); the issue needs `teamId` (singular
    `String!`). Measured 2026-10-07 — a create using the project's array shape
    against an issue is refused naming `IssueCreateInput.teamId`, and the two
    complaints appear together, which reads like one input with two problems
    rather than "wrong shape for this mutation". Singular `teamId` on a
    *project* is rejected by name, so the error genuinely points both ways.
  * **`projectCreate.description` caps at 256 characters** (measured by
    bisection, not assumed). The long body goes in **`content`**, a separate
    field — the same `description` vs `documentContent.content` distinction
    below, and it bites on create as well as update. A body of any real length
    fails with `Argument Validation Error` and no field named, so bisect the
    length before suspecting the content.
  * `WorkflowState` has no `category`, but `type` is enough to move a ticket by
    name without hardcoding UUIDs.
  * `Issue.projectId` is NOT selectable — Linear answers `Cannot query field
    "projectId" on type "Issue". Did you mean "project"?`. Select
    `project { id }`. Print the HTTPError BODY when a raw request 400s: a bare
    "HTTP 400" names none of the four fields above and cost three blind retries.

**HTTP 200 can carry a populated `errors` array.** Every helper in the CLI
refuses to treat that as success — treating it as success is how a probe reads a
failed field as "empty" and reports data loss that never happened.

Rate limits are 2,500 requests/hour per user (shared across keys) and
3,000,000 complexity/hour, exposed as `X-RateLimit-*` headers, which the CLI reads
to throttle itself instead of discovering the ceiling by failing.

Credentials live in `~/.linear_token` (0600) or `LINEAR_API_KEY`; the drain token
in `~/.linear_drain_token` or `LINEAR_DRAIN_TOKEN`. **Never in the repo's `.env`**
— both app services declare `env_file: .env`, so a key there is injected into the
web and worker containers. The user's interactive shell exports never reach the
agent's shell either; a `0600` file outside the checkout is the only handover
that works.

**A filed description does not come back from `issue-list --json`** — the field is
omitted, so it reads as 0 chars and looks like data loss when nothing was lost.
Read a body back through the API (`{issue(id: "DJI-601"){description}}`) or MCP
`get_issue` before claiming a write landed. A create that returned a URL is not
proof the evidence survived Linear's markdown normalisation.

**`linear.py issue-list` with no filter returns HTTP 400 -- `query()` is not a
valid signature.** `cmd_issue_list` builds `"query(%s){ issues(...) }"`, so an
unfiltered call emits `query(){ ... }` and Linear answers `Syntax Error:
Expected "$", found ")"` (GRAPHQL_PARSE_FAILED). Pass `--project`/`--state`, or
build the signature only when `decls` is non-empty (`"query"` plus
`"(%s)" % decls` when there are any). Filtered calls are unaffected, which is
why it went unnoticed. When the script is unusable, `orca linear issue <ID>
--full --json` reads the same data.

Tests: `python scripts/test_linear.py` (offline, no key). Mutation proof:
`python scripts/linear_mutation_check.py` (9/9 caught, 3/3 controls green).

**Project state (2026-10-08).** `P-DJI-29` now runs **NR01-NR28**: NR26
(DJI-620, podcast), NR27 (DJI-621, chat) and NR28 (DJI-622, jukebox) were added
after NR01's audit found eleven spec endpoints no ticket owned. `P-DJI-28` is the
v0.0.2 streaming project; `P-DJI-51` holds six issues. NR17 (DJI-578) is the gate
and is `blockedBy` NR05-NR16 **and NR22-NR28**: the relations already carried
NR22-NR25, and NR26-NR28 were added to match, because a gate that closes over
only its original blockers can go green while the later catalogue groups are
absent.

**Linear's GitHub integration links on merge, keyed by identifier.** A merged PR
whose title or body names `DJI-nnn` is attached to that issue automatically
(DJI-600 carries PR #332 this way), and the ticket then moves per the team's
automation. Two consequences: an **open** PR legitimately shows no attachment
yet, and a manual `orca linear attach` would leave a *second* one once the merge
lands. Check that the PR body names the identifier, and do not attach by hand.

**The *state* moves earlier than the attachment -- at PR open, not at merge.**
Naming the identifier in a PR title or body moved DJI-635 to Done when the PR was
created (`createdAt` 06:51:44, ticket `completedAt` 06:51:49) and its merge was
18 minutes later (`07:09:10`, measured 2026-10-14). A ticket reading `Done` is
not evidence that anything merged -- read `gh pr view <n> --json state` first.

- `orca linear` needs the Orca **app running** (`orca open`); without it every
  verb fails with `Could not connect to the running Orca app`. `scripts/linear.py`
  needs no app — `comment`, `state` and `issue-list` carried a full reconciliation
  pass (comment, move state, read back) with Orca closed.
- **`scripts/linear.py issue` cannot create an issue**: it sends no team, and
  Linear requires it — `Field "IssueCreateInput.teamId" of required type
  "String!" was not provided`. Create via the MCP `save_issue` with `team`
  (name or id); `teamId` is rejected there as an unrecognized key. Passing
  `state` on create saves the follow-up call.

### Linear webhooks (`ops/linear-webhook`)

Linear requires a **public, non-localhost HTTPS** endpoint, expects 200 within
**5 seconds**, retries only **3 times** (1 min / 1 hr / 6 hr), and may then
**disable the webhook until a human re-enables it**. That is why the receiver is
a Cloudflare Worker rather than a laptop listener: a machine that is asleep misses
events exactly when there is no retry budget left, and `cloudflared` here has no
`cert.pem`, so a quick tunnel would hand Linear a new random hostname on every
restart. Push to an always-on endpoint; the laptop drains the queue on demand.

The Worker verifies HMAC-SHA256 over the **raw** body against the
`linear-signature` header (constant-time compare), refuses a delivery whose
`webhookTimestamp` is more than 60s old, and dedupes on `Linear-Delivery` so
Linear's retries are acknowledged but not stored twice. `GET /events` exposes the
whole queue, so it is gated by `DRAIN_TOKEN` and fails closed when unset.
`updatedFrom` is retained — it is what makes a state change legible with no
follow-up query.

Tests: `cd ops/linear-webhook && node --test "test/*.test.mjs"` (14, offline).
Writing tests against it: Cloudflare's `KV.get(key, "json")` parses the stored
string, so a fake KV that ignores the type hint returns a raw string where the
Worker expects an object and fails as a phantom Worker bug.

Registration is scripted rather than a UI step — the signing secret is readable
via the API, so nothing sensitive is copy-pasted:

```bash
python scripts/linear.py webhook-register --url https://<worker>.workers.dev --print-secret
python scripts/linear.py events --url https://<worker>.workers.dev --since 0
```

### Linear MCP quirks

- **Every array argument arrives as an object** and fails schema validation:
  `save_issue.labels`, `list_issues.fields`. `priority` arrives as a string and
  fails; omit it. **Scalars work**, including `save_project.description` as one
  full string.
- **`patch` is unusable — do not spend calls rediscovering that.** It rejects a
  multi-op array, a bare op object, a *single-element array*, and a JSON string
  (all `expected array, received object`), on both `save_project` and
  `save_issue`. Linear's own API has no `patch` on `Mutation.projectUpdate`
  either (`Unknown argument "patch"`), so **a project description can only be
  changed by resending `description` in full** — not a connector limitation to
  work around, the only capability available.
- **Booleans are coerced to strings** and fail: `get_issue(includeRelations:
  "true")`. Omit the flag.
- Linear re-renders a GitHub PR URL as a `<pull-request>` element, and a bare
  markdown link inside prose sometimes nests duplicated ones. Reference a PR
  as plain `owner/repo#NNN`, never a URL, and always read a saved project
  description back to check for doubled elements.
- **A project body lives in `project.documentContent.content`, not
  `Project.description`** — the latter is the ~127-char one-line summary, so
  reading it to check a large body looks like catastrophic data loss and is not.
  The body is markdown and a mention is an ordinary link
  `[DJI-546](https://linear.app/…)`; the `<issue>`/`<pull-request>` elements are
  the connector's rendering. Flatten `[x](url)` → `x` before asserting structure.
- **Write full `linear.app` URLs, never bare identifiers or hand-authored
  `<issue id=…>` HTML.** Only the URL form links, and only in a body: bare
  `DJI-548` and plain `owner/repo#NNN` were both measured storing as plain text,
  in a body *and* in a comment. Hand-authored element HTML is also wrong, since
  the connector's rendering is not the storage form. Probe the round-trip on a
  throwaway before a full resend — one canceled issue buys certainty, and this
  entry was wrong once already.
- **The user's shell exports never reach the agent's shell** (each command is a
  fresh process from the orchestrator). Hand over a credential via a `0600` file
  outside the checkout; never `.env`, which both app services read via `env_file`
  and would inject into the web and worker containers.
- **Ticket state drifts from merges in both directions**, so reconcile it in the
  *same pass* as the merge (an operator standing rule): DJI-590 was marked Done
  before its merge landed, while DJI-524/529/534 stayed open long after their
  code shipped. Set state from the merged commit — never from the PR's intent —
  and post the commit hash as the evidence.

## Intended destination: docs/pipeline.md — acquisition pipeline, library scanning, media tagging, product-fact stories

<!-- verbatim source lines 1170-1280 -->

### Acquisition pipeline & library scanning

- `Track.Path` is `not null` + `uniqueIndex`: a scanner that forgets it
  inserts one `path=''` row then fails every later file on `idx_tracks_path`
  while the job still reports "Completed" — a scan of N files silently
  yields 1 track and nothing can stream. `/api/libraries/:id/tracks` nests a
  zero-valued `library` object, so grepping that response for `"path":""`
  false-positives; match on the library path prefix instead.
- The worker dispatches on `job_type` and fails unknown types with
  `unsupported job type: <x>`. It runs **several jobs concurrently** (three
  acquisition jobs observed `running` at once under one `worker_id`) — a
  stalled item blocks only its own job. `WatchlistHandler.SyncWatchlist`
  must create type `sync` (not `watchlist_sync`) with `ScopeType:
  "watchlist"` — exactly what `SyncHandler.Execute` requires.
- The acquisition library client is optional and arrives as a
  `SubsonicClientInterface`. A typed-nil `*SubsonicClient` is NOT a nil
  interface, so `stageCheckLibraryIndex`'s `library == nil` guard passes and
  `Search3` panics — pass a genuine nil interface from the worker AND keep
  the nil-receiver guard in `doRequest`.
- A peer that answers but never sends (`Queued, Remotely`) is abandoned
  after `remoteQueueGrace` (45s) — but only when another candidate remains;
  with `DownloadWaitOptions.HasAlternatives=false` (last candidate) the full
  timeout applies. `CancelDownload` is
  `DELETE /api/v0/transfers/downloads/{user}/{id}`; slskd answers **204 No
  Content** even for unknown ids (never 404) — 200/204/404 all mean "gone".
- Downloaded bytes are validated by `AudioProbe` (ffprobe) and it **fails
  open**: missing/unstartable binary → `ErrProbeUnavailable`, file imported
  with a warning. Only `*exec.ExitError` means ffprobe actually judged the
  file; a cancelled *caller* context is deliberately not a verdict — reading
  either as "unplayable" deletes valid audio. Validation runs per candidate
  *inside* the download loop, so one truncated file is just another failure
  reason and the next peer can still satisfy the item.
- Scanning a SQL column into a GORM field named `Name` reads the `name`
  column, not the aliased one: `SELECT DISTINCT artist` into it yields empty
  strings (the cause of DJI-487's nameless Subsonic artists). Alias the
  column to `name` or tag the field.
- Job cancellation is cooperative: `POST /api/jobs/:id/cancel` only flips
  the row; the worker notices on its next round-robin tick. An idle job
  finalizes through a different path than a running one; a job whose worker
  died (container rebuild) sits `running` with no `finished_at` until the
  janitor stamps it.
- `cleanupEmptyStagingDirs` compared an **absolute** `stagingRoot` against a
  possibly-relative `dir`; `filepath.Rel` errors on the mixed pair, so the
  sweep silently never ran under the default relative `./downloads` staging
  path (it only worked with absolute paths — hence "fine" in Docker and
  `t.TempDir()` tests). Both sides must be made absolute first.
- The MusicBrainz recording-ID dedup branch (3.5 of `importFile`) and album
  branch (3.6) both go through `discardStagedDownload`, which removes the
  file then sweeps upward, stopping at the first directory still holding
  entries (whole-album downloads are many items sharing one folder — an
  eager sweep would delete a sibling another item still needs).
- `importFile`'s error return reaches `failItem` via `ProcessItem` →
  `ExecuteItem` — returning an error IS the correct fail-and-retry path. A
  dedup branch that ignores its `Updates(...)` error and returns `nil` is
  worse than a failure: the worker reports success while the row stays
  `running`, so nothing re-claims it and no retry is scheduled.
- Identity lookup must distinguish "not found" from "query failed":
  `gorm.ErrRecordNotFound` = genuinely new (fall back to filesystem, then
  tag casing); any other error must abort via `ErrIdentityLookup` — falling
  back on a failed query can point a repair at the wrong destination folder.
  Same shape for `findExistingAlbumAcquisition`, which returns `(nil, nil)`
  for a missing row so a caller's `err == nil` cannot read a DB failure as
  "not a duplicate".
- An `acquisitions` row stores the **track** artist, not the album artist,
  so release-group dedup keyed on the stored value never matches a
  multi-credit track against its own album (`Every Time I Die & Daryl
  Palumbo` vs `Every Time I Die`). Widen the lookup to accept either; don't
  change what is stored — that column is display/provenance.
- Artist/album casing is canonicalised by `canonical_identity.go` (case +
  whitespace folded), the single owner for both the dedup key and
  `GenerateLibraryPath`, so they cannot disagree. Resolution order: earliest
  `acquisitions` row wins, then an existing on-disk folder, then the tag
  verbatim — artist resolved *before* album so a new album lands in the
  artist's existing folder. Later-wins would drift as folders come and go.
- `detectAlbumFragments` groups by folded **album** name only, so
  `Band A/Greatest Hits` and `Band B/GREATEST HITS` land in one group; a
  bare case check accepts it and `--apply` then moves one band's track under
  the other's canonical artist. A case-only album match must also require
  artist agreement (`len(artists) == 1 || allCaseEqual(artists)`).
- Merging fragmented folders must carry **sidecar files** (`.lrc`, images)
  with the audio: moving only the `.mp3` leaves the source dir populated and
  never reclaimed (`dirs removed: 0`). A track's own file is excluded from
  its sidecar set by suffix match — `.mp3` shares the stem.
- Standing casing repro in the live deployment's library: `music/PUP/The Unraveling Of
  Puptheband` beside `music/PUP/The Unraveling of Puptheband` (`acquisitions`
  id 4 = lowercase `of`, id 9 = capital `Of`). Use it for identity/path work
  — don't rebuild a fixture.
- Reading live job state: `jobs` uses `job_type` (not `type`), items live in
  `jobitems` (`track_title`, not `title`), `monitored_artists` uses `name`
  (not `artist_name`). No `LOG_LEVEL` config and slog defaults to INFO, so
  `DEBUG` job logs never reach `docker logs` and cannot serve as evidence.

### Media tagging architecture

- M4A/OGG tag writes shell out to ffmpeg (`FFmpegTagger`), NOT a Go library:
  audiometa v1.3.1 panics on real-world MP4 `covr` atoms, and audiometa v3
  (or any dep needing go 1.26) cascades the toolchain. Reads use
  `dhowden/tag` (pure Go).
- ffmpeg recipes: tag writes = re-mux with `-c copy` (lossless); source tags
  propagate (no `-map_metadata -1`); M4A cover = image as 2nd input +
  `-disposition:v attached_pic`; OGG cover = base64
  `METADATA_BLOCK_PICTURE` Vorbis comment (ogg muxer cannot carry a picture
  stream; build the block with `flacpicture`, encode `block.Data` only, not
  the struct). All writes go through unique temp file + atomic rename with
  permissions preserved.
- The runtime Docker image ships ffmpeg (`apk add ffmpeg`) —
  TranscoderService assumed it before it existed; keep it there. It also
  installs `/usr/bin/ffprobe` (verified 6.1.2 in the image), which the
  acquisition download validator calls — no separate package needed, but
  dropping ffmpeg silently disables validation.

<!-- verbatim source lines 1508-1529 -->

## Product facts that cost time to rediscover

- **No webfont is loaded anywhere.** `styles.css` names `Inter` and
  `JetBrains Mono`; the README names `Orbitron`. There is no `@font-face` and
  no font link in the repo, so every one resolves to a system fallback. Any
  screenshot showing the "brand" typeface is showing a fallback. See
  `PRODUCT.md`.
- **Before extending a service, read what its decode already drops.**
  `SearchArtist` captured only id/name/sort-name/disambiguation, so MusicBrainz's
  `country` and `type` — the two fields that actually separate same-named artists
  — were discarded before any UI could show them. `90605e4` (#311) added them.
  "The service cannot return that" is a claim to check in the decode struct.
- **An ambiguous artist must be chosen, not resolved.** `artists.Add` took
  `results[0]` behind a comment claiming a confidence check. Typing "Death"
  monitored **Napalm Death**. The picker in #311 is the fix; the bare-name
  `POST /api/artists` path still auto-accepts a top result deliberately, so the
  documented 201 keeps working — an API affordance, not the UI path.
- **A failed search and an empty search must not share a status.** `artists.Add`
  answered 404 for both "MusicBrainz found nothing" and "MusicBrainz was
  unreachable". #311 splits them (502 vs 404). See the htmx 4xx pitfall above for
  why the shared status was invisible rather than merely wrong.

## Intended destination: docs/ops.md — ops/compose/runtime, SSRF/egress detail, secret management (Infisical)

<!-- verbatim source lines 1281-1480 -->

### Ops / compose & runtime environment

- Prod compose runs slskd as `user: "1000:1000"` with a one-shot
  `volume-init` chown bootstrap; slskd's entrypoint exits in non-root mode
  if `/app` is unwritable on fresh root-owned volumes. Don't remove
  volume-init. Leftover ad-hoc containers from live debugging (e.g.
  `netrunner-etid-worker2`) are harmless — not part of compose.
- `.env` only drives `${VAR}` substitution unless a service declares
  `env_file:`. Both app services now do (`- path: .env / required: false`)
  and `environment:` still wins, so compose-derived values stay
  authoritative. Symptom of a missing passthrough: `JWT_SECRET not set —
  generated random secret` and sessions dying every restart. Verify with
  `docker compose exec ops-web env`.
- Duplicate keys in an env template take the **last** occurrence silently:
  `.env.release.example` declared `NAVIDROME_ADMIN_PASSWORD` twice, so the
  placeholder below overrode the value a user set above it.
- Profile-gated services (Caddy behind `edge` in the base file, Navidrome
  behind `media-server` in the release overlay) disappear from
  `docker compose config` output entirely — correct, not a failed merge.
- `docker compose --env-file X` replaces `.env` for `${VAR}` *substitution*
  only; a service declaring `env_file: .env` still receives that file's
  values *inside the container*. `docker compose config` can print two
  different values for the same key and only one reaches the process —
  check which block a value came from before debugging.
- **Compose interpolation precedence is `shell env` > `--env-file` >
  `.env`**, and an exported variable silently wins over both. An agent shell
  that has sourced `.env` (or inherited those exports) therefore makes
  `docker compose --env-file ../.env.e2e ...` substitute `.env`'s values
  while every check still reads like the override worked. Measured on
  2026-10-08: `POSTGRES_PASSWORD`, `SLSKD_API_KEY`, `JWT_SECRET` and
  `SUBSONIC_PASSWORD` exported with `.env`'s values made the e2e stack ship
  `.env`'s password to both `postgres` and `ops-web` *against* a role
  initialised earlier from `.env.e2e`'s -- `FATAL: password authentication
  failed for user "musicops" (SQLSTATE 28P01)`, which I attributed to a
  password template defect for hours. `--env-file` is not broken: it loses.
  Before diagnosing compose, check whether those names are exported
  WITHOUT printing their values -- `env | cut -d= -f1 | grep -E
  '^(POSTGRES_PASSWORD|SLSKD_API_KEY|JWT_SECRET|SUBSONIC_)'`. A bare
  `env | grep` puts live secrets into terminal scrollback and into any
  captured agent log. To bring the e2e stack up from such a shell, either
  `unset` the nine keys `.env.e2e` defines in that shell, or prefix the
  compose invocation itself: `env -u POSTGRES_PASSWORD -u SLSKD_API_KEY
  -u SLSKD_USERNAME -u SLSKD_PASSWORD -u ENVIRONMENT -u CONFIG_ENV
  -u JWT_SECRET -u SUBSONIC_ENABLED -u SUBSONIC_PASSWORD docker compose ...`.
  A bare `env -u ...` typed at a prompt changes nothing -- with no command it
  prints a modified environment and leaves the parent shell exported, so
  compose still reads the overrides and the stack stays misconfigured, which
  reads as "the fix did nothing". Aligning `.env.e2e` to `.env`'s values also
  works, but arms the trap for the next person. A `psql -h 127.0.0.1` password probe
  is worthless here: `pg_hba.conf` carries `trust` for loopback, so *any*
  password "succeeds" -- probe over the container's compose-network IP.
- One secret, one source: `docker-compose.e2e.yml` once hardcoded
  `musicops:testpass` in `DATABASE_URL` while the postgres role took its
  password from `POSTGRES_PASSWORD` — any `.env.e2e` with a different
  password produced a healthy-looking stack that failed auth. Interpolate
  `${POSTGRES_PASSWORD}` instead.
- `POSTGRES_PASSWORD` applies only on **first** volume init: changing it
  without `docker compose down -v` leaves the role password unchanged —
  teardown must include `-v`.
- The e2e overlay pins `ENVIRONMENT: development` because the base compose's
  `env_file: .env` would otherwise let a developer's local `.env` put the
  throwaway stack in production mode, where a missing `JWT_SECRET` refuses
  to boot; CI has no `.env`, so local and CI would diverge.
- Subsonic auth contract: `u` is the account **email**; `p=` compares the
  bcrypt account password, `t=`/`s=` use the shared `SUBSONIC_PASSWORD`
  (`t=md5(md5(SUBSONIC_PASSWORD)+salt)`). Production refuses to boot with
  Subsonic enabled and no password; token auth is refused when unset —
  otherwise the expected token degenerates to `md5(""+salt)` and anything
  can forge it. A `+` in the email must be sent as `%2B` (a literal `+`
  decodes to a space and the ping fails exactly like a wrong password).
- `ENVIRONMENT=production` hard-fails on missing `JWT_SECRET` (or Subsonic
  enabled without a password); development warns only. Integration/e2e
  stacks run development, so they're unaffected.
- The base `docker-compose.yml` is the **dev** path and publishes the app on
  `${APP_BIND_ADDR:-127.0.0.1}:${APP_HTTP_PORT:-8080}:8080`;
  `docker-compose.release.yml` adds production semantics to the same stack.
  Host-side work (`scripts/smoke.sh`, curl `:8080`) needs one of them up, so
  only one stack can run at a time.
- **Version stamping has one rule — `scripts/version.sh`** (called by
  `deploy.sh` and the published-image workflow): `APP_VERSION` env override
  -> the exact git tag on HEAD -> the `dev` sentinel. Images tag as
  `djinn-netrunner-ops-{web,worker}:${APP_VERSION}`, and `deploy.sh` writes
  the resolved value back to `.env` so `smoke.sh` checks the version the
  image carries. A git tag with `/` or `+` is rejected (invalid Docker tag);
  override with `APP_VERSION`. `docker.yml` publishes to `ghcr.io` on `v*`
  tags under the same rule — a released image's footer shows its real
  version, any other build reports `NetRunner vdev` (deliberate sentinel,
  not a defect).
- **The beta path is retired (#288)** — dev and release are the only paths;
  rename map: CHANGELOG `[Unreleased]`; doc policy: `docs/MANIFEST.md`;
  `docs/BETA_ACCEPTANCE.md`/`docs/plans/*` are history, never instructions.
- The live deployment runs from a *separate clone*, not the working repo — sync
  changed files there and rebuild `ops-worker` before live verification, or you
  test the previous binary and report it as evidence.
- The runtime image ships only `netrunner-server`/`netrunner-worker` — **no
  `netrunner-cli` inside it**, so documented
  `docker compose exec ops-web netrunner-cli ...` repair steps cannot work.
  Build the CLI for Linux, `docker cp` it in, `chmod +x` as root (the app
  user can't), then run it as the app user.
- Keep fetch clients separated by trust boundary. `ALLOW_PRIVATE_TARGETS` is
  only for explicitly trusted operator-configured service-mesh clients; never
  pass that client to user-controlled feed URLs. RSS/Bandcamp feeds use the
  strict direct-fetch client, ignore `ALLOW_PRIVATE_TARGETS` and `PROXY_URL`,
  and recheck every redirect. Direct egress is intentional. Keep the
  yt-dlp/egress-proxy path separate and test its boundary independently. The
  proxy-drop bug in the old `safe_http.go` branch was fixed by #395; do not
  describe it as current behavior.
- For user-controlled URLs, trace the production path through DNS, the actual
  dial or proxy, every redirect, and response handling. Enforce policy where
  the destination is actually resolved and reached; a local DNS preflight is
  not enough when a proxy resolves the target. Security-sensitive client
  construction must remain strict for nil/zero-value dependencies. Regression
  tests should prove denied source and redirect targets never reach the proxy,
  response limits apply after decompression, cancellation/deadlines stop DNS
  and body work, and policy refusals remain distinct from network failures and
  timeouts.
- The egress-proxy sidecar logs to `/var/log/squid/` — **never `stdio:/dev/stdout`**:
  squid drops privileges to `proxy` before opening its logs, and root owns
  stdout, which FATALs. Likewise never point `cache_log` at `/dev/null` — it
  blinds squid's own FATAL diagnostics when debugging. Read refusals via
  `docker exec <proxy> tail /var/log/squid/access.log` (`TCP_DENIED/403 CONNECT …`).
- After editing `ops/squid/allowed-domains.txt`, `restart egress-proxy` — a
  plain `up -d` leaves the running squid on its old in-memory allowlist.
- The `ubuntu/squid` image has no `squidclient`; its `/bin/sh` is dash (no
  `/dev/tcp`), but `bash` is present — healthchecks must invoke bash
  explicitly.
- slskd needs its *own* copy of `SLSKD_API_KEY` (the env var only feeds the
  *app* — every search 401s until the slskd service carries it too). Use
  slskd's **primary** key (`SLSKD_API_KEY` / `-k` / `--api-key`,
  documented and stable); it's the `web.authentication.api_keys` *map* whose
  env-var nesting is fragile.
- A primary key shorter than 16 chars makes slskd exit with `API key must be
  between 16 and 255 characters` and **exit code 0** — looks like a clean
  stop, not a crash.
- slskd defaults `directories.downloads` to `~/downloads`, which resolves to
  its *own* `/app/downloads` (slskd data volume), not the volume the worker
  imports from. Without `SLSKD_DOWNLOADS_DIR=/downloads`, transfers report
  `Completed, Succeeded` while the shared volume stays empty and every
  import fails with `Downloaded file not found`.
- Never prefix a whole script invocation with `MSYS_NO_PATHCONV=1`: it also
  disables conversion of the script's own Windows paths, so compose resolved
  `../.env.e2e` to a phantom `C:\c\Users\...` and `e2e.sh down` failed. Scope
  it to the container-side command only.

### Secret management (Infisical)

- **The repo `.env` reaches containers only** — via compose's `env_file:`. A
  host-run `go run ./cmd/server` never reads it: `config.Load()` loads
  `../../.env`, which from the repo root resolves to
  `C:\Users\idols\DevWorks\.env`, and godotenv's "not found" is discarded.
  So a host run needs `DATABASE_URL` from the ambient environment.
- `.env` carries 36 keys and **no `DATABASE_URL`** at all (compose sets that).
  Infisical `dev` supplies the host-run value, and since 2026-10-09 that value is
  **PostgreSQL**, not the `netrunner.db` SQLite file: `docker compose up -d postgres`
  (project `djinn-netrunner`, container `netrunner-postgres`) publishes
  `127.0.0.1:${PG_HOST_PORT:-5432}` — see **ADR 0004 / DJI-649**. Two traps: use
  the loopback **literal**, because `localhost` resolves to `::1` first here
  while the publish is IPv4-only; and the e2e overlay's `e2e-postgres` publishes
  **no** host port, so a host run needs the dev stack's own service.
  `DATABASE_URL=netrunner.db` (the value `.env.example` documents) is now the
  reduced-capability **NetrunnerLite** path, not the development default.
- Infisical `dev` mirrors `.env` plus `LINEAR_API_KEY` and `DATABASE_URL` (38
  names); `prod` holds the 24 non-empty ones minus `LINEAR_API_KEY`, with
  `DATABASE_URL`/`APP_VERSION` overridden. `infisical run --project-config-dir .
  --env dev -- <cmd>` injects them, authenticated by `INFISICAL_TOKEN` (service
  token) or `INFISICAL_UNIVERSAL_AUTH_CLIENT_ID`/`_SECRET`; the CLI (0.43.140)
  also honours `INFISICAL_PROJECT_ID`, `INFISICAL_ENVIRONMENT`,
  `INFISICAL_DOMAIN`. An interactive login session needs no token at all. Note
  `.env` — hence `dev` — carries `ENVIRONMENT=production`/`CONFIG_ENV=production`
  (a release-run leftover), so a host-run "dev" process loads
  `config.production.yaml` and enforces production requirements.
- **`infisical secrets set --file .env` writes NOTHING when any key is empty**:
  it aborts on the first one (`Secret key 'SMTP_USER' has an empty value`) after
  writing the keys before it. `.env` has 13 empty values, so filter first. Both
  halves of that round-trip have a trap: `infisical export` renders an empty
  value as `KEY=""`, which a bare `'=$'` filter does not catch, and the default
  `--expand` treats a `$` inside a value as a shell expansion, corrupting it.
  Export with `--expand=false`, strip
  `^[A-Za-z_][A-Za-z0-9_]*=(""|[[:space:]])*$`, then `set --file`. Keep the seed
  outside the checkout: **`.art/` is NOT git-ignored** (a status entry there is
  real untracked content, not scratch).
- **A host-run server binary must start from the repo root.** Templates load
  from the relative `ops/web/templates` (`MustNewLocalFileSystemLoader`
  *panics* on a missing dir) and `configFileCandidates` looks at
  `wd/config.<env>.yaml` then `wd/../../config.<env>.yaml` — so a cwd of
  `backend/` finds neither config overlay, and an isolated temp cwd is only good
  for proving env-secret resolution, not for a full boot.
- `infisical service-token create` defaults to **`--expiry-seconds 86400` (one
  day)** and grants nothing without `--scope dev:/` — pass `--expiry-seconds 0`
  for a headless target. There is no `identities` verb (machine identities are
  dashboard-only) and no `service-token` read-back, so an absent expiry cannot
  be verified from the CLI.
- Git Bash rewrites a bare `--path /` to `C:/Program Files/Git/`, and Infisical
  answers `Invalid secret path. Only alphanumeric characters, dashes, and
  underscores are allowed.` Omit `--path`; it already defaults to `/`.
- `infisical run -- <binary>` needs a Windows `.exe` suffix on the target
  binary, or the child dies as `executable file not found in %PATH%`.
- `docs/SECRETS_MANIFEST.md` is the destination manifest for every credential
  this repo needs: secret → form → exact file (and key) it belongs in.

## Intended destination: docs/skills.md — skills & dependency sources

<!-- verbatim source lines 1481-1507 -->

## Skills & dependency sources

- `.agents/skills/`: `release-readiness-review` (two-phase audit+closure) and
  `testing-watchlist-ui` (UI testing notes incl. resolved CSP/route issues).
  Repo-root `skills/` holds the task guides (`add-feature`, `fix-bug`,
  `run-tests`, `deploy`, `api-usage`, `data-model`, ...). The 2026-09-18
  `e2e-test-spec-generator`/`auto-linear-update` skills no longer exist.
- Read-only dependency clones (materialised on demand, not in a fresh clone)
  live under `.slim/clonedeps/repos/` for inspection (do not edit): `gofiber__fiber` v2.52.13 (middleware chain,
  context, routing), `go-gorm__gorm` v1.31.1 (query building, preloading,
  transactions, migrations), `mark3labs__mcp-go` v0.45.0 (MCP SDK, tool
  definitions, transports). `.gitignore` covers only `.slim/clonedeps/`, so the
  generated index files beside it — `.slim/codemap.json`,
  `.slim/cartography.json`, `.slim/clonedeps.json` — are **tracked** and
  rewritten in place.
- **`.slim/clonedeps.json` pins `github.com/gofiber/fiber/v2` v2.52.13 while
  `backend/go.mod` is `fiber/v3` v3.5.0** (measured 2026-10-14): the clone is
  the wrong major for the framework the app actually runs, so read v3
  behaviour from the module cache or the version's own docs, not this copy.
- **A nested `.gitignore` can hide a whole tree from `git status`, so
  *not listed* is not *not present*.** `.pytest_cache/.gitignore` and
  `.ruff_cache/.gitignore` each contain a bare `*`, and `.codegraph/`'s
  ignores everything but itself — which is how 166 untracked files read as
  43 porcelain entries in the 2026-10-14 clean. Run
  `find . -name .gitignore` before concluding a directory is clean or
  absent.

