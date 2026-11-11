package iam

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"school-erp/services/api/internal/platform/auth"
)

var (
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
	ErrAlreadyBootstrapped = errors.New("first admin is already configured")
	ErrConflict            = errors.New("conflict")
	ErrNotFound            = errors.New("not_found")
)

type Service struct {
	db         *pgxpool.Pool
	sessionTTL time.Duration
}

type BootstrapInput struct {
	TenantName    string `json:"tenant_name"`
	TenantCode    string `json:"tenant_code"`
	CampusName    string `json:"campus_name"`
	CampusCode    string `json:"campus_code"`
	CampusCity    string `json:"campus_city"`
	AdminFullName string `json:"admin_full_name"`
	AdminUsername string `json:"admin_username"`
	AdminEmail    string `json:"admin_email"`
	AdminPassword string `json:"admin_password"`
}

type LoginInput struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
	DeviceID   string `json:"device_id"`
}

type AuthResult struct {
	AccessToken string    `json:"access_token"`
	ExpiresAt   time.Time `json:"expires_at"`
	User        MeResult  `json:"user"`
}

type MeResult struct {
	UserID      string   `json:"user_id"`
	TenantID    string   `json:"tenant_id"`
	Username    string   `json:"username"`
	FullName    string   `json:"full_name"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

type UserItem struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email,omitempty"`
	FullName string `json:"full_name"`
	Status   string `json:"status"`
}

type PermissionItem struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Module      string `json:"module"`
	Description string `json:"description"`
}

type RoleItem struct {
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	Name     string `json:"name"`
	Code     string `json:"code"`
	IsSystem bool   `json:"is_system"`
}

type CreateRoleInput struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type SetRolePermissionsInput struct {
	PermissionCodes []string `json:"permission_codes"`
}

type CampusItem struct {
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	Name     string `json:"name"`
	Code     string `json:"code"`
	City     string `json:"city,omitempty"`
	Status   string `json:"status"`
}

type CreateCampusInput struct {
	Name string `json:"name"`
	Code string `json:"code"`
	City string `json:"city"`
}

type UpdateCampusInput struct {
	Name   string `json:"name"`
	City   string `json:"city"`
	Status string `json:"status"`
}

