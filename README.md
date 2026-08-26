# RailInspect Dynamic Inspection Control

RailInspect coordinates railway dynamic inspection from possession planning through measurement, exceedance review, rectification, and engineering release. Inspection planners register a mission for a bounded line section, track controllers allocate a time-limited possession window, and quality engineers review measurement evidence before a rectified section can be released.

This is an operational control service, not a generic transport platform or a dashboard. A mission cannot consume a track window outside its line markers, cannot overrun the window's available inspection minutes, and cannot reach release while defect evidence or rectification clearance remains unresolved. Tenant isolation, optimistic versions, idempotency keys, database constraints, and state guards enforce those rules.

## Runtime

The service uses Go 1.22, PostgreSQL 16, `pgx/v5`, Chi, and bcrypt. It provides expiring revocable sessions, role authorization, request IDs, structured logs, panic recovery, liveness/readiness endpoints, graceful shutdown, and an outbox worker with retry and stale-claim recovery.

Start PostgreSQL and the service locally:

```bash
docker compose up -d postgres
set -a; source .env.example; set +a
GOTOOLCHAIN=local go run ./cmd/server
```

The HTTP service listens on `127.0.0.1:8080` by default. PostgreSQL is exposed on `127.0.0.1:55434` for local integration tests.

## Business Workflow

The mission lifecycle is:

```text
planned -> window_assigned -> collecting -> analyzed -> defects_reviewed -> released
```

Cancellation is allowed before release. Moving from `analyzed` to `defects_reviewed` requires accepted defect evidence. Final release also requires an approved rectification clearance. A mission and its track window must cover the same line markers, and assignment reserves the required inspection minutes in one database transaction under row locks and version checks.

Roles have distinct operational authority:

- `inspection_planner` registers and lists inspection missions.
- `track_controller` creates and opens possession windows, assigns missions, and controls mission transitions.
- `quality_engineer` reviews exceedance evidence and records engineering clearance.

## HTTP API

- `POST /v1/auth/login` and `POST /v1/auth/logout` manage revocable sessions.
- `POST /v1/inspection-missions` registers an idempotent inspection mission.
- `GET /v1/inspection-missions` lists tenant-scoped missions with bounded pagination.
- `POST /v1/track-windows` and `POST /v1/track-windows/{id}/open` manage possession windows.
- `POST /v1/inspection-missions/{id}/assign` atomically reserves window minutes.
- `POST /v1/inspection-missions/{id}/transition` performs guarded lifecycle transitions.
- `PUT /v1/inspection-missions/{id}/defect-review` records measurement evidence disposition.
- `PUT /v1/inspection-missions/{id}/clearance` records rectification release evidence.
- `GET /v1/operations/summary` exposes a role-protected operational snapshot.

All errors use stable codes and preserve the request correlation context written by middleware.

## Persistence And Recovery

Migrations in `migrations/*.sql` are applied transactionally and tracked in `schema_migrations`. The schema contains tenants, users, sessions, track windows, inspection missions, defect reviews, rectification clearances, measurement events, audit events, idempotency state, and outbox events. Foreign keys, status checks, line markers, unique mission references, time bounds, and capacity constraints protect persisted state.

The assignment transaction locks both mission and window, validates tenant, state, version, line section, and remaining minutes, then advances both records together. Exact idempotent creates return the persisted mission while conflicting replays are rejected. The outbox worker leases events, applies bounded retry backoff, records permanent failures, observes context cancellation, and recovers expired claims after restart.

## Verification

With PostgreSQL available:

```bash
GOTOOLCHAIN=local go test ./... -count=1
GOTOOLCHAIN=local go test -race ./... -count=1
GOTOOLCHAIN=local go vet ./...
GOTOOLCHAIN=local go build ./...
```

Tests cover state transitions, role authorization, session revocation and expiry, migrations, reopen recovery, transaction rollback, capacity and version conflicts, idempotency, pagination, HTTP error mapping, tenant isolation, worker retry/cancellation, and the mission-to-release lifecycle.

## Container

Build with `docker build -t railinspect:local .`. Supply `DATABASE_URL` when starting the image. The default entrypoint runs `./cmd/server`; no development password or token is embedded in the image.
