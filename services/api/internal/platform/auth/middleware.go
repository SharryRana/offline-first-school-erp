package auth

import (
	"context"
	"net/http"
	"strings"

	"school-erp/services/api/internal/platform/requestctx"
	"school-erp/services/api/internal/platform/response"
)

type SessionValidator interface {
	ValidateSession(ctx context.Context, rawToken string) (Principal, error)
}

func Middleware(validator SessionValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cid := requestctx.CorrelationIDFromContext(r.Context())
			if validator == nil {
				response.Err(w, http.StatusServiceUnavailable, "not_ready", "auth validator is not configured", nil, cid)
				return
			}
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.Err(w, http.StatusUnauthorized, "unauthorized", "missing authorization header", nil, cid)
				return
			}

			const prefix = "Bearer "
			if !strings.HasPrefix(authHeader, prefix) {
				response.Err(w, http.StatusUnauthorized, "unauthorized", "invalid authorization scheme", nil, cid)
				return
			}

			token := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
			if token == "" {
				response.Err(w, http.StatusUnauthorized, "unauthorized", "empty token", nil, cid)
				return
			}

			principal, err := validator.ValidateSession(r.Context(), token)
			if err != nil {
				response.Err(w, http.StatusUnauthorized, "unauthorized", "invalid or expired session", nil, cid)
				return
			}

			ctx := context.WithValue(r.Context(), principalKey, principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequirePermission(permission string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cid := requestctx.CorrelationIDFromContext(r.Context())
			if !HasPermission(r.Context(), permission) {
				response.Err(w, http.StatusForbidden, "forbidden", "missing required permission", map[string]string{"permission": permission}, cid)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
