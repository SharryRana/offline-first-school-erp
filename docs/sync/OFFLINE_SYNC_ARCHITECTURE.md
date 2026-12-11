# Offline and Sync Architecture (Phase 0 Blueprint)

## Operational Modes
- Standalone: desktop + local SQLite only.
- Cloud: desktop cache + cloud API.
- On-Prem: desktop clients + local school server.
- Hybrid: on-prem primary with encrypted cloud synchronization.

## Core Principles
- Write locally first on desktop.
- Sync as event streams with idempotency keys.
- Pull incremental changes via checkpoints.
- Never block core operations due to internet failure.

## Phase 0 Deliverables
- Architecture boundaries and protocols defined.
- API versioning and request metadata conventions established.
- Correlation IDs in place for sync diagnostics traceability.

## Phase 2 Implementation Plan Preview
- SQLite local schema + outbox table.
- Device registration and sync checkpoints.
- Push (outbox events) + Pull (change feed).
- Conflict recording and retry queues.
- Manual retry and conflict center UI.

## Event Model (Target)
- `event_id` (UUID)
- `entity_type`
- `entity_id`
- `operation`
- `base_version`
- `new_version`
- `payload`
- `created_at`
- `attempts`
- `status`
- `last_error`
- `synced_at`

## Conflict Model (Target)
- Conflict table stores local version, server version, field diffs, and resolver metadata.
- High-risk modules (fees, payroll, accounting, results publish) require explicit/manual resolution.

## Desktop pull inbox
- The desktop saves pulled events in a local SQLite inbox before persisting the stream checkpoint.
- Saving a batch is idempotent by stream and event ID. A failed save keeps the previous checkpoint so the batch can be retried.
- Inbox entries are not yet applied to local student or other entity tables. Conflict and application rules are future work.
- Earlier checkpoints may already have skipped events; this change cannot recover those automatically.
- The server's timestamp-based cursor can repeat or stall when many feed events share a second; it is not yet a production-safe pagination cursor.
