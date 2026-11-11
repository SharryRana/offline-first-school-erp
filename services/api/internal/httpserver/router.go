package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"school-erp/services/api/internal/academics"
	"school-erp/services/api/internal/iam"
	"school-erp/services/api/internal/platform/auth"
	"school-erp/services/api/internal/platform/requestctx"
	"school-erp/services/api/internal/platform/response"
	"school-erp/services/api/internal/syncsvc"
)

type Pinger interface {
	Ping(context.Context) error
}

type RouterDeps struct {
	Logger         *slog.Logger
	AllowedOrigins string
	Postgres       Pinger
	Valkey         Pinger
	IAM            IAMService
	Sync           SyncService
	Academics      AcademicsService
}

type IAMService interface {
	BootstrapFirstAdmin(ctx context.Context, input iam.BootstrapInput) error
	Login(ctx context.Context, input iam.LoginInput, ip string, userAgent string) (iam.AuthResult, error)
	ValidateSession(ctx context.Context, rawToken string) (auth.Principal, error)
	Me(ctx context.Context, principal auth.Principal) (iam.MeResult, error)
	Logout(ctx context.Context, sessionID string) error
	LogoutAll(ctx context.Context, tenantID string, userID string) error
	ListUsers(ctx context.Context, tenantID string) ([]iam.UserItem, error)
	ListPermissions(ctx context.Context) ([]iam.PermissionItem, error)
	ListRoles(ctx context.Context, tenantID string) ([]iam.RoleItem, error)
	CreateRole(ctx context.Context, tenantID string, input iam.CreateRoleInput) (iam.RoleItem, error)
	ListRolePermissions(ctx context.Context, tenantID string, roleID string) ([]iam.PermissionItem, error)
	SetRolePermissions(ctx context.Context, tenantID string, roleID string, input iam.SetRolePermissionsInput) error
	ListCampuses(ctx context.Context, tenantID string) ([]iam.CampusItem, error)
	GetCampus(ctx context.Context, tenantID string, campusID string) (iam.CampusItem, error)
	CreateCampus(ctx context.Context, tenantID string, input iam.CreateCampusInput) (iam.CampusItem, error)
	UpdateCampus(ctx context.Context, tenantID string, campusID string, input iam.UpdateCampusInput) (iam.CampusItem, error)
	ListSessions(ctx context.Context, tenantID string) ([]iam.SessionItem, error)
	RevokeSession(ctx context.Context, tenantID string, sessionID string) error
	ListUserRoles(ctx context.Context, tenantID string, userID string) ([]iam.RoleItem, error)
	SetUserRoles(ctx context.Context, tenantID string, userID string, input iam.SetUserRolesInput) error
	ListAcademicYears(ctx context.Context, tenantID string) ([]iam.AcademicYearItem, error)
	CreateAcademicYear(ctx context.Context, tenantID string, input iam.CreateAcademicYearInput) (iam.AcademicYearItem, error)
}

type SyncService interface {
	PushOutbox(ctx context.Context, tenantID string, userID string, input syncsvc.PushOutboxInput) (syncsvc.PushOutboxResult, error)
	PullChanges(ctx context.Context, tenantID string, stream string, cursor string, limit int) (syncsvc.PullChangeResult, error)
	ListConflicts(ctx context.Context, tenantID string) ([]syncsvc.ConflictItem, error)
	ResolveConflict(ctx context.Context, tenantID string, conflictID string, resolution string) error
}

