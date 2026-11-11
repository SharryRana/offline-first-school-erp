# Implementation Roadmap

## Phase 0 - Project Foundation
Status: In Progress

Deliverables:
- Monorepo and folder conventions
- API bootstrap and health endpoint
- Local infra with Docker Compose
- Migration + seed commands
- Baseline tests, linting, and CI

## Phase 1 - Tenancy, Auth, Users, RBAC
Deliverables:
- Tenant/campus/user/role/permission/session/device models
- Auth flows and permission matrix
- Tenant isolation and authorization tests

## Phase 2 - Desktop Offline Foundation
Deliverables:
- SQLite schema/migrations
- Outbox/inbox/checkpoints/sync service
- Connection modes and sync diagnostics UI

## Phase 3+ Domain Rollout
Follow master sequence with strict phase gates:
- Academics
- Admissions
- Students
- Attendance
- Exams/Results
- Fees/Accounting
- HR/Payroll
- Operational modules
- Platform admin and licensing

## MVP Exit Milestones
The roadmap remains anchored to the 25 MVP criteria in the master specification and will not advance phase gates without testable completion criteria.
