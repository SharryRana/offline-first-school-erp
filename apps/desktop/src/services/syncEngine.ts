import type { OutboxEvent, SyncRunResult } from "../domain/offline";
import { getCheckpointCursor, listOutboxEvents, markCheckpoint, replaceOutboxEvents, upsertConflicts } from "./offlineStore";
import { listConflicts, pullChanges, pushOutboxEvents } from "./syncApi";

function nowIso(): string {
  return new Date().toISOString();
}

export async function runSyncCycle(mode: string, apiBaseUrl: string, accessToken: string): Promise<SyncRunResult> {
  const events = await listOutboxEvents();
  const pending = events.filter((event) => event.status === "pending" || event.status === "failed");

  if (pending.length === 0 && mode === "standalone") {
    return {
      processed: 0,
      succeeded: 0,
      failed: 0,
      blocked: true,
      message: "Standalone mode active. No upstream sync target configured.",
      completed_at: nowIso(),
    };
  }

  if (pending.length === 0) {
    return {
      processed: 0,
      succeeded: 0,
      failed: 0,
      blocked: false,
      message: "No outbox events pending.",
      completed_at: nowIso(),
    };
  }

  if (mode === "standalone") {
    const blocked = pending.map((event) => ({
      ...event,
      attempts: event.attempts + 1,
      status: "failed" as const,
      last_error: "Standalone mode: upstream sync target unavailable.",
    }));

    const merged = mergeEvents(events, blocked);
    await replaceOutboxEvents(merged);

    return {
      processed: blocked.length,
      succeeded: 0,
      failed: blocked.length,
      blocked: true,
      message: "Sync blocked in standalone mode. Events remain in outbox for future export.",
      completed_at: nowIso(),
    };
  }

  if (!accessToken) {
    const failed = pending.map((event) => ({
      ...event,
      attempts: event.attempts + 1,
      status: "failed" as const,
      last_error: "Missing access token for sync endpoint authentication.",
    }));
    await replaceOutboxEvents(mergeEvents(events, failed));
    return {
      processed: failed.length,
      succeeded: 0,
      failed: failed.length,
      blocked: true,
      message: "Sync blocked: login token required for push/pull endpoints.",
      completed_at: nowIso(),
    };
  }

  try {
    const pushResult = await pushOutboxEvents(
      apiBaseUrl,
      {
        device_id: `desktop-${mode}`,
        events: pending,
      },
      accessToken,
    );

    const updated = events.map((event) => {
      if (pushResult.accepted_event_ids.includes(event.event_id) || pushResult.duplicate_event_ids.includes(event.event_id)) {
        return {
          ...event,
          attempts: event.attempts + 1,
          status: "synced" as const,
          last_error: "",
          synced_at: nowIso(),
        };
      }

      if (pushResult.rejected_event_ids.includes(event.event_id)) {
        return {
          ...event,
          attempts: event.attempts + 1,
          status: "failed" as const,
          last_error: "Event rejected by sync push endpoint.",
        };
      }

      return event;
    });

    await replaceOutboxEvents(updated);

    const cursor = await getCheckpointCursor("entity_changes");
    const pullResult = await pullChanges(apiBaseUrl, "entity_changes", cursor, 100, accessToken);
    await markCheckpoint(pullResult.stream, pullResult.cursor);

    const conflicts = await listConflicts(apiBaseUrl, accessToken);
    await upsertConflicts(conflicts);

    return {
      processed: pending.length,
      succeeded: pushResult.accepted_event_ids.length + pushResult.duplicate_event_ids.length,
      failed: pushResult.rejected_event_ids.length,
      blocked: false,
      message: `Sync completed. Pulled ${pullResult.changes.length} change(s) from stream.`,
      completed_at: nowIso(),
    };
  } catch (error) {
    const failed = pending.map((event) => ({
      ...event,
      attempts: event.attempts + 1,
      status: "failed" as const,
      last_error: error instanceof Error ? error.message : "sync request failed",
    }));

    await replaceOutboxEvents(mergeEvents(events, failed));

    return {
      processed: pending.length,
      succeeded: 0,
      failed: pending.length,
      blocked: false,
      message: error instanceof Error ? error.message : "Sync failed",
      completed_at: nowIso(),
    };
  }
}

function mergeEvents(existing: OutboxEvent[], updates: OutboxEvent[]): OutboxEvent[] {
  const map = new Map<string, OutboxEvent>();

  for (const event of existing) {
    map.set(event.event_id, event);
  }

  for (const update of updates) {
    map.set(update.event_id, update);
  }

  return Array.from(map.values()).sort((a, b) => {
    return a.created_at < b.created_at ? 1 : -1;
  });
}