type AcademicsService interface {
	ListAcademicTerms(ctx context.Context, tenantID string) ([]academics.AcademicTermItem, error)
	CreateAcademicTerm(ctx context.Context, tenantID string, input academics.CreateAcademicTermInput) (academics.AcademicTermItem, error)
	GetAcademicTerm(ctx context.Context, tenantID string, termID string) (academics.AcademicTermItem, error)
	UpdateAcademicTerm(ctx context.Context, tenantID string, termID string, input academics.UpdateAcademicTermInput) (academics.AcademicTermItem, error)
	DeleteAcademicTerm(ctx context.Context, tenantID string, termID string) error
	ListClasses(ctx context.Context, tenantID string) ([]academics.ClassItem, error)
	CreateClass(ctx context.Context, tenantID string, input academics.CreateClassInput) (academics.ClassItem, error)
	GetClass(ctx context.Context, tenantID string, classID string) (academics.ClassItem, error)
	UpdateClass(ctx context.Context, tenantID string, classID string, input academics.UpdateClassInput) (academics.ClassItem, error)
	DeleteClass(ctx context.Context, tenantID string, classID string) error
	ListSections(ctx context.Context, tenantID string, classID string) ([]academics.SectionItem, error)
	CreateSection(ctx context.Context, tenantID string, classID string, input academics.CreateSectionInput) (academics.SectionItem, error)
	UpdateSection(ctx context.Context, tenantID string, sectionID string, input academics.UpdateSectionInput) (academics.SectionItem, error)
	DeleteSection(ctx context.Context, tenantID string, sectionID string) error
	ListSubjects(ctx context.Context, tenantID string) ([]academics.SubjectItem, error)
	CreateSubject(ctx context.Context, tenantID string, input academics.CreateSubjectInput) (academics.SubjectItem, error)
	GetSubject(ctx context.Context, tenantID string, subjectID string) (academics.SubjectItem, error)
	UpdateSubject(ctx context.Context, tenantID string, subjectID string, input academics.UpdateSubjectInput) (academics.SubjectItem, error)
	DeleteSubject(ctx context.Context, tenantID string, subjectID string) error
	ListClassSubjects(ctx context.Context, tenantID string, classID string) ([]academics.ClassSubjectItem, error)
	SetClassSubjects(ctx context.Context, tenantID string, classID string, input academics.SetClassSubjectsInput) error
	ListTeacherAssignments(ctx context.Context, tenantID string) ([]academics.TeacherAssignmentItem, error)
	AssignTeacher(ctx context.Context, tenantID string, input academics.AssignTeacherInput) (academics.TeacherAssignmentItem, error)
	DeleteTeacherAssignment(ctx context.Context, tenantID string, assignmentID string) error
	ListRooms(ctx context.Context, tenantID string) ([]academics.RoomItem, error)
	CreateRoom(ctx context.Context, tenantID string, input academics.CreateRoomInput) (academics.RoomItem, error)
	UpdateRoom(ctx context.Context, tenantID string, roomID string, input academics.UpdateRoomInput) (academics.RoomItem, error)
	DeleteRoom(ctx context.Context, tenantID string, roomID string) error
	ListPeriodSettings(ctx context.Context, tenantID string) ([]academics.PeriodSettingItem, error)
	CreatePeriodSetting(ctx context.Context, tenantID string, input academics.CreatePeriodSettingInput) (academics.PeriodSettingItem, error)
	UpdatePeriodSetting(ctx context.Context, tenantID string, periodID string, input academics.UpdatePeriodSettingInput) (academics.PeriodSettingItem, error)
	DeletePeriodSetting(ctx context.Context, tenantID string, periodID string) error
	ListCalendarEvents(ctx context.Context, tenantID string) ([]academics.CalendarEventItem, error)
	CreateCalendarEvent(ctx context.Context, tenantID string, input academics.CreateCalendarEventInput) (academics.CalendarEventItem, error)
	UpdateCalendarEvent(ctx context.Context, tenantID string, eventID string, input academics.UpdateCalendarEventInput) (academics.CalendarEventItem, error)
	DeleteCalendarEvent(ctx context.Context, tenantID string, eventID string) error
}

