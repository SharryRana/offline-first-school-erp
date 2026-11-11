package httpserver

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"school-erp/services/api/internal/iam"
	"school-erp/services/api/internal/platform/auth"
	"school-erp/services/api/internal/syncsvc"
)

type fakeIAM struct {
	tokens              map[string]auth.Principal
	revokedSessions     map[string]struct{}
	usersByTenant       map[string][]iam.UserItem
	permissions         []iam.PermissionItem
	rolesByTenant       map[string][]iam.RoleItem
	rolePermissions     map[string][]iam.PermissionItem
	campusesByTenant    map[string][]iam.CampusItem
	sessionsByTenant    map[string][]iam.SessionItem
	userRolesByUserID   map[string][]iam.RoleItem
	lastListUsersTenant string
	lastListRolesTenant string
}

type fakeSync struct {
	pushResult      syncsvc.PushOutboxResult
	pullResult      syncsvc.PullChangeResult
	conflicts       []syncsvc.ConflictItem
	resolveNotFound bool
}

func newFakeIAM() *fakeIAM {
	return &fakeIAM{
		tokens:            map[string]auth.Principal{},
		revokedSessions:   map[string]struct{}{},
		usersByTenant:     map[string][]iam.UserItem{},
		permissions:       []iam.PermissionItem{},
		rolesByTenant:     map[string][]iam.RoleItem{},
		rolePermissions:   map[string][]iam.PermissionItem{},
		campusesByTenant:  map[string][]iam.CampusItem{},
		sessionsByTenant:  map[string][]iam.SessionItem{},
		userRolesByUserID: map[string][]iam.RoleItem{},
	}
}

func (f *fakeIAM) BootstrapFirstAdmin(context.Context, iam.BootstrapInput) error { return nil }

func (f *fakeIAM) Login(context.Context, iam.LoginInput, string, string) (iam.AuthResult, error) {
	return iam.AuthResult{}, nil
}

func (f *fakeIAM) ValidateSession(_ context.Context, rawToken string) (auth.Principal, error) {
	principal, ok := f.tokens[rawToken]
	if !ok {
		return auth.Principal{}, iam.ErrUnauthorized
	}
	if _, revoked := f.revokedSessions[principal.SessionID]; revoked {
		return auth.Principal{}, iam.ErrUnauthorized
	}
	return principal, nil
}

func (f *fakeIAM) Me(_ context.Context, principal auth.Principal) (iam.MeResult, error) {
	return iam.MeResult{
		UserID:      principal.UserID,
		TenantID:    principal.TenantID,
		Username:    "test-user",
		FullName:    "Test User",
		Roles:       []string{"School Owner"},
		Permissions: []string{"users.view"},
	}, nil
}

func (f *fakeIAM) Logout(_ context.Context, sessionID string) error {
	if sessionID == "" {
		return errors.New("missing session")
	}
	f.revokedSessions[sessionID] = struct{}{}
	return nil
}

func (f *fakeIAM) LogoutAll(_ context.Context, tenantID string, userID string) error {
	for _, principal := range f.tokens {
		if principal.TenantID == tenantID && principal.UserID == userID {
			f.revokedSessions[principal.SessionID] = struct{}{}
		}
	}
	return nil
}

func (f *fakeIAM) ListUsers(_ context.Context, tenantID string) ([]iam.UserItem, error) {
	f.lastListUsersTenant = tenantID
	return f.usersByTenant[tenantID], nil
}

func (f *fakeIAM) ListPermissions(context.Context) ([]iam.PermissionItem, error) {
	return f.permissions, nil
}

func (f *fakeIAM) ListRoles(_ context.Context, tenantID string) ([]iam.RoleItem, error) {
	f.lastListRolesTenant = tenantID
	return f.rolesByTenant[tenantID], nil
}

