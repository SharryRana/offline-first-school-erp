CREATE TABLE IF NOT EXISTS sync_outbox_events (
  event_id UUID PRIMARY KEY,
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  user_id UUID REFERENCES users(id),
  device_id TEXT NOT NULL,
  entity_type TEXT NOT NULL,
  entity_id TEXT NOT NULL,
  operation TEXT NOT NULL,
  base_version INT NOT NULL DEFAULT 0,
  new_version INT NOT NULL DEFAULT 1,
  payload JSONB NOT NULL,
  event_created_at TIMESTAMPTZ NOT NULL,
  attempts INT NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'pending',
  last_error TEXT NOT NULL DEFAULT '',
  synced_at TIMESTAMPTZ,
  received_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sync_change_feed (
  id BIGSERIAL PRIMARY KEY,
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  stream TEXT NOT NULL DEFAULT 'entity_changes',
  event_id UUID NOT NULL,
  entity_type TEXT NOT NULL,
  entity_id TEXT NOT NULL,
  operation TEXT NOT NULL,
  payload JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, stream, event_id)
);

CREATE TABLE IF NOT EXISTS sync_conflicts (
  conflict_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  entity_type TEXT NOT NULL,
  entity_id TEXT NOT NULL,
  local_payload JSONB NOT NULL,
  server_payload JSONB NOT NULL,
  reason TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  resolved_at TIMESTAMPTZ,
  resolution TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_sync_outbox_tenant_status ON sync_outbox_events (tenant_id, status, event_created_at DESC);
CREATE INDEX IF NOT EXISTS idx_sync_feed_tenant_stream_created ON sync_change_feed (tenant_id, stream, created_at ASC);
CREATE INDEX IF NOT EXISTS idx_sync_conflicts_tenant_open ON sync_conflicts (tenant_id, resolved_at, created_at DESC);

INSERT INTO permissions (code, module, description)
VALUES
  ('sync.push', 'sync', 'Push desktop outbox events to server'),
  ('sync.pull', 'sync', 'Pull incremental change feed from server'),
  ('sync.conflicts.view', 'sync', 'View unresolved synchronization conflicts'),
  ('sync.conflicts.manage', 'sync', 'Resolve synchronization conflicts')
ON CONFLICT (code) DO NOTHING;
