# Phase 0 - Project Foundation

## Goal
Establish a production-grade foundation for an offline-first, multi-tenant School ERP that can run in standalone, cloud, on-premise, and hybrid modes.

## Business Requirements
- Offline-first architecture starts at foundation level.
- Multi-tenant and campus-aware backend boundaries are non-negotiable.
- API and desktop app foundations must be operational before business modules.
- Infrastructure must support cloud and customer-managed deployments.
- Phase 0 must produce a repeatable, testable engineering baseline.

## Repository Structure
- `apps/desktop`: Desktop shell foundation (Vue + TypeScript + Vite; Tauri-ready).
- `apps/admin-web`: School admin web scaffold.
- `apps/platform-admin`: Platform super admin scaffold.
- `services/api`: Modular monolith backend foundation in Go.
- `services/worker`: Background worker placeholder.
- `packages/*`: Shared UI/types/validation/config placeholders.
- `deploy/docker`: Local development stack.
- `docs/*`: Architecture, deployment, security, sync, testing documentation.

## Architecture Decisions
- Modular monolith for backend to optimize delivery speed and correctness.
- UUID-first identity strategy for distributed sync safety.
- Write-local-then-sync strategy for desktop in future phases.
- Abstract storage provider interface from day one.
- Correlation IDs and structured logs as mandatory cross-cutting concerns.

## Backend Foundation (Phase 0)
### Core Runtime
- HTTP API server with middleware chain:
  - Request ID / correlation ID
  - Logging
  - Recovery
  - CORS
  - Authentication context skeleton
- Standard JSON response envelope and error format.
- Health endpoint with dependency checks:
  - API process
  - PostgreSQL
  - Valkey

### Module Boundaries
Phase 0 creates a modular skeleton under `services/api/internal`:
- `app`: App bootstrap and dependency assembly.
- `config`: Environment-driven configuration.
- `httpserver`: Router and middleware.
- `observability`: Logging model.
- `platform/auth`: Authentication primitives and context wiring.
- `platform/response`: Response conventions.
- `platform/requestctx`: Correlation/request context.
- `storage/postgres`: DB connection.
- `storage/valkey`: Cache connection.
- `migration`: SQL migration runner.

## Desktop Foundation (Phase 0)
- Vue 3 + TypeScript + Pinia + Vue Router + Tailwind-ready scaffold.
- Operational desktop shell starter view.
- Environment strategy for API host and deployment mode.
- Test setup using Vitest.

## Environment Strategy
- Single root `.env.example` for local defaults.
- API reads environment using strongly typed config loader.
- Docker Compose provides infra-level env values for local stack.

## API Contract Baseline
- Versioning baseline: `/api/v1/*`.
- Initial endpoints:
  - `GET /health`
  - `GET /api/v1/health`
- Standard error envelope includes code, message, and correlation ID.

## Permissions and Auth Baseline
- Phase 0 includes auth skeleton only.
- Protected route middleware is wired but business permissions begin in Phase 1.
- Tenant resolution from auth context is reserved for Phase 1.

## Offline Behavior (Phase 0)
- Desktop currently prepared for mode-aware behavior via config.
- Full SQLite outbox/inbox and sync state begin in Phase 2.

## Sync Behavior (Phase 0)
- Server-side sync framework boundaries and docs are established.
- Full event push/pull, checkpoints, conflict handling begin in Phase 2.

## Validation Rules
- Config validation at startup (required envs and defaults).
- API input validation baseline reserved for first business endpoints.

## Audit Requirements
- Correlation IDs and structured logs implemented now.
- Immutable business audit logs start with Phase 1 financial/user actions.

## Edge Cases Considered
- API boot without DB/cache availability should fail fast in startup checks where required.
- Health endpoint reports degraded dependency states.
- Local stack reproducibility for onboarding and CI parity.

## Testing Plan
- Go:
  - Unit tests for health/service behavior.
  - Build validation across all packages.
- Frontend:
  - Unit test baseline in all app scaffolds.
  - Typecheck and build checks.
- Infra:
  - Docker Compose boot and service health validation.