func (f *fakeIAM) CreateRole(_ context.Context, tenantID string, input iam.CreateRoleInput) (iam.RoleItem, error) {
	if strings.TrimSpace(input.Name) == "" {
		return iam.RoleItem{}, errors.New("role name is required")
	}
	code := strings.TrimSpace(input.Code)
	if code == "" {
		code = strings.ToLower(strings.ReplaceAll(input.Name, " ", "_"))
	}
	item := iam.RoleItem{
		ID:       "role-" + code,
		TenantID: tenantID,
		Name:     input.Name,
		Code:     code,
		IsSystem: false,
	}
	f.rolesByTenant[tenantID] = append(f.rolesByTenant[tenantID], item)
	return item, nil
}

func (f *fakeIAM) ListRolePermissions(_ context.Context, tenantID string, roleID string) ([]iam.PermissionItem, error) {
	if !f.roleBelongsToTenant(tenantID, roleID) {
		return nil, iam.ErrNotFound
	}
	return f.rolePermissions[roleID], nil
}

func (f *fakeIAM) SetRolePermissions(_ context.Context, tenantID string, roleID string, input iam.SetRolePermissionsInput) error {
	if !f.roleBelongsToTenant(tenantID, roleID) {
		return iam.ErrNotFound
	}

	assigned := make([]iam.PermissionItem, 0, len(input.PermissionCodes))
	for _, code := range input.PermissionCodes {
		for _, p := range f.permissions {
			if p.Code == code {
				assigned = append(assigned, p)
			}
		}
	}
	f.rolePermissions[roleID] = assigned
	return nil
}

func (f *fakeIAM) roleBelongsToTenant(tenantID string, roleID string) bool {
	for _, role := range f.rolesByTenant[tenantID] {
		if role.ID == roleID {
			return true
		}
	}
	return false
}

func (f *fakeIAM) ListCampuses(_ context.Context, tenantID string) ([]iam.CampusItem, error) {
	return f.campusesByTenant[tenantID], nil
}

func (f *fakeIAM) GetCampus(_ context.Context, tenantID string, campusID string) (iam.CampusItem, error) {
	for _, c := range f.campusesByTenant[tenantID] {
		if c.ID == campusID {
			return c, nil
		}
	}
	return iam.CampusItem{}, iam.ErrNotFound
}

func (f *fakeIAM) CreateCampus(_ context.Context, tenantID string, input iam.CreateCampusInput) (iam.CampusItem, error) {
	if strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Code) == "" {
		return iam.CampusItem{}, errors.New("campus name and code are required")
	}
	item := iam.CampusItem{ID: "campus-" + input.Code, TenantID: tenantID, Name: input.Name, Code: input.Code, City: input.City, Status: "active"}
	f.campusesByTenant[tenantID] = append(f.campusesByTenant[tenantID], item)
	return item, nil
}

func (f *fakeIAM) UpdateCampus(_ context.Context, tenantID string, campusID string, input iam.UpdateCampusInput) (iam.CampusItem, error) {
	items := f.campusesByTenant[tenantID]
	for i := range items {
		if items[i].ID == campusID {
			if strings.TrimSpace(input.Name) != "" {
				items[i].Name = input.Name
			}
			if strings.TrimSpace(input.City) != "" {
				items[i].City = input.City
			}
			if strings.TrimSpace(input.Status) != "" {
				items[i].Status = input.Status
			}
			f.campusesByTenant[tenantID] = items
			return items[i], nil
		}
	}
	return iam.CampusItem{}, iam.ErrNotFound
}

func (f *fakeIAM) ListSessions(_ context.Context, tenantID string) ([]iam.SessionItem, error) {
	return f.sessionsByTenant[tenantID], nil
}

func (f *fakeIAM) RevokeSession(_ context.Context, tenantID string, sessionID string) error {
	items := f.sessionsByTenant[tenantID]
	for i := range items {
		if items[i].ID == sessionID {
			t := items[i].CreatedAt
			items[i].RevokedAt = &t
			f.sessionsByTenant[tenantID] = items
			return nil
		}
	}
	return iam.ErrNotFound
}

func (f *fakeIAM) ListUserRoles(_ context.Context, tenantID string, userID string) ([]iam.RoleItem, error) {
	if !f.userBelongsToTenant(tenantID, userID) {
		return nil, iam.ErrNotFound
	}
	return f.userRolesByUserID[userID], nil
}

