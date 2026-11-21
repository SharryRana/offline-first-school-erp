package syncsvc

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not_found")

type Service struct {
	db *pgxpool.Pool
}

type OutboxEventInput struct {
	EventID     string                 `json:"event_id"`
	EntityType  string                 `json:"entity_type"`
	EntityID    string                 `json:"entity_id"`
	Operation   string                 `json:"operation"`
	BaseVersion int                    `json:"base_version"`
	NewVersion  int                    `json:"new_version"`
	Payload     map[string]interface{} `json:"payload"`
	CreatedAt   string                 `json:"created_at"`
	Attempts    int                    `json:"attempts"`
	Status      string                 `json:"status"`
	LastError   string                 `json:"last_error"`
	SyncedAt    *string                `json:"synced_at"`
}

type PushOutboxInput struct {
	DeviceID string             `json:"device_id"`
	Events   []OutboxEventInput `json:"events"`
}

type PushOutboxResult struct {
	AcceptedEventIDs  []string `json:"accepted_event_ids"`
	DuplicateEventIDs []string `json:"duplicate_event_ids"`
	RejectedEventIDs  []string `json:"rejected_event_ids"`
}

type ChangeItem struct {
	Stream     string                 `json:"stream"`
	EventID    string                 `json:"event_id"`
	EntityType string                 `json:"entity_type"`
	EntityID   string                 `json:"entity_id"`
	Operation  string                 `json:"operation"`
	Payload    map[string]interface{} `json:"payload"`
	CreatedAt  string                 `json:"created_at"`
}

type PullChangeResult struct {
	Stream  string       `json:"stream"`
	Cursor  string       `json:"cursor"`
	Changes []ChangeItem `json:"changes"`
}