func New(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(requestctx.CorrelationIDMiddleware)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{deps.AllowedOrigins},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Correlation-Id"},
		ExposedHeaders:   []string{"X-Correlation-Id"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		healthHandler(w, r, deps.Postgres, deps.Valkey)
	})

	r.Route("/api/v1", func(v1 chi.Router) {
		v1.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			healthHandler(w, r, deps.Postgres, deps.Valkey)
		})

		v1.Post("/setup/first-admin", func(w http.ResponseWriter, r *http.Request) {
			cid := requestctx.CorrelationIDFromContext(r.Context())
			if deps.IAM == nil {
				response.Err(w, http.StatusServiceUnavailable, "not_ready", "iam service is not configured", nil, cid)
				return
			}

			var input iam.BootstrapInput
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
				return
			}

			if err := deps.IAM.BootstrapFirstAdmin(r.Context(), input); err != nil {
				if errors.Is(err, iam.ErrAlreadyBootstrapped) {
					response.Err(w, http.StatusConflict, "already_bootstrapped", err.Error(), nil, cid)
					return
				}
				response.Err(w, http.StatusBadRequest, "bootstrap_failed", err.Error(), nil, cid)
				return
			}

			response.OK(w, map[string]string{"status": "created"}, cid)
		})

		v1.Post("/auth/login", func(w http.ResponseWriter, r *http.Request) {
			cid := requestctx.CorrelationIDFromContext(r.Context())
			if deps.IAM == nil {
				response.Err(w, http.StatusServiceUnavailable, "not_ready", "iam service is not configured", nil, cid)
				return
			}

			var input iam.LoginInput
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
				return
			}

			result, err := deps.IAM.Login(r.Context(), input, r.RemoteAddr, r.UserAgent())
			if err != nil {
				if errors.Is(err, iam.ErrUnauthorized) {
					response.Err(w, http.StatusUnauthorized, "unauthorized", "invalid credentials", nil, cid)
					return
				}
				response.Err(w, http.StatusBadRequest, "login_failed", err.Error(), nil, cid)
				return
			}

			response.OK(w, result, cid)
		})

		v1.Group(func(protected chi.Router) {
			protected.Use(auth.Middleware(deps.IAM))

			protected.Get("/auth/me", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				principal, ok := auth.PrincipalFromContext(r.Context())
				if !ok {
					response.Err(w, http.StatusUnauthorized, "unauthorized", "missing auth context", nil, cid)
					return
				}

				me, err := deps.IAM.Me(r.Context(), principal)
				if err != nil {
					response.Err(w, http.StatusInternalServerError, "me_failed", err.Error(), nil, cid)
					return
				}

				response.OK(w, me, cid)
			})

			protected.Post("/auth/logout", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				if err := deps.IAM.Logout(r.Context(), auth.SessionIDFromContext(r.Context())); err != nil {
					response.Err(w, http.StatusInternalServerError, "logout_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, map[string]string{"status": "logged_out"}, cid)
			})

			protected.Post("/auth/logout-all", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				if err := deps.IAM.LogoutAll(r.Context(), auth.TenantIDFromContext(r.Context()), auth.UserIDFromContext(r.Context())); err != nil {
					response.Err(w, http.StatusInternalServerError, "logout_all_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, map[string]string{"status": "all_sessions_revoked"}, cid)
			})

			protected.With(auth.RequirePermission("users.view")).Get("/users", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				users, err := deps.IAM.ListUsers(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusInternalServerError, "users_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, users, cid)
			})

			protected.With(auth.RequirePermission("roles.view")).Get("/users/{user_id}/roles", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				userID := chi.URLParam(r, "user_id")
				roles, err := deps.IAM.ListUserRoles(r.Context(), auth.TenantIDFromContext(r.Context()), userID)
				if err != nil {
					if errors.Is(err, iam.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "user_not_found", "user not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "user_roles_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, roles, cid)
			})

			protected.With(auth.RequirePermission("roles.manage")).Post("/users/{user_id}/roles", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				userID := chi.URLParam(r, "user_id")
				var input iam.SetUserRolesInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}

				err := deps.IAM.SetUserRoles(r.Context(), auth.TenantIDFromContext(r.Context()), userID, input)
				if err != nil {
					if errors.Is(err, iam.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "user_not_found", "user not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "user_roles_set_failed", err.Error(), nil, cid)
					return
				}

				response.OK(w, map[string]string{"status": "updated"}, cid)
			})

			protected.With(auth.RequirePermission("permissions.view")).Get("/permissions", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				permissions, err := deps.IAM.ListPermissions(r.Context())
				if err != nil {
					response.Err(w, http.StatusInternalServerError, "permissions_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, permissions, cid)
			})

			protected.With(auth.RequirePermission("roles.view")).Get("/roles", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				roles, err := deps.IAM.ListRoles(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusInternalServerError, "roles_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, roles, cid)
			})

			protected.With(auth.RequirePermission("roles.manage")).Post("/roles", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input iam.CreateRoleInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}

				role, err := deps.IAM.CreateRole(r.Context(), auth.TenantIDFromContext(r.Context()), input)
				if err != nil {
					if errors.Is(err, iam.ErrConflict) {
						response.Err(w, http.StatusConflict, "role_conflict", "role code already exists", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "role_create_failed", err.Error(), nil, cid)
					return
				}

				response.JSON(w, http.StatusCreated, response.Envelope{Success: true, Data: role, CorrelationID: cid})
			})

			protected.With(auth.RequirePermission("roles.view")).Get("/roles/{role_id}/permissions", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				roleID := chi.URLParam(r, "role_id")
				permissions, err := deps.IAM.ListRolePermissions(r.Context(), auth.TenantIDFromContext(r.Context()), roleID)
				if err != nil {
					if errors.Is(err, iam.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "role_not_found", "role not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusInternalServerError, "role_permissions_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, permissions, cid)
			})

			protected.With(auth.RequirePermission("roles.manage")).Post("/roles/{role_id}/permissions", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				roleID := chi.URLParam(r, "role_id")
				var input iam.SetRolePermissionsInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}

				err := deps.IAM.SetRolePermissions(r.Context(), auth.TenantIDFromContext(r.Context()), roleID, input)
				if err != nil {
					if errors.Is(err, iam.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "role_not_found", "role not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "role_permissions_set_failed", err.Error(), nil, cid)
					return
				}

				response.OK(w, map[string]string{"status": "updated"}, cid)
			})

			protected.With(auth.RequirePermission("campuses.view")).Get("/campuses", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				campuses, err := deps.IAM.ListCampuses(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "campuses_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, campuses, cid)
			})

			protected.With(auth.RequirePermission("campuses.view")).Get("/campuses/{campus_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				campusID := chi.URLParam(r, "campus_id")
				campus, err := deps.IAM.GetCampus(r.Context(), auth.TenantIDFromContext(r.Context()), campusID)
				if err != nil {
					if errors.Is(err, iam.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "campus_not_found", "campus not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "campus_get_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, campus, cid)
			})

			protected.With(auth.RequirePermission("campuses.manage")).Post("/campuses", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input iam.CreateCampusInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}

				campus, err := deps.IAM.CreateCampus(r.Context(), auth.TenantIDFromContext(r.Context()), input)
				if err != nil {
					if errors.Is(err, iam.ErrConflict) {
						response.Err(w, http.StatusConflict, "campus_conflict", "campus code already exists", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "campus_create_failed", err.Error(), nil, cid)
					return
				}

				response.JSON(w, http.StatusCreated, response.Envelope{Success: true, Data: campus, CorrelationID: cid})
			})

			protected.With(auth.RequirePermission("campuses.manage")).Patch("/campuses/{campus_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				campusID := chi.URLParam(r, "campus_id")
				var input iam.UpdateCampusInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}

				campus, err := deps.IAM.UpdateCampus(r.Context(), auth.TenantIDFromContext(r.Context()), campusID, input)
				if err != nil {
					if errors.Is(err, iam.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "campus_not_found", "campus not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "campus_update_failed", err.Error(), nil, cid)
					return
				}

				response.OK(w, campus, cid)
			})

			protected.With(auth.RequirePermission("campuses.view")).Get("/academic-years", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				years, err := deps.IAM.ListAcademicYears(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "academic_years_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, years, cid)
			})

			protected.With(auth.RequirePermission("campuses.manage")).Post("/academic-years", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input iam.CreateAcademicYearInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}

				year, err := deps.IAM.CreateAcademicYear(r.Context(), auth.TenantIDFromContext(r.Context()), input)
				if err != nil {
					if errors.Is(err, iam.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "campus_not_found", "campus not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "academic_year_create_failed", err.Error(), nil, cid)
					return
				}

				response.JSON(w, http.StatusCreated, response.Envelope{Success: true, Data: year, CorrelationID: cid})
			})

			protected.With(auth.RequirePermission("sessions.view")).Get("/sessions", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				sessions, err := deps.IAM.ListSessions(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "sessions_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, sessions, cid)
			})

			protected.With(auth.RequirePermission("sessions.revoke")).Post("/sessions/{session_id}/revoke", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				sessionID := chi.URLParam(r, "session_id")
				err := deps.IAM.RevokeSession(r.Context(), auth.TenantIDFromContext(r.Context()), sessionID)
				if err != nil {
					if errors.Is(err, iam.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "session_not_found", "session not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "session_revoke_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, map[string]string{"status": "revoked"}, cid)
			})

			protected.With(auth.RequirePermission("sync.push")).Post("/sync/outbox/push", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				if deps.Sync == nil {
					response.Err(w, http.StatusServiceUnavailable, "not_ready", "sync service is not configured", nil, cid)
					return
				}

				var input syncsvc.PushOutboxInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}

				if len(input.Events) == 0 {
					response.Err(w, http.StatusBadRequest, "validation_error", "events array is required", nil, cid)
					return
				}

				result, err := deps.Sync.PushOutbox(r.Context(), auth.TenantIDFromContext(r.Context()), auth.UserIDFromContext(r.Context()), input)
				if err != nil {
					response.Err(w, http.StatusBadRequest, "sync_push_failed", err.Error(), nil, cid)
					return
				}

				response.OK(w, result, cid)
			})

			protected.With(auth.RequirePermission("sync.pull")).Get("/sync/changes/pull", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				if deps.Sync == nil {
					response.Err(w, http.StatusServiceUnavailable, "not_ready", "sync service is not configured", nil, cid)
					return
				}

				stream := r.URL.Query().Get("stream")
				cursor := r.URL.Query().Get("cursor")
				limit := 100
				if _, err := fmt.Sscanf(r.URL.Query().Get("limit"), "%d", &limit); err != nil {
					limit = 100
				}

				result, err := deps.Sync.PullChanges(r.Context(), auth.TenantIDFromContext(r.Context()), stream, cursor, limit)
				if err != nil {
					response.Err(w, http.StatusBadRequest, "sync_pull_failed", err.Error(), nil, cid)
					return
				}

				response.OK(w, result, cid)
			})

			protected.With(auth.RequirePermission("sync.conflicts.view")).Get("/sync/conflicts", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				if deps.Sync == nil {
					response.Err(w, http.StatusServiceUnavailable, "not_ready", "sync service is not configured", nil, cid)
					return
				}

				items, err := deps.Sync.ListConflicts(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "sync_conflicts_list_failed", err.Error(), nil, cid)
					return
				}

				response.OK(w, items, cid)
			})

			protected.With(auth.RequirePermission("sync.conflicts.manage")).Post("/sync/conflicts/{conflict_id}/resolve", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				if deps.Sync == nil {
					response.Err(w, http.StatusServiceUnavailable, "not_ready", "sync service is not configured", nil, cid)
					return
				}

				conflictID := chi.URLParam(r, "conflict_id")
				var input struct {
					Resolution string `json:"resolution"`
				}
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}

				err := deps.Sync.ResolveConflict(r.Context(), auth.TenantIDFromContext(r.Context()), conflictID, input.Resolution)
				if err != nil {
					if errors.Is(err, syncsvc.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "sync_conflict_not_found", "conflict not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "sync_conflict_resolve_failed", err.Error(), nil, cid)
					return
				}

				response.OK(w, map[string]string{"status": "resolved"}, cid)
			})

			protected.With(auth.RequirePermission("academics.terms.view")).Get("/academic-terms", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				if deps.Academics == nil {
					response.Err(w, http.StatusServiceUnavailable, "not_ready", "academics service is not configured", nil, cid)
					return
				}
				items, err := deps.Academics.ListAcademicTerms(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "academic_terms_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, items, cid)
			})

			protected.With(auth.RequirePermission("academics.terms.manage")).Post("/academic-terms", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.CreateAcademicTermInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.CreateAcademicTerm(r.Context(), auth.TenantIDFromContext(r.Context()), input)
				if err != nil {
					response.Err(w, http.StatusBadRequest, "academic_term_create_failed", err.Error(), nil, cid)
					return
				}
				response.JSON(w, http.StatusCreated, response.Envelope{Success: true, Data: item, CorrelationID: cid})
			})

			protected.With(auth.RequirePermission("academics.terms.view")).Get("/academic-terms/{term_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				item, err := deps.Academics.GetAcademicTerm(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "term_id"))
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "academic_term_not_found", "academic term not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "academic_term_get_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, item, cid)
			})

			protected.With(auth.RequirePermission("academics.terms.manage")).Patch("/academic-terms/{term_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.UpdateAcademicTermInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.UpdateAcademicTerm(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "term_id"), input)
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "academic_term_not_found", "academic term not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "academic_term_update_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, item, cid)
			})

			protected.With(auth.RequirePermission("academics.terms.manage")).Delete("/academic-terms/{term_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				err := deps.Academics.DeleteAcademicTerm(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "term_id"))
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "academic_term_not_found", "academic term not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "academic_term_delete_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, map[string]string{"status": "deleted"}, cid)
			})

			protected.With(auth.RequirePermission("academics.classes.view")).Get("/classes", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				items, err := deps.Academics.ListClasses(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "classes_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, items, cid)
			})

			protected.With(auth.RequirePermission("academics.classes.manage")).Post("/classes", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.CreateClassInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.CreateClass(r.Context(), auth.TenantIDFromContext(r.Context()), input)
				if err != nil {
					response.Err(w, http.StatusBadRequest, "class_create_failed", err.Error(), nil, cid)
					return
				}
				response.JSON(w, http.StatusCreated, response.Envelope{Success: true, Data: item, CorrelationID: cid})
			})

			protected.With(auth.RequirePermission("academics.classes.view")).Get("/classes/{class_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				item, err := deps.Academics.GetClass(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "class_id"))
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "class_not_found", "class not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "class_get_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, item, cid)
			})

			protected.With(auth.RequirePermission("academics.classes.manage")).Patch("/classes/{class_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.UpdateClassInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.UpdateClass(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "class_id"), input)
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "class_not_found", "class not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "class_update_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, item, cid)
			})

			protected.With(auth.RequirePermission("academics.classes.manage")).Delete("/classes/{class_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				err := deps.Academics.DeleteClass(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "class_id"))
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "class_not_found", "class not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "class_delete_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, map[string]string{"status": "deleted"}, cid)
			})

			protected.With(auth.RequirePermission("academics.classes.view")).Get("/classes/{class_id}/sections", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				items, err := deps.Academics.ListSections(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "class_id"))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "sections_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, items, cid)
			})

			protected.With(auth.RequirePermission("academics.classes.manage")).Post("/classes/{class_id}/sections", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.CreateSectionInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.CreateSection(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "class_id"), input)
				if err != nil {
					response.Err(w, http.StatusBadRequest, "section_create_failed", err.Error(), nil, cid)
					return
				}
				response.JSON(w, http.StatusCreated, response.Envelope{Success: true, Data: item, CorrelationID: cid})
			})

			protected.With(auth.RequirePermission("academics.classes.manage")).Patch("/sections/{section_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.UpdateSectionInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.UpdateSection(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "section_id"), input)
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "section_not_found", "section not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "section_update_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, item, cid)
			})

			protected.With(auth.RequirePermission("academics.classes.manage")).Delete("/sections/{section_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				err := deps.Academics.DeleteSection(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "section_id"))
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "section_not_found", "section not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "section_delete_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, map[string]string{"status": "deleted"}, cid)
			})

			protected.With(auth.RequirePermission("academics.subjects.view")).Get("/subjects", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				items, err := deps.Academics.ListSubjects(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "subjects_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, items, cid)
			})

			protected.With(auth.RequirePermission("academics.subjects.manage")).Post("/subjects", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.CreateSubjectInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.CreateSubject(r.Context(), auth.TenantIDFromContext(r.Context()), input)
				if err != nil {
					response.Err(w, http.StatusBadRequest, "subject_create_failed", err.Error(), nil, cid)
					return
				}
				response.JSON(w, http.StatusCreated, response.Envelope{Success: true, Data: item, CorrelationID: cid})
			})

			protected.With(auth.RequirePermission("academics.subjects.view")).Get("/subjects/{subject_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				item, err := deps.Academics.GetSubject(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "subject_id"))
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "subject_not_found", "subject not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "subject_get_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, item, cid)
			})

			protected.With(auth.RequirePermission("academics.subjects.manage")).Patch("/subjects/{subject_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.UpdateSubjectInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.UpdateSubject(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "subject_id"), input)
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "subject_not_found", "subject not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "subject_update_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, item, cid)
			})

			protected.With(auth.RequirePermission("academics.subjects.manage")).Delete("/subjects/{subject_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				err := deps.Academics.DeleteSubject(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "subject_id"))
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "subject_not_found", "subject not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "subject_delete_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, map[string]string{"status": "deleted"}, cid)
			})

			protected.With(auth.RequirePermission("academics.subjects.view")).Get("/classes/{class_id}/subjects", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				items, err := deps.Academics.ListClassSubjects(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "class_id"))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "class_subjects_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, items, cid)
			})

			protected.With(auth.RequirePermission("academics.subjects.manage")).Post("/classes/{class_id}/subjects", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.SetClassSubjectsInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				err := deps.Academics.SetClassSubjects(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "class_id"), input)
				if err != nil {
					response.Err(w, http.StatusBadRequest, "class_subjects_set_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, map[string]string{"status": "updated"}, cid)
			})

			protected.With(auth.RequirePermission("academics.teachers.view")).Get("/teacher-assignments", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				items, err := deps.Academics.ListTeacherAssignments(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "teacher_assignments_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, items, cid)
			})

			protected.With(auth.RequirePermission("academics.teachers.manage")).Post("/teacher-assignments", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.AssignTeacherInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.AssignTeacher(r.Context(), auth.TenantIDFromContext(r.Context()), input)
				if err != nil {
					response.Err(w, http.StatusBadRequest, "teacher_assignment_create_failed", err.Error(), nil, cid)
					return
				}
				response.JSON(w, http.StatusCreated, response.Envelope{Success: true, Data: item, CorrelationID: cid})
			})

			protected.With(auth.RequirePermission("academics.teachers.manage")).Delete("/teacher-assignments/{assignment_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				err := deps.Academics.DeleteTeacherAssignment(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "assignment_id"))
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "teacher_assignment_not_found", "teacher assignment not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "teacher_assignment_delete_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, map[string]string{"status": "deleted"}, cid)
			})

			protected.With(auth.RequirePermission("academics.rooms.view")).Get("/rooms", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				items, err := deps.Academics.ListRooms(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "rooms_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, items, cid)
			})

			protected.With(auth.RequirePermission("academics.rooms.manage")).Post("/rooms", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.CreateRoomInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.CreateRoom(r.Context(), auth.TenantIDFromContext(r.Context()), input)
				if err != nil {
					response.Err(w, http.StatusBadRequest, "room_create_failed", err.Error(), nil, cid)
					return
				}
				response.JSON(w, http.StatusCreated, response.Envelope{Success: true, Data: item, CorrelationID: cid})
			})

			protected.With(auth.RequirePermission("academics.rooms.manage")).Patch("/rooms/{room_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.UpdateRoomInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.UpdateRoom(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "room_id"), input)
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "room_not_found", "room not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "room_update_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, item, cid)
			})

			protected.With(auth.RequirePermission("academics.rooms.manage")).Delete("/rooms/{room_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				err := deps.Academics.DeleteRoom(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "room_id"))
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "room_not_found", "room not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "room_delete_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, map[string]string{"status": "deleted"}, cid)
			})

			protected.With(auth.RequirePermission("academics.periods.view")).Get("/period-settings", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				items, err := deps.Academics.ListPeriodSettings(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "period_settings_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, items, cid)
			})

			protected.With(auth.RequirePermission("academics.periods.manage")).Post("/period-settings", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.CreatePeriodSettingInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.CreatePeriodSetting(r.Context(), auth.TenantIDFromContext(r.Context()), input)
				if err != nil {
					response.Err(w, http.StatusBadRequest, "period_setting_create_failed", err.Error(), nil, cid)
					return
				}
				response.JSON(w, http.StatusCreated, response.Envelope{Success: true, Data: item, CorrelationID: cid})
			})

			protected.With(auth.RequirePermission("academics.periods.manage")).Patch("/period-settings/{period_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.UpdatePeriodSettingInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.UpdatePeriodSetting(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "period_id"), input)
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "period_setting_not_found", "period setting not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "period_setting_update_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, item, cid)
			})

			protected.With(auth.RequirePermission("academics.periods.manage")).Delete("/period-settings/{period_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				err := deps.Academics.DeletePeriodSetting(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "period_id"))
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "period_setting_not_found", "period setting not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "period_setting_delete_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, map[string]string{"status": "deleted"}, cid)
			})

			protected.With(auth.RequirePermission("academics.calendar.view")).Get("/academic-calendar", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				items, err := deps.Academics.ListCalendarEvents(r.Context(), auth.TenantIDFromContext(r.Context()))
				if err != nil {
					response.Err(w, http.StatusBadRequest, "academic_calendar_list_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, items, cid)
			})

			protected.With(auth.RequirePermission("academics.calendar.manage")).Post("/academic-calendar", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.CreateCalendarEventInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.CreateCalendarEvent(r.Context(), auth.TenantIDFromContext(r.Context()), input)
				if err != nil {
					response.Err(w, http.StatusBadRequest, "academic_calendar_create_failed", err.Error(), nil, cid)
					return
				}
				response.JSON(w, http.StatusCreated, response.Envelope{Success: true, Data: item, CorrelationID: cid})
			})

			protected.With(auth.RequirePermission("academics.calendar.manage")).Patch("/academic-calendar/{event_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				var input academics.UpdateCalendarEventInput
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					response.Err(w, http.StatusBadRequest, "validation_error", "invalid JSON payload", nil, cid)
					return
				}
				item, err := deps.Academics.UpdateCalendarEvent(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "event_id"), input)
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "academic_calendar_event_not_found", "calendar event not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "academic_calendar_update_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, item, cid)
			})

			protected.With(auth.RequirePermission("academics.calendar.manage")).Delete("/academic-calendar/{event_id}", func(w http.ResponseWriter, r *http.Request) {
				cid := requestctx.CorrelationIDFromContext(r.Context())
				err := deps.Academics.DeleteCalendarEvent(r.Context(), auth.TenantIDFromContext(r.Context()), chi.URLParam(r, "event_id"))
				if err != nil {
					if errors.Is(err, academics.ErrNotFound) {
						response.Err(w, http.StatusNotFound, "academic_calendar_event_not_found", "calendar event not found in tenant scope", nil, cid)
						return
					}
					response.Err(w, http.StatusBadRequest, "academic_calendar_delete_failed", err.Error(), nil, cid)
					return
				}
				response.OK(w, map[string]string{"status": "deleted"}, cid)
			})
		})
	})

	return requestLogMiddleware(deps.Logger)(r)
}

func healthHandler(w http.ResponseWriter, r *http.Request, pg Pinger, cache Pinger) {
	cid := requestctx.CorrelationIDFromContext(r.Context())

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	pgErr := pg.Ping(ctx)
	cacheErr := cache.Ping(ctx)

	payload := map[string]interface{}{
		"service": "api",
		"status":  "ok",
		"checks": map[string]string{
			"postgres": statusFromError(pgErr),
			"valkey":   statusFromError(cacheErr),
		},
	}

	if pgErr != nil || cacheErr != nil {
		payload["status"] = "degraded"
		response.Err(w, http.StatusServiceUnavailable, "dependency_unavailable", "one or more dependencies are unavailable", payload, cid)
		return
	}

	response.OK(w, payload, cid)
}

func statusFromError(err error) string {
	if err == nil {
		return "up"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	return "down"
}

func requestLogMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)

			logger.Info("http_request",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("remote_addr", r.RemoteAddr),
				slog.Duration("duration", time.Since(start)),
				slog.String("correlation_id", requestctx.CorrelationIDFromContext(r.Context())),
			)
		})
	}
}