func (f *fakeIAM) SetUserRoles(_ context.Context, tenantID string, userID string, input iam.SetUserRolesInput) error {
	if !f.userBelongsToTenant(tenantID, userID) {
		return iam.ErrNotFound
	}
	selected := []iam.RoleItem{}
	for _, roleID := range input.RoleIDs {
		found := false
		for _, role := range f.rolesByTenant[tenantID] {
			if role.ID == roleID {
				selected = append(selected, role)
				found = true
				break
			}
		}
		if !found {
			return errors.New("role is outside tenant scope")
		}
	}
	f.userRolesByUserID[userID] = selected
	return nil
}

func (f *fakeIAM) ListAcademicYears(_ context.Context, tenantID string) ([]iam.AcademicYearItem, error) {
	_ = tenantID
	return []iam.AcademicYearItem{}, nil
}

func (f *fakeIAM) CreateAcademicYear(_ context.Context, tenantID string, input iam.CreateAcademicYearInput) (iam.AcademicYearItem, error) {
	for _, c := range f.campusesByTenant[tenantID] {
		if c.ID == input.CampusID {
			return iam.AcademicYearItem{ID: "ay-1", TenantID: tenantID, CampusID: input.CampusID, Name: input.Name, StartsOn: input.StartsOn, EndsOn: input.EndsOn, IsCurrent: input.IsCurrent, Status: "active"}, nil
		}
	}
	return iam.AcademicYearItem{}, iam.ErrNotFound
}

func (f *fakeIAM) userBelongsToTenant(tenantID string, userID string) bool {
	for _, u := range f.usersByTenant[tenantID] {
		if u.ID == userID {
			return true
		}
	}
	return false
}

func newRouterWithFakeIAM(iamSvc IAMService) http.Handler {
	return newRouterWithFakes(iamSvc, nil)
}

func newRouterWithFakes(iamSvc IAMService, syncSvc SyncService) http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(RouterDeps{
		Logger:         logger,
		AllowedOrigins: "http://localhost:5173",
		Postgres:       mockPinger{},
		Valkey:         mockPinger{},
		IAM:            iamSvc,
		Sync:           syncSvc,
	})
}

func (f *fakeSync) PushOutbox(_ context.Context, _ string, _ string, _ syncsvc.PushOutboxInput) (syncsvc.PushOutboxResult, error) {
	return f.pushResult, nil
}

func (f *fakeSync) PullChanges(_ context.Context, _ string, _ string, _ string, _ int) (syncsvc.PullChangeResult, error) {
	return f.pullResult, nil
}

func (f *fakeSync) ListConflicts(_ context.Context, _ string) ([]syncsvc.ConflictItem, error) {
	return f.conflicts, nil
}

func (f *fakeSync) ResolveConflict(_ context.Context, _ string, _ string, _ string) error {
	if f.resolveNotFound {
		return syncsvc.ErrNotFound
	}
	return nil
}

func TestProtectedUsersRequiresAuth(t *testing.T) {
	iamSvc := newFakeIAM()
	h := newRouterWithFakeIAM(iamSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
}

func TestUsersForbiddenWithoutPermission(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-no-perm"] = auth.Principal{
		SessionID:   "session-1",
		UserID:      "user-1",
		TenantID:    "tenant-1",
		Permissions: map[string]struct{}{},
	}

	h := newRouterWithFakeIAM(iamSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.Header.Set("Authorization", "Bearer token-no-perm")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", rec.Code)
	}
}