type ConflictItem struct {
	ConflictID    string                 `json:"conflict_id"`
	EntityType    string                 `json:"entity_type"`
	EntityID      string                 `json:"entity_id"`
	LocalPayload  map[string]interface{} `json:"local_payload"`
	ServerPayload map[string]interface{} `json:"server_payload"`
	Reason        string                 `json:"reason"`
	CreatedAt     string                 `json:"created_at"`
	ResolvedAt    *string                `json:"resolved_at"`
	Resolution    string                 `json:"resolution"`
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

func (s *Service) PushOutbox(ctx context.Context, tenantID string, userID string, input PushOutboxInput) (PushOutboxResult, error) {
	result := PushOutboxResult{
		AcceptedEventIDs:  []string{},
		DuplicateEventIDs: []string{},
		RejectedEventIDs:  []string{},
	}

	for _, event := range input.Events {
		eventUUID, err := uuid.Parse(event.EventID)
		if err != nil {
			result.RejectedEventIDs = append(result.RejectedEventIDs, event.EventID)
			continue
		}

		createdAt := time.Now().UTC()
		if parsed, err := time.Parse(time.RFC3339, event.CreatedAt); err == nil {
			createdAt = parsed
		}

		payload, err := json.Marshal(event.Payload)
		if err != nil {
			result.RejectedEventIDs = append(result.RejectedEventIDs, event.EventID)
			continue
		}

		tag, err := s.db.Exec(ctx, `
			INSERT INTO sync_outbox_events
			(event_id, tenant_id, user_id, device_id, entity_type, entity_id, operation, base_version, new_version, payload, event_created_at, attempts, status, last_error)
			VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5, $6, $7, $8, $9, $10::jsonb, $11, $12, $13, $14)
			ON CONFLICT (event_id) DO NOTHING
		`, eventUUID, tenantID, userID, input.DeviceID, event.EntityType, event.EntityID, event.Operation, event.BaseVersion, event.NewVersion, string(payload), createdAt, event.Attempts, event.Status, event.LastError)
		if err != nil {
			return PushOutboxResult{}, err
		}

		if tag.RowsAffected() == 0 {
			result.DuplicateEventIDs = append(result.DuplicateEventIDs, event.EventID)
			continue
		}

		if _, err := s.db.Exec(ctx, `
			INSERT INTO sync_change_feed
			(tenant_id, stream, event_id, entity_type, entity_id, operation, payload, created_at)
			VALUES ($1, 'entity_changes', $2, $3, $4, $5, $6::jsonb, NOW())
			ON CONFLICT (tenant_id, stream, event_id) DO NOTHING
		`, tenantID, eventUUID, event.EntityType, event.EntityID, event.Operation, string(payload)); err != nil {
			return PushOutboxResult{}, err
		}

		if simulate, ok := event.Payload["simulate_conflict"].(bool); ok && simulate {
			_, _ = s.db.Exec(ctx, `
				INSERT INTO sync_conflicts (tenant_id, entity_type, entity_id, local_payload, server_payload, reason)
				VALUES ($1, $2, $3, $4::jsonb, $5::jsonb, $6)
			`, tenantID, event.EntityType, event.EntityID, string(payload), string(payload), "Simulated conflict requested by client payload")
		}

		result.AcceptedEventIDs = append(result.AcceptedEventIDs, event.EventID)
	}

	return result, nil
}

func (s *Service) PullChanges(ctx context.Context, tenantID string, stream string, cursor string, limit int) (PullChangeResult, error) {
	if stream == "" {
		stream = "entity_changes"
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}

	cursorTime := time.Unix(0, 0).UTC()
	if cursor != "" {
		if parsed, err := time.Parse(time.RFC3339, cursor); err == nil {
			cursorTime = parsed
		}
	}

	rows, err := s.db.Query(ctx, `
		SELECT stream, event_id::text, entity_type, entity_id, operation, payload, created_at
		FROM sync_change_feed
		WHERE tenant_id = $1
		  AND stream = $2
		  AND created_at > $3
		ORDER BY created_at ASC
		LIMIT $4
	`, tenantID, stream, cursorTime, limit)
	if err != nil {
		return PullChangeResult{}, err
	}
	defer rows.Close()

	result := PullChangeResult{Stream: stream, Cursor: cursor, Changes: []ChangeItem{}}
	for rows.Next() {
		var item ChangeItem
		var payloadRaw []byte
		var createdAt time.Time

		if err := rows.Scan(&item.Stream, &item.EventID, &item.EntityType, &item.EntityID, &item.Operation, &payloadRaw, &createdAt); err != nil {
			return PullChangeResult{}, err
		}

		item.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		if err := json.Unmarshal(payloadRaw, &item.Payload); err != nil {
			item.Payload = map[string]interface{}{}
		}

		result.Cursor = item.CreatedAt
		result.Changes = append(result.Changes, item)
	}

	return result, nil
}

func (s *Service) ListConflicts(ctx context.Context, tenantID string) ([]ConflictItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT conflict_id::text, entity_type, entity_id, local_payload, server_payload, reason, created_at, resolved_at, resolution
		FROM sync_conflicts
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT 200
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []ConflictItem{}
	for rows.Next() {
		var item ConflictItem
		var localRaw []byte
		var serverRaw []byte
		var createdAt time.Time
		var resolvedAt *time.Time

		if err := rows.Scan(&item.ConflictID, &item.EntityType, &item.EntityID, &localRaw, &serverRaw, &item.Reason, &createdAt, &resolvedAt, &item.Resolution); err != nil {
			return nil, err
		}

		item.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		if resolvedAt != nil {
			value := resolvedAt.UTC().Format(time.RFC3339)
			item.ResolvedAt = &value
		}

		if err := json.Unmarshal(localRaw, &item.LocalPayload); err != nil {
			item.LocalPayload = map[string]interface{}{}
		}
		if err := json.Unmarshal(serverRaw, &item.ServerPayload); err != nil {
			item.ServerPayload = map[string]interface{}{}
		}

		items = append(items, item)
	}

	return items, nil
}

func (s *Service) ResolveConflict(ctx context.Context, tenantID string, conflictID string, resolution string) error {
	if resolution == "" {
		resolution = "manual_keep_local"
	}

	tag, err := s.db.Exec(ctx, `
		UPDATE sync_conflicts
		SET resolved_at = NOW(), resolution = $3
		WHERE tenant_id = $1 AND conflict_id = $2::uuid AND resolved_at IS NULL
	`, tenantID, conflictID, resolution)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
