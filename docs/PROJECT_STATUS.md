# PROJECT STATUS

## Completed Phases
- Phase 0 - Project Foundation
- Phase 1 - Tenancy, Auth, Users, RBAC
- Phase 2 - Desktop Offline Foundation
- Phase 3 - Academic Foundation

## Current Phase
- Phase 4 - Admissions CRM (Ready to Start)

## Pending Phases
- Phase 4 through Phase 62 as defined in master specification.

## Architecture Decisions
- Modular monolith backend in Go.
- Offline-first desktop strategy with SQLite local-first writes.
- PostgreSQL as authoritative server database.
- Docker Compose for local infra parity.
- UUID-based identities across core entities.

## Known Issues
- Correlation ID logging currently records empty value in request log middleware final log lines; context propagation for final logger entry needs a small fix in next increment.

## Technical Debt
- Lint workflow currently uses strict typecheck (`vue-tsc`) as baseline; rule-rich ESLint flat-config policy can be introduced in a dedicated lint hardening task.
- Admin-web Phase 1 screens are functional baseline implementations and will need visual/system design integration in upcoming UI refinement phase.
- Phase 2 currently ships sql.js SQLite runtime persistence in browser context; native desktop SQLite and filesystem-backed DB persistence should be switched in Tauri integration hardening.

## Blocked Items
- None currently blocked.

## Tests Status
- Frontend: lint, unit tests, typecheck and production builds passing.
- Backend: unit tests and `go build` passing.
- Runtime checks: Docker stack up, migrations up, seed applied, API health endpoints validated.
- Phase 1 backend smoke checks passed: first-admin bootstrap, login, me, users, logout.
- Phase 1 backend test suite item 1 completed: tenant isolation, unauthorized access, and session revocation tests.
- Phase 1 endpoint suite completed: permissions, roles, role-permissions, campuses, sessions, user-role assignment, academic years.
- Phase 2 completed: desktop SQLite-backed local store, sync push/pull/conflict APIs, conflict center actions, and offline->online sync integration tests.
- Phase 3 completed: academics schema/migrations, classes/sections/subjects/terms/teacher-assignments/rooms/periods/calendar APIs, and admin-web academic pages.

## Deployment Status
- Local development deployment scaffolding completed for Phase 0 (PostgreSQL, Valkey, MinIO via Docker Compose).