func TestUsersTenantIsolationUsesAuthContextTenant(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-tenant-a"] = auth.Principal{
		SessionID: "session-2",
		UserID:    "user-2",
		TenantID:  "tenant-a",
		Permissions: map[string]struct{}{
			"users.view": {},
		},
	}
	iamSvc.usersByTenant["tenant-a"] = []iam.UserItem{{ID: "ua1", Username: "alice", FullName: "Alice A", Status: "active"}}
	iamSvc.usersByTenant["tenant-b"] = []iam.UserItem{{ID: "ub1", Username: "bob", FullName: "Bob B", Status: "active"}}

	h := newRouterWithFakeIAM(iamSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users?tenant_id=tenant-b", nil)
	req.Header.Set("Authorization", "Bearer token-tenant-a")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if iamSvc.lastListUsersTenant != "tenant-a" {
		t.Fatalf("expected tenant from auth context to be tenant-a, got %s", iamSvc.lastListUsersTenant)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "alice") {
		t.Fatalf("expected tenant-a user in response, got %s", body)
	}
	if strings.Contains(body, "bob") {
		t.Fatalf("expected tenant-b user to be excluded, got %s", body)
	}
}

func TestSessionRevocationAfterLogout(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-revocable"] = auth.Principal{
		SessionID: "session-3",
		UserID:    "user-3",
		TenantID:  "tenant-3",
		Permissions: map[string]struct{}{
			"users.view": {},
		},
	}

	h := newRouterWithFakeIAM(iamSvc)

	meReq1 := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq1.Header.Set("Authorization", "Bearer token-revocable")
	meRec1 := httptest.NewRecorder()
	h.ServeHTTP(meRec1, meReq1)
	if meRec1.Code != http.StatusOK {
		t.Fatalf("expected first me status 200, got %d", meRec1.Code)
	}

	logoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutReq.Header.Set("Authorization", "Bearer token-revocable")
	logoutRec := httptest.NewRecorder()
	h.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusOK {
		t.Fatalf("expected logout status 200, got %d", logoutRec.Code)
	}

	meReq2 := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq2.Header.Set("Authorization", "Bearer token-revocable")
	meRec2 := httptest.NewRecorder()
	h.ServeHTTP(meRec2, meReq2)
	if meRec2.Code != http.StatusUnauthorized {
		t.Fatalf("expected second me status 401 after logout, got %d", meRec2.Code)
	}
}

func TestPermissionsRequiresAuth(t *testing.T) {
	iamSvc := newFakeIAM()
	h := newRouterWithFakeIAM(iamSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/permissions", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
}

func TestPermissionsForbiddenWithoutPermission(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-no-perm-view"] = auth.Principal{
		SessionID:   "session-4",
		UserID:      "user-4",
		TenantID:    "tenant-4",
		Permissions: map[string]struct{}{"users.view": {}},
	}
	h := newRouterWithFakeIAM(iamSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/permissions", nil)
	req.Header.Set("Authorization", "Bearer token-no-perm-view")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", rec.Code)
	}
}

func TestPermissionsListSuccess(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-perm-view"] = auth.Principal{
		SessionID: "session-5",
		UserID:    "user-5",
		TenantID:  "tenant-5",
		Permissions: map[string]struct{}{
			"permissions.view": {},
		},
	}
	iamSvc.permissions = []iam.PermissionItem{
		{ID: "p1", Code: "users.view", Module: "users", Description: "View users"},
		{ID: "p2", Code: "permissions.view", Module: "permissions", Description: "View permissions"},
	}

	h := newRouterWithFakeIAM(iamSvc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/permissions", nil)
	req.Header.Set("Authorization", "Bearer token-perm-view")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "permissions.view") {
		t.Fatalf("expected permissions payload, got %s", body)
	}
}

func TestRolesRequiresAuth(t *testing.T) {
	iamSvc := newFakeIAM()
	h := newRouterWithFakeIAM(iamSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/roles", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
}

func TestRolesForbiddenWithoutPermission(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-no-role-view"] = auth.Principal{
		SessionID:   "session-6",
		UserID:      "user-6",
		TenantID:    "tenant-6",
		Permissions: map[string]struct{}{"users.view": {}},
	}
	h := newRouterWithFakeIAM(iamSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/roles", nil)
	req.Header.Set("Authorization", "Bearer token-no-role-view")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", rec.Code)
	}
}

