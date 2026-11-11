# Deployment Architecture (Phase 0)

## Local Development Stack
- Docker Compose orchestrates:
  - PostgreSQL
  - Valkey
  - MinIO

## Service Ports (Defaults)
- API: 8080
- PostgreSQL: 5432
- Valkey: 6379
- MinIO API: 9000
- MinIO Console: 9001

## Deployment Modes
- Cloud: managed API + worker + managed PostgreSQL/Valkey/object storage.
- On-Prem: customer-hosted API + worker + PostgreSQL/Valkey/MinIO.
- Hybrid: on-prem plus secure cloud replication and backup channels.
- Standalone: desktop-only (server optional for backups/sync).

## Configuration Model
- Environment-variable driven configuration.
- Environment profiles mapped via deployment manifests.

## Observability Hooks
- Structured logs in all services.
- Future metrics endpoint and scraping path reserved.

## Upgrade Safety (Forward Plan)
- Mandatory database backup before schema upgrades in on-prem/hybrid.
- Migration validation and rollback plans per release channel.
