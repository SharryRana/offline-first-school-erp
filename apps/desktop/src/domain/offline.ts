export type SyncEventStatus = "pending" | "synced" | "failed";

export interface LocalStudent {
  id: string;
  admission_no: string;
  full_name: string;
  grade_section: string;
  created_at: string;
  updated_at: string;
}

export interface OutboxEvent {
  event_id: string;
  entity_type: string;
  entity_id: string;
  operation: "create" | "update" | "delete";
  base_version: number;
  new_version: number;
  payload: Record<string, unknown>;
  created_at: string;
  attempts: number;
  status: SyncEventStatus;
  last_error: string;
  synced_at: string | null;
}

export interface SyncCheckpoint {
  stream: string;
  cursor: string;
  updated_at: string;
}

export interface SyncConflict {
  conflict_id: string;
  entity_type: string;
  entity_id: string;
  local_payload: Record<string, unknown>;
  server_payload: Record<string, unknown>;
  reason: string;
  created_at: string;
  resolved_at: string | null;
  resolution: string;
}

export interface SyncRunResult {
  processed: number;
  succeeded: number;
  failed: number;
  blocked: boolean;
  message: string;
  completed_at: string;
}

export interface SyncPushRequest {
  device_id: string;
  events: OutboxEvent[];
}

export interface SyncPushResult {
  accepted_event_ids: string[];
  duplicate_event_ids: string[];
  rejected_event_ids: string[];
}

export interface SyncChangeItem {
  stream: string;
  event_id: string;
  entity_type: string;
  entity_id: string;
  operation: string;
  payload: Record<string, unknown>;
  created_at: string;
}

export interface SyncPullResult {
  stream: string;
  cursor: string;
  changes: SyncChangeItem[];
}