func TestRolesTenantIsolationUsesAuthContextTenant(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-role-tenant-a"] = auth.Principal{
		SessionID: "session-7",
		UserID:    "user-7",
		TenantID:  "tenant-a",
		Permissions: map[string]struct{}{
			"roles.view": {},
		},
	}
	iamSvc.rolesByTenant["tenant-a"] = []iam.RoleItem{{ID: "ra1", TenantID: "tenant-a", Name: "Coordinator", Code: "coordinator", IsSystem: false}}
	iamSvc.rolesByTenant["tenant-b"] = []iam.RoleItem{{ID: "rb1", TenantID: "tenant-b", Name: "Other", Code: "other", IsSystem: false}}

	h := newRouterWithFakeIAM(iamSvc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/roles?tenant_id=tenant-b", nil)
	req.Header.Set("Authorization", "Bearer token-role-tenant-a")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if iamSvc.lastListRolesTenant != "tenant-a" {
		t.Fatalf("expected tenant from auth context to be tenant-a, got %s", iamSvc.lastListRolesTenant)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "Coordinator") {
		t.Fatalf("expected tenant-a role in response, got %s", body)
	}
	if strings.Contains(body, "Other") {
		t.Fatalf("expected tenant-b role to be excluded, got %s", body)
	}
}

func TestRolesCreateRequiresManagePermission(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-no-role-manage"] = auth.Principal{
		SessionID:   "session-8",
		UserID:      "user-8",
		TenantID:    "tenant-8",
		Permissions: map[string]struct{}{"roles.view": {}},
	}
	h := newRouterWithFakeIAM(iamSvc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/roles", strings.NewReader(`{"name":"Academic Coordinator"}`))
	req.Header.Set("Authorization", "Bearer token-no-role-manage")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", rec.Code)
	}
}

func TestRolesCreateSuccess(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-role-manage"] = auth.Principal{
		SessionID: "session-9",
		UserID:    "user-9",
		TenantID:  "tenant-9",
		Permissions: map[string]struct{}{
			"roles.manage": {},
		},
	}
	h := newRouterWithFakeIAM(iamSvc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/roles", strings.NewReader(`{"name":"Academic Coordinator"}`))
	req.Header.Set("Authorization", "Bearer token-role-manage")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "academic_coordinator") {
		t.Fatalf("expected normalized role code in response, got %s", body)
	}
}

func TestRolePermissionsRequiresAuth(t *testing.T) {
	iamSvc := newFakeIAM()
	h := newRouterWithFakeIAM(iamSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/roles/role-1/permissions", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
}

func TestRolePermissionsListForbiddenWithoutRolesView(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-role-perm-no-view"] = auth.Principal{
		SessionID:   "session-10",
		UserID:      "user-10",
		TenantID:    "tenant-10",
		Permissions: map[string]struct{}{"users.view": {}},
	}

	h := newRouterWithFakeIAM(iamSvc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/roles/role-10/permissions", nil)
	req.Header.Set("Authorization", "Bearer token-role-perm-no-view")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", rec.Code)
	}
}

func TestRolePermissionsSetForbiddenWithoutRolesManage(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-role-perm-no-manage"] = auth.Principal{
		SessionID:   "session-11",
		UserID:      "user-11",
		TenantID:    "tenant-11",
		Permissions: map[string]struct{}{"roles.view": {}},
	}

	h := newRouterWithFakeIAM(iamSvc)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/roles/role-11/permissions", strings.NewReader(`{"permission_codes":["users.view"]}`))
	req.Header.Set("Authorization", "Bearer token-role-perm-no-manage")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", rec.Code)
	}
}

func TestRolePermissionsTenantBoundaryNotFound(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-role-perm-manage"] = auth.Principal{
		SessionID: "session-12",
		UserID:    "user-12",
		TenantID:  "tenant-a",
		Permissions: map[string]struct{}{
			"roles.manage": {},
			"roles.view":   {},
		},
	}
	iamSvc.rolesByTenant["tenant-b"] = []iam.RoleItem{{ID: "role-b-1", TenantID: "tenant-b", Name: "Other", Code: "other", IsSystem: false}}

	h := newRouterWithFakeIAM(iamSvc)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/roles/role-b-1/permissions", strings.NewReader(`{"permission_codes":["users.view"]}`))
	req.Header.Set("Authorization", "Bearer token-role-perm-manage")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 for cross-tenant role, got %d", rec.Code)
	}
}