type SessionItem struct {
	ID        string     `json:"id"`
	TenantID  string     `json:"tenant_id"`
	UserID    string     `json:"user_id"`
	DeviceID  string     `json:"device_id,omitempty"`
	IP        string     `json:"ip_address,omitempty"`
	UserAgent string     `json:"user_agent,omitempty"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type SetUserRolesInput struct {
	RoleIDs []string `json:"role_ids"`
}

type AcademicYearItem struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	CampusID  string `json:"campus_id"`
	Name      string `json:"name"`
	StartsOn  string `json:"starts_on"`
	EndsOn    string `json:"ends_on"`
	IsCurrent bool   `json:"is_current"`
	Status    string `json:"status"`
}

type CreateAcademicYearInput struct {
	CampusID  string `json:"campus_id"`
	Name      string `json:"name"`
	StartsOn  string `json:"starts_on"`
	EndsOn    string `json:"ends_on"`
	IsCurrent bool   `json:"is_current"`
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db, sessionTTL: 24 * time.Hour}
}

func (s *Service) BootstrapFirstAdmin(ctx context.Context, input BootstrapInput) error {
	if strings.TrimSpace(input.TenantName) == "" || strings.TrimSpace(input.AdminUsername) == "" || len(input.AdminPassword) < 8 {
		return fmt.Errorf("invalid bootstrap input")
	}

	var usersCount int
	if err := s.db.QueryRow(ctx, `SELECT COUNT(1) FROM users`).Scan(&usersCount); err != nil {
		return err
	}
	if usersCount > 0 {
		return ErrAlreadyBootstrapped
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(input.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var tenantID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO tenants (name, code) VALUES ($1, $2) RETURNING id
	`, input.TenantName, input.TenantCode).Scan(&tenantID); err != nil {
		return err
	}

	var campusID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO campuses (tenant_id, name, code, city) VALUES ($1, $2, $3, $4) RETURNING id
	`, tenantID, input.CampusName, input.CampusCode, input.CampusCity).Scan(&campusID); err != nil {
		return err
	}

	_, _ = campusID, tenantID

	var roleID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO roles (tenant_id, name, code, is_system) VALUES ($1, 'School Owner', 'school_owner', TRUE) RETURNING id
	`, tenantID).Scan(&roleID); err != nil {
		return err
	}

	var userID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (tenant_id, username, email, password_hash, full_name)
		VALUES ($1, $2, NULLIF($3, ''), $4, $5)
		RETURNING id
	`, tenantID, input.AdminUsername, input.AdminEmail, string(hashBytes), input.AdminFullName).Scan(&userID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, userID, roleID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO role_permissions (role_id, permission_id)
		SELECT $1, id FROM permissions
		ON CONFLICT DO NOTHING
	`, roleID); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func (s *Service) Login(ctx context.Context, input LoginInput, ip string, userAgent string) (AuthResult, error) {
	identifier := strings.TrimSpace(input.Identifier)
	if identifier == "" || input.Password == "" {
		return AuthResult{}, ErrUnauthorized
	}

	type userRecord struct {
		ID             string
		TenantID       string
		Username       string
		FullName       string
		PasswordHash   string
		Status         string
		FailedAttempts int
		LockedUntil    *time.Time
	}

	var u userRecord
	err := s.db.QueryRow(ctx, `
		SELECT id, tenant_id, username, full_name, password_hash, status, failed_attempts, locked_until
		FROM users
		WHERE username = $1 OR email = $1
	`, identifier).Scan(&u.ID, &u.TenantID, &u.Username, &u.FullName, &u.PasswordHash, &u.Status, &u.FailedAttempts, &u.LockedUntil)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuthResult{}, ErrUnauthorized
		}
		return AuthResult{}, err
	}

	if u.Status != "active" {
		return AuthResult{}, ErrUnauthorized
	}
	if u.LockedUntil != nil && u.LockedUntil.After(time.Now()) {
		return AuthResult{}, ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(input.Password)); err != nil {
		lockUntil := time.Time{}
		_, _ = s.db.Exec(ctx, `
			UPDATE users
			SET
				failed_attempts = failed_attempts + 1,
				locked_until = CASE WHEN failed_attempts + 1 >= 5 THEN NOW() + INTERVAL '15 minutes' ELSE locked_until END,
				updated_at = NOW()
			WHERE id = $1
		`, u.ID)
		_ = lockUntil
		return AuthResult{}, ErrUnauthorized
	}

	_, _ = s.db.Exec(ctx, `UPDATE users SET failed_attempts = 0, locked_until = NULL, updated_at = NOW() WHERE id = $1`, u.ID)

	rawToken, tokenHash, err := newToken()
	if err != nil {
		return AuthResult{}, err
	}

	expiresAt := time.Now().Add(s.sessionTTL)
	var sessionID string
	if err := s.db.QueryRow(ctx, `
		INSERT INTO user_sessions (tenant_id, user_id, device_id, token_hash, ip_address, user_agent, expires_at)
		VALUES ($1, $2, NULLIF($3, ''), $4, NULLIF($5, ''), NULLIF($6, ''), $7)
		RETURNING id
	`, u.TenantID, u.ID, input.DeviceID, tokenHash, ip, userAgent, expiresAt).Scan(&sessionID); err != nil {
		return AuthResult{}, err
	}

	principal, err := s.ValidateSession(ctx, rawToken)
	if err != nil {
		return AuthResult{}, err
	}
	principal.SessionID = sessionID

	me, err := s.Me(ctx, principal)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		AccessToken: rawToken,
		ExpiresAt:   expiresAt,
		User:        me,
	}, nil
}

func (s *Service) ValidateSession(ctx context.Context, rawToken string) (auth.Principal, error) {
	h := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(h[:])

	var p auth.Principal
	p.Permissions = map[string]struct{}{}

	err := s.db.QueryRow(ctx, `
		SELECT s.id, s.user_id, s.tenant_id
		FROM user_sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1
		  AND s.revoked_at IS NULL
		  AND s.expires_at > NOW()
		  AND u.status = 'active'
	`, tokenHash).Scan(&p.SessionID, &p.UserID, &p.TenantID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.Principal{}, ErrUnauthorized
		}
		return auth.Principal{}, err
	}

	rows, err := s.db.Query(ctx, `
		SELECT DISTINCT p.code
		FROM user_roles ur
		JOIN role_permissions rp ON rp.role_id = ur.role_id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = $1
	`, p.UserID)
	if err != nil {
		return auth.Principal{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return auth.Principal{}, err
		}
		p.Permissions[code] = struct{}{}
	}

	return p, nil
}

