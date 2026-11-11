# PHASE NAME
Phase 1 - Tenancy, Auth, Users, RBAC

## Goal
Implement secure multi-tenant identity, authentication, session/device management, and role/permission authorization boundaries for all subsequent modules.

## Business Requirements
- Support tenant and campus hierarchy.
- Authenticate users securely with hashed passwords.
- Provide session lifecycle controls (login, logout, logout-all, revocation groundwork).
- Implement role-based access control with permission granularity.
- Enforce backend authorization and tenant isolation at service/repository level.
- Support custom roles and permission assignments.

## Entities
- tenants
- campuses
- academic_years
- users
- roles
- permissions
- role_permissions
- user_roles
- user_campus_scopes
- user_sessions

## Database Schema
Key columns for initial implementation:
- tenants: id, name, code, status, created_at, updated_at
- campuses: id, tenant_id, name, code, city, status, created_at, updated_at
- academic_years: id, tenant_id, campus_id, name, starts_on, ends_on, is_current, status, created_at, updated_at
- users: id, tenant_id, username, email, password_hash, full_name, status, failed_attempts, locked_until, created_at, updated_at
- roles: id, tenant_id, name, code, is_system, created_at, updated_at
- permissions: id, code, module, description, created_at
- role_permissions: role_id, permission_id
- user_roles: user_id, role_id
- user_campus_scopes: user_id, campus_id
- user_sessions: id, tenant_id, user_id, device_id, token_hash, expires_at, revoked_at, created_at

## Relationships
- campuses.tenant_id -> tenants.id
- academic_years.tenant_id -> tenants.id
- academic_years.campus_id -> campuses.id
- users.tenant_id -> tenants.id
- roles.tenant_id -> tenants.id
- role_permissions.role_id -> roles.id
- role_permissions.permission_id -> permissions.id
- user_roles.user_id -> users.id
- user_roles.role_id -> roles.id
- user_campus_scopes.user_id -> users.id
- user_campus_scopes.campus_id -> campuses.id
- user_sessions.tenant_id -> tenants.id
- user_sessions.user_id -> users.id

## Permissions
Initial permission set:
- users.view
- users.create
- users.update
- users.archive
- roles.view
- roles.manage
- permissions.view
- campuses.view
- campuses.manage
- sessions.view
- sessions.revoke

System role seed:
- School Owner (all Phase 1 permissions)

## API Endpoints
- POST /api/v1/setup/first-admin
- POST /api/v1/auth/login
- POST /api/v1/auth/logout
- POST /api/v1/auth/logout-all
- GET /api/v1/auth/me
- GET /api/v1/users
- GET /api/v1/users/{user_id}/roles
- POST /api/v1/users/{user_id}/roles
- GET /api/v1/permissions
- GET /api/v1/roles
- POST /api/v1/roles
- GET /api/v1/roles/{role_id}/permissions
- POST /api/v1/roles/{role_id}/permissions
- GET /api/v1/campuses
- GET /api/v1/campuses/{campus_id}
- POST /api/v1/campuses
- PATCH /api/v1/campuses/{campus_id}
- GET /api/v1/sessions
- POST /api/v1/sessions/{session_id}/revoke
- GET /api/v1/academic-years
- POST /api/v1/academic-years

## Desktop Screens
- Login (foundation integration)
- First Admin Setup (foundation integration)
- Users list
- Roles management
- Permission matrix
- Sessions management
- Devices/security session controls

## Offline Behavior
- Authentication caches only safe derived data in future desktop local layer.
- Phase 1 server side defines identity contracts consumed by desktop and web clients.

## Sync Behavior
- Identity and access entities included in sync contract planning.
- Mutation idempotency for auth/session APIs is not required in first increment; phase-level hardening follows.

## Validation Rules
- username unique per tenant
- email unique per tenant when provided
- role code unique per tenant
- campus code unique per tenant
- lock account after repeated failed attempts
- reject inactive/locked users at login

## Audit Requirements
- Login success/failure logs.
- Session revoke/logout logs.
- Role/permission assignment change audit hooks prepared.

## Edge Cases
- First-admin endpoint must only run once globally in this bootstrap version.
- Prevent cross-tenant data leakage in list/read operations.
- Handle expired/revoked session tokens safely.

## Testing Plan
- unauthorized access to protected endpoints
- tenant isolation for user listing
- successful login and me endpoint
- logout and token invalidation
- first-admin bootstrap idempotency