func TestRolePermissionsSetAndListSuccess(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.permissions = []iam.PermissionItem{
		{ID: "p1", Code: "users.view", Module: "users", Description: "View users"},
		{ID: "p2", Code: "roles.view", Module: "roles", Description: "View roles"},
	}
	iamSvc.tokens["token-role-perm-success"] = auth.Principal{
		SessionID: "session-13",
		UserID:    "user-13",
		TenantID:  "tenant-13",
		Permissions: map[string]struct{}{
			"roles.manage": {},
			"roles.view":   {},
		},
	}
	iamSvc.rolesByTenant["tenant-13"] = []iam.RoleItem{{ID: "role-13", TenantID: "tenant-13", Name: "Coordinator", Code: "coordinator", IsSystem: false}}

	h := newRouterWithFakeIAM(iamSvc)

	setReq := httptest.NewRequest(http.MethodPost, "/api/v1/roles/role-13/permissions", strings.NewReader(`{"permission_codes":["users.view","roles.view"]}`))
	setReq.Header.Set("Authorization", "Bearer token-role-perm-success")
	setReq.Header.Set("Content-Type", "application/json")
	setRec := httptest.NewRecorder()
	h.ServeHTTP(setRec, setReq)
	if setRec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", setRec.Code)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/roles/role-13/permissions", nil)
	listReq.Header.Set("Authorization", "Bearer token-role-perm-success")
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", listRec.Code)
	}

	body := listRec.Body.String()
	if !strings.Contains(body, "users.view") || !strings.Contains(body, "roles.view") {
		t.Fatalf("expected assigned permissions in response, got %s", body)
	}
}

func TestCampusesEndpointsFlow(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-campus-manage"] = auth.Principal{SessionID: "s14", UserID: "u14", TenantID: "tenant-14", Permissions: map[string]struct{}{"campuses.view": {}, "campuses.manage": {}}}

	h := newRouterWithFakeIAM(iamSvc)

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/campuses", strings.NewReader(`{"name":"Main Campus","code":"main","city":"Multan"}`))
	createReq.Header.Set("Authorization", "Bearer token-campus-manage")
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	h.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", createRec.Code)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/campuses", nil)
	listReq.Header.Set("Authorization", "Bearer token-campus-manage")
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK || !strings.Contains(listRec.Body.String(), "Main Campus") {
		t.Fatalf("expected listed campus, got %d %s", listRec.Code, listRec.Body.String())
	}

	patchReq := httptest.NewRequest(http.MethodPatch, "/api/v1/campuses/campus-main", strings.NewReader(`{"name":"Main Campus Updated","status":"active"}`))
	patchReq.Header.Set("Authorization", "Bearer token-campus-manage")
	patchReq.Header.Set("Content-Type", "application/json")
	patchRec := httptest.NewRecorder()
	h.ServeHTTP(patchRec, patchReq)
	if patchRec.Code != http.StatusOK || !strings.Contains(patchRec.Body.String(), "Main Campus Updated") {
		t.Fatalf("expected updated campus, got %d %s", patchRec.Code, patchRec.Body.String())
	}
}

func TestSessionsEndpointsFlow(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-session-admin"] = auth.Principal{SessionID: "s15", UserID: "u15", TenantID: "tenant-15", Permissions: map[string]struct{}{"sessions.view": {}, "sessions.revoke": {}}}
	iamSvc.sessionsByTenant["tenant-15"] = []iam.SessionItem{{ID: "sess-1", TenantID: "tenant-15", UserID: "u1", CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour)}}

	h := newRouterWithFakeIAM(iamSvc)

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/sessions", nil)
	listReq.Header.Set("Authorization", "Bearer token-session-admin")
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK || !strings.Contains(listRec.Body.String(), "sess-1") {
		t.Fatalf("expected listed session, got %d %s", listRec.Code, listRec.Body.String())
	}

	revokeReq := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/sess-1/revoke", nil)
	revokeReq.Header.Set("Authorization", "Bearer token-session-admin")
	revokeRec := httptest.NewRecorder()
	h.ServeHTTP(revokeRec, revokeReq)
	if revokeRec.Code != http.StatusOK {
		t.Fatalf("expected revoke status 200, got %d", revokeRec.Code)
	}
}

