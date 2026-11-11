# Database Foundation Strategy (Phase 0)

## Primary Datastores
- PostgreSQL: authoritative server-side transactional store.
- SQLite: desktop-local store (implemented in Phase 2).

## Identifier Strategy
- Use UUID for all major entities and distributed events.
- Avoid integer identity coupling for sync-sensitive entities.

## Baseline Server Schemas (Phase 0)
- `schema_migrations`: tracks SQL migration versions.
- `seed_history`: records idempotent seed application runs.

## Cross-Cutting Column Conventions
For major tables in subsequent phases:
- `id UUID PRIMARY KEY`
- `tenant_id UUID NOT NULL` where multi-tenant scoped
- `campus_id UUID NULL/NOT NULL` depending on scope
- `created_at TIMESTAMPTZ NOT NULL`
- `updated_at TIMESTAMPTZ NOT NULL`
- `created_by UUID NULL`
- `updated_by UUID NULL`
- `version BIGINT NOT NULL DEFAULT 1`
- `deleted_at TIMESTAMPTZ NULL` (except immutable financial records)

## Transaction Rules
- Multi-row state changes will be wrapped in explicit transactions.
- Financial entities are immutable-history oriented.

## Migration Strategy
- SQL-first versioned migrations under `services/api/migrations`.
- Migration runner ensures ordered, idempotent application.
- Rollback support is prepared through paired up/down scripts.

## Seed Strategy
- Idempotent seed command with explicit marker writes to `seed_history`.
- Demo data is stage-gated; only minimal foundation seed in Phase 0.