func (s *Service) Logout(ctx context.Context, sessionID string) error {
	_, err := s.db.Exec(ctx, `UPDATE user_sessions SET revoked_at = NOW() WHERE id = $1 AND revoked_at IS NULL`, sessionID)
	return err
}

func (s *Service) LogoutAll(ctx context.Context, tenantID string, userID string) error {
	_, err := s.db.Exec(ctx, `
		UPDATE user_sessions
		SET revoked_at = NOW()
		WHERE tenant_id = $1 AND user_id = $2 AND revoked_at IS NULL
	`, tenantID, userID)
	return err
}

func (s *Service) Me(ctx context.Context, principal auth.Principal) (MeResult, error) {
	var res MeResult
	res.UserID = principal.UserID
	res.TenantID = principal.TenantID

	if err := s.db.QueryRow(ctx, `SELECT username, full_name FROM users WHERE id = $1 AND tenant_id = $2`, principal.UserID, principal.TenantID).Scan(&res.Username, &res.FullName); err != nil {
		return MeResult{}, err
	}

	rolesRows, err := s.db.Query(ctx, `
		SELECT DISTINCT r.name
		FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1
	`, principal.UserID)
	if err != nil {
		return MeResult{}, err
	}
	defer rolesRows.Close()
	for rolesRows.Next() {
		var role string
		if err := rolesRows.Scan(&role); err != nil {
			return MeResult{}, err
		}
		res.Roles = append(res.Roles, role)
	}

	for code := range principal.Permissions {
		res.Permissions = append(res.Permissions, code)
	}

	return res, nil
}

func (s *Service) ListUsers(ctx context.Context, tenantID string) ([]UserItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, username, COALESCE(email, ''), full_name, status
		FROM users
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT 100
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []UserItem
	for rows.Next() {
		var item UserItem
		if err := rows.Scan(&item.ID, &item.Username, &item.Email, &item.FullName, &item.Status); err != nil {
			return nil, err
		}
		users = append(users, item)
	}
	return users, nil
}

func (s *Service) ListPermissions(ctx context.Context) ([]PermissionItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, code, module, description
		FROM permissions
		ORDER BY module, code
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []PermissionItem
	for rows.Next() {
		var item PermissionItem
		if err := rows.Scan(&item.ID, &item.Code, &item.Module, &item.Description); err != nil {
			return nil, err
		}
		permissions = append(permissions, item)
	}

	return permissions, nil
}

func (s *Service) ListRoles(ctx context.Context, tenantID string) ([]RoleItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, name, code, is_system
		FROM roles
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []RoleItem
	for rows.Next() {
		var item RoleItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.Name, &item.Code, &item.IsSystem); err != nil {
			return nil, err
		}
		roles = append(roles, item)
	}

	return roles, nil
}

func (s *Service) CreateRole(ctx context.Context, tenantID string, input CreateRoleInput) (RoleItem, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return RoleItem{}, fmt.Errorf("role name is required")
	}

	code := strings.TrimSpace(input.Code)
	if code == "" {
		code = name
	}
	code = strings.ToLower(code)
	code = strings.ReplaceAll(code, " ", "_")

	var item RoleItem
	err := s.db.QueryRow(ctx, `
		INSERT INTO roles (tenant_id, name, code, is_system)
		VALUES ($1, $2, $3, FALSE)
		RETURNING id, tenant_id, name, code, is_system
	`, tenantID, name, code).Scan(&item.ID, &item.TenantID, &item.Name, &item.Code, &item.IsSystem)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			return RoleItem{}, ErrConflict
		}
		return RoleItem{}, err
	}

	return item, nil
}