func TestUserRolesAssignmentFlow(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-user-role-admin"] = auth.Principal{SessionID: "s16", UserID: "u16", TenantID: "tenant-16", Permissions: map[string]struct{}{"roles.view": {}, "roles.manage": {}}}
	iamSvc.usersByTenant["tenant-16"] = []iam.UserItem{{ID: "user-16", Username: "teacher", FullName: "Teacher", Status: "active"}}
	iamSvc.rolesByTenant["tenant-16"] = []iam.RoleItem{{ID: "role-teacher", TenantID: "tenant-16", Name: "Teacher", Code: "teacher", IsSystem: false}}

	h := newRouterWithFakeIAM(iamSvc)

	setReq := httptest.NewRequest(http.MethodPost, "/api/v1/users/user-16/roles", strings.NewReader(`{"role_ids":["role-teacher"]}`))
	setReq.Header.Set("Authorization", "Bearer token-user-role-admin")
	setReq.Header.Set("Content-Type", "application/json")
	setRec := httptest.NewRecorder()
	h.ServeHTTP(setRec, setReq)
	if setRec.Code != http.StatusOK {
		t.Fatalf("expected role assignment status 200, got %d", setRec.Code)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/users/user-16/roles", nil)
	listReq.Header.Set("Authorization", "Bearer token-user-role-admin")
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK || !strings.Contains(listRec.Body.String(), "Teacher") {
		t.Fatalf("expected assigned role list, got %d %s", listRec.Code, listRec.Body.String())
	}
}

func TestAcademicYearsCreateAndList(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-ay-admin"] = auth.Principal{SessionID: "s17", UserID: "u17", TenantID: "tenant-17", Permissions: map[string]struct{}{"campuses.view": {}, "campuses.manage": {}}}
	iamSvc.campusesByTenant["tenant-17"] = []iam.CampusItem{{ID: "campus-17", TenantID: "tenant-17", Name: "Main", Code: "main", Status: "active"}}

	h := newRouterWithFakeIAM(iamSvc)

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/academic-years", strings.NewReader(`{"campus_id":"campus-17","name":"2026-2027","starts_on":"2026-04-01","ends_on":"2027-03-31","is_current":true}`))
	createReq.Header.Set("Authorization", "Bearer token-ay-admin")
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	h.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected academic year create status 201, got %d", createRec.Code)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/academic-years", nil)
	listReq.Header.Set("Authorization", "Bearer token-ay-admin")
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected academic years list status 200, got %d", listRec.Code)
	}
}

