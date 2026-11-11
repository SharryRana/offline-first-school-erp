package auth

import "context"

type contextKey string

const principalKey contextKey = "principal"

type Principal struct {
	SessionID   string
	UserID      string
	TenantID    string
	Permissions map[string]struct{}
}

func principalFromContext(ctx context.Context) (Principal, bool) {
	v, ok := ctx.Value(principalKey).(Principal)
	return v, ok
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	return principalFromContext(ctx)
}

func UserIDFromContext(ctx context.Context) string {
	p, ok := principalFromContext(ctx)
	if !ok {
		return ""
	}
	return p.UserID
}

func TenantIDFromContext(ctx context.Context) string {
	p, ok := principalFromContext(ctx)
	if !ok {
		return ""
	}
	return p.TenantID
}

func SessionIDFromContext(ctx context.Context) string {
	p, ok := principalFromContext(ctx)
	if !ok {
		return ""
	}
	return p.SessionID
}

func HasPermission(ctx context.Context, permission string) bool {
	p, ok := principalFromContext(ctx)
	if !ok {
		return false
	}
	_, exists := p.Permissions[permission]
	return exists
}