func (s *Service) ListRolePermissions(ctx context.Context, tenantID string, roleID string) ([]PermissionItem, error) {
	if exists, err := s.roleBelongsToTenant(ctx, tenantID, roleID); err != nil {
		return nil, err
	} else if !exists {
		return nil, ErrNotFound
	}

	rows, err := s.db.Query(ctx, `
		SELECT p.id, p.code, p.module, p.description
		FROM role_permissions rp
		JOIN permissions p ON p.id = rp.permission_id
		WHERE rp.role_id = $1
		ORDER BY p.module, p.code
	`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []PermissionItem
	for rows.Next() {
		var item PermissionItem
		if err := rows.Scan(&item.ID, &item.Code, &item.Module, &item.Description); err != nil {
			return nil, err
		}
		permissions = append(permissions, item)
	}

	return permissions, nil
}

func (s *Service) SetRolePermissions(ctx context.Context, tenantID string, roleID string, input SetRolePermissionsInput) error {
	if exists, err := s.roleBelongsToTenant(ctx, tenantID, roleID); err != nil {
		return err
	} else if !exists {
		return ErrNotFound
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, roleID); err != nil {
		return err
	}

	for _, code := range input.PermissionCodes {
		normalized := strings.TrimSpace(code)
		if normalized == "" {
			continue
		}

		var permissionID string
		err := tx.QueryRow(ctx, `SELECT id FROM permissions WHERE code = $1`, normalized).Scan(&permissionID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("unknown permission code: %s", normalized)
			}
			return err
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO role_permissions (role_id, permission_id)
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING
		`, roleID, permissionID); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *Service) roleBelongsToTenant(ctx context.Context, tenantID string, roleID string) (bool, error) {
	var exists bool
	err := s.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM roles WHERE id = $1 AND tenant_id = $2
		)
	`, roleID, tenantID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (s *Service) ListCampuses(ctx context.Context, tenantID string) ([]CampusItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, name, code, COALESCE(city, ''), status
		FROM campuses
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []CampusItem
	for rows.Next() {
		var item CampusItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.Name, &item.Code, &item.City, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (s *Service) GetCampus(ctx context.Context, tenantID string, campusID string) (CampusItem, error) {
	var item CampusItem
	err := s.db.QueryRow(ctx, `
		SELECT id, tenant_id, name, code, COALESCE(city, ''), status
		FROM campuses
		WHERE tenant_id = $1 AND id = $2
	`, tenantID, campusID).Scan(&item.ID, &item.TenantID, &item.Name, &item.Code, &item.City, &item.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CampusItem{}, ErrNotFound
		}
		return CampusItem{}, err
	}

	return item, nil
}

func (s *Service) CreateCampus(ctx context.Context, tenantID string, input CreateCampusInput) (CampusItem, error) {
	name := strings.TrimSpace(input.Name)
	code := strings.TrimSpace(input.Code)
	if name == "" || code == "" {
		return CampusItem{}, fmt.Errorf("campus name and code are required")
	}

	var item CampusItem
	err := s.db.QueryRow(ctx, `
		INSERT INTO campuses (tenant_id, name, code, city, status)
		VALUES ($1, $2, $3, NULLIF($4, ''), 'active')
		RETURNING id, tenant_id, name, code, COALESCE(city, ''), status
	`, tenantID, name, code, strings.TrimSpace(input.City)).Scan(&item.ID, &item.TenantID, &item.Name, &item.Code, &item.City, &item.Status)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			return CampusItem{}, ErrConflict
		}
		return CampusItem{}, err
	}

	return item, nil
}

func (s *Service) UpdateCampus(ctx context.Context, tenantID string, campusID string, input UpdateCampusInput) (CampusItem, error) {
	if _, err := s.GetCampus(ctx, tenantID, campusID); err != nil {
		return CampusItem{}, err
	}

	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = "active"
	}

	var item CampusItem
	err := s.db.QueryRow(ctx, `
		UPDATE campuses
		SET
			name = COALESCE(NULLIF($3, ''), name),
			city = COALESCE(NULLIF($4, ''), city),
			status = COALESCE(NULLIF($5, ''), status),
			updated_at = NOW()
		WHERE tenant_id = $1 AND id = $2
		RETURNING id, tenant_id, name, code, COALESCE(city, ''), status
	`, tenantID, campusID, strings.TrimSpace(input.Name), strings.TrimSpace(input.City), status).Scan(&item.ID, &item.TenantID, &item.Name, &item.Code, &item.City, &item.Status)
	if err != nil {
		return CampusItem{}, err
	}

	return item, nil
}

func (s *Service) ListSessions(ctx context.Context, tenantID string) ([]SessionItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, user_id, COALESCE(device_id, ''), COALESCE(ip_address, ''), COALESCE(user_agent, ''), expires_at, revoked_at, created_at
		FROM user_sessions
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT 200
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []SessionItem
	for rows.Next() {
		var item SessionItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.UserID, &item.DeviceID, &item.IP, &item.UserAgent, &item.ExpiresAt, &item.RevokedAt, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (s *Service) RevokeSession(ctx context.Context, tenantID string, sessionID string) error {
	command, err := s.db.Exec(ctx, `
		UPDATE user_sessions
		SET revoked_at = NOW()
		WHERE tenant_id = $1 AND id = $2 AND revoked_at IS NULL
	`, tenantID, sessionID)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListUserRoles(ctx context.Context, tenantID string, userID string) ([]RoleItem, error) {
	if exists, err := s.userBelongsToTenant(ctx, tenantID, userID); err != nil {
		return nil, err
	} else if !exists {
		return nil, ErrNotFound
	}

	rows, err := s.db.Query(ctx, `
		SELECT r.id, r.tenant_id, r.name, r.code, r.is_system
		FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1 AND r.tenant_id = $2
		ORDER BY r.name
	`, userID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []RoleItem
	for rows.Next() {
		var role RoleItem
		if err := rows.Scan(&role.ID, &role.TenantID, &role.Name, &role.Code, &role.IsSystem); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}

	return roles, nil
}

func (s *Service) SetUserRoles(ctx context.Context, tenantID string, userID string, input SetUserRolesInput) error {
	if exists, err := s.userBelongsToTenant(ctx, tenantID, userID); err != nil {
		return err
	} else if !exists {
		return ErrNotFound
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1`, userID); err != nil {
		return err
	}

	for _, roleID := range input.RoleIDs {
		id := strings.TrimSpace(roleID)
		if id == "" {
			continue
		}

		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM roles WHERE id = $1 AND tenant_id = $2)`, id, tenantID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("role is outside tenant scope: %s", id)
		}

		if _, err := tx.Exec(ctx, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, userID, id); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *Service) ListAcademicYears(ctx context.Context, tenantID string) ([]AcademicYearItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, campus_id, name, starts_on::text, ends_on::text, is_current, status
		FROM academic_years
		WHERE tenant_id = $1
		ORDER BY starts_on DESC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var years []AcademicYearItem
	for rows.Next() {
		var item AcademicYearItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.CampusID, &item.Name, &item.StartsOn, &item.EndsOn, &item.IsCurrent, &item.Status); err != nil {
			return nil, err
		}
		years = append(years, item)
	}

	return years, nil
}

func (s *Service) CreateAcademicYear(ctx context.Context, tenantID string, input CreateAcademicYearInput) (AcademicYearItem, error) {
	if strings.TrimSpace(input.CampusID) == "" || strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.StartsOn) == "" || strings.TrimSpace(input.EndsOn) == "" {
		return AcademicYearItem{}, fmt.Errorf("campus_id, name, starts_on, and ends_on are required")
	}

	if exists, err := s.campusBelongsToTenant(ctx, tenantID, input.CampusID); err != nil {
		return AcademicYearItem{}, err
	} else if !exists {
		return AcademicYearItem{}, ErrNotFound
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return AcademicYearItem{}, err
	}
	defer tx.Rollback(ctx)

	if input.IsCurrent {
		if _, err := tx.Exec(ctx, `UPDATE academic_years SET is_current = FALSE, updated_at = NOW() WHERE tenant_id = $1 AND campus_id = $2`, tenantID, input.CampusID); err != nil {
			return AcademicYearItem{}, err
		}
	}

	var item AcademicYearItem
	err = tx.QueryRow(ctx, `
		INSERT INTO academic_years (tenant_id, campus_id, name, starts_on, ends_on, is_current, status)
		VALUES ($1, $2, $3, $4::date, $5::date, $6, 'active')
		RETURNING id, tenant_id, campus_id, name, starts_on::text, ends_on::text, is_current, status
	`, tenantID, input.CampusID, strings.TrimSpace(input.Name), input.StartsOn, input.EndsOn, input.IsCurrent).Scan(&item.ID, &item.TenantID, &item.CampusID, &item.Name, &item.StartsOn, &item.EndsOn, &item.IsCurrent, &item.Status)
	if err != nil {
		return AcademicYearItem{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return AcademicYearItem{}, err
	}

	return item, nil
}

func (s *Service) userBelongsToTenant(ctx context.Context, tenantID string, userID string) (bool, error) {
	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1 AND tenant_id = $2)`, userID, tenantID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (s *Service) campusBelongsToTenant(ctx context.Context, tenantID string, campusID string) (bool, error) {
	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM campuses WHERE id = $1 AND tenant_id = $2)`, campusID, tenantID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func newToken() (string, string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	raw := uuid.NewString() + "." + hex.EncodeToString(b)
	h := sha256.Sum256([]byte(raw))
	return raw, hex.EncodeToString(h[:]), nil
}