func TestSyncPushPullAndConflictFlow(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-sync-admin"] = auth.Principal{
		SessionID: "s18",
		UserID:    "u18",
		TenantID:  "tenant-18",
		Permissions: map[string]struct{}{
			"sync.push":             {},
			"sync.pull":             {},
			"sync.conflicts.view":   {},
			"sync.conflicts.manage": {},
		},
	}

	syncSvc := &fakeSync{
		pushResult: syncsvc.PushOutboxResult{AcceptedEventIDs: []string{"evt-1"}},
		pullResult: syncsvc.PullChangeResult{
			Stream: "entity_changes",
			Cursor: time.Now().UTC().Format(time.RFC3339),
			Changes: []syncsvc.ChangeItem{{
				Stream: "entity_changes", EventID: "evt-1", EntityType: "student", EntityID: "stu-1", Operation: "create", Payload: map[string]interface{}{"full_name": "Student 1"}, CreatedAt: time.Now().UTC().Format(time.RFC3339),
			}},
		},
		conflicts: []syncsvc.ConflictItem{{
			ConflictID: "conf-1", EntityType: "student", EntityID: "stu-1", LocalPayload: map[string]interface{}{"full_name": "A"}, ServerPayload: map[string]interface{}{"full_name": "B"}, Reason: "version mismatch", CreatedAt: time.Now().UTC().Format(time.RFC3339), Resolution: "",
		}},
	}

	h := newRouterWithFakes(iamSvc, syncSvc)

	pushReq := httptest.NewRequest(http.MethodPost, "/api/v1/sync/outbox/push", strings.NewReader(`{"device_id":"desktop-1","events":[{"event_id":"evt-1","entity_type":"student","entity_id":"stu-1","operation":"create","base_version":0,"new_version":1,"payload":{"full_name":"Student 1"},"created_at":"2026-09-05T00:00:00Z","attempts":0,"status":"pending","last_error":"","synced_at":null}]}`))
	pushReq.Header.Set("Authorization", "Bearer token-sync-admin")
	pushReq.Header.Set("Content-Type", "application/json")
	pushRec := httptest.NewRecorder()
	h.ServeHTTP(pushRec, pushReq)
	if pushRec.Code != http.StatusOK || !strings.Contains(pushRec.Body.String(), "evt-1") {
		t.Fatalf("expected sync push success, got %d %s", pushRec.Code, pushRec.Body.String())
	}

	pullReq := httptest.NewRequest(http.MethodGet, "/api/v1/sync/changes/pull?stream=entity_changes&cursor=&limit=100", nil)
	pullReq.Header.Set("Authorization", "Bearer token-sync-admin")
	pullRec := httptest.NewRecorder()
	h.ServeHTTP(pullRec, pullReq)
	if pullRec.Code != http.StatusOK || !strings.Contains(pullRec.Body.String(), "entity_changes") {
		t.Fatalf("expected sync pull success, got %d %s", pullRec.Code, pullRec.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/sync/conflicts", nil)
	listReq.Header.Set("Authorization", "Bearer token-sync-admin")
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK || !strings.Contains(listRec.Body.String(), "conf-1") {
		t.Fatalf("expected conflicts list success, got %d %s", listRec.Code, listRec.Body.String())
	}

	resolveReq := httptest.NewRequest(http.MethodPost, "/api/v1/sync/conflicts/conf-1/resolve", strings.NewReader(`{"resolution":"manual_keep_local"}`))
	resolveReq.Header.Set("Authorization", "Bearer token-sync-admin")
	resolveReq.Header.Set("Content-Type", "application/json")
	resolveRec := httptest.NewRecorder()
	h.ServeHTTP(resolveRec, resolveReq)
	if resolveRec.Code != http.StatusOK {
		t.Fatalf("expected conflict resolve success, got %d %s", resolveRec.Code, resolveRec.Body.String())
	}
}

func TestSyncEndpointsForbiddenWithoutPermissions(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-sync-no-perm"] = auth.Principal{
		SessionID:   "s19",
		UserID:      "u19",
		TenantID:    "tenant-19",
		Permissions: map[string]struct{}{"users.view": {}},
	}

	h := newRouterWithFakes(iamSvc, &fakeSync{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sync/outbox/push", strings.NewReader(`{"device_id":"d1","events":[]}`))
	req.Header.Set("Authorization", "Bearer token-sync-no-perm")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", rec.Code)
	}
}

func TestSyncConflictResolveNotFound(t *testing.T) {
	iamSvc := newFakeIAM()
	iamSvc.tokens["token-sync-manage"] = auth.Principal{
		SessionID: "s20",
		UserID:    "u20",
		TenantID:  "tenant-20",
		Permissions: map[string]struct{}{
			"sync.conflicts.manage": {},
		},
	}

	h := newRouterWithFakes(iamSvc, &fakeSync{resolveNotFound: true})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sync/conflicts/conf-x/resolve", strings.NewReader(`{"resolution":"manual_keep_server"}`))
	req.Header.Set("Authorization", "Bearer token-sync-manage")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}
