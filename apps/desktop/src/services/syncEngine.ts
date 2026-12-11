import type { SyncRunResult } from "../domain/offline";
import { getCheckpointCursor, listOutboxEvents, savePulledChanges, updateOutboxEvents, upsertConflicts } from "./offlineStore";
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

  if (mode === "standalone") {
    const blocked = pending.map((event) => ({
      ...event,
      attempts: event.attempts + 1,
      status: "failed" as const,
      last_error: "Standalone mode: upstream sync target unavailable.",
    }));

    await updateOutboxEvents(blocked);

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
    if (failed.length > 0) {
      await updateOutboxEvents(failed);
    }
    return {
      processed: failed.length,
      succeeded: 0,
      failed: failed.length,
      blocked: true,
      message: "Sync blocked: login token required for push/pull endpoints.",
      completed_at: nowIso(),
    };
  }

  let succeeded = 0;
  let failedCount = 0;
  if (pending.length > 0) {
    try {
      const pushResult = await pushOutboxEvents(
        apiBaseUrl,
        {
          device_id: `desktop-${mode}`,
          events: pending,
        },
        accessToken,
      );

      const updated = pending.map((event) => {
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

        return {
          ...event,
          attempts: event.attempts + 1,
          status: "failed" as const,
          last_error: "Event was not acknowledged by the sync push endpoint.",
        };
      });

      await updateOutboxEvents(updated);
      succeeded = updated.filter((event) => event.status === "synced").length;
      failedCount = updated.filter((event) => event.status === "failed").length;
    } catch (error) {
      const failed = pending.map((event) => ({
        ...event,
        attempts: event.attempts + 1,
        status: "failed" as const,
        last_error: error instanceof Error ? error.message : "sync request failed",
      }));

      await updateOutboxEvents(failed);
      return {
        processed: pending.length,
        succeeded: 0,
        failed: pending.length,
        blocked: false,
        message: error instanceof Error ? error.message : "Sync push failed",
        completed_at: nowIso(),
      };
    }
  }

  try {
    const cursor = await getCheckpointCursor("entity_changes");
    const pullResult = await pullChanges(apiBaseUrl, "entity_changes", cursor, 100, accessToken);
    if (pullResult.stream !== "entity_changes") {
      throw new Error("Sync API returned an unexpected stream.");
    }
    await savePulledChanges(pullResult);

    const conflicts = await listConflicts(apiBaseUrl, accessToken);
    await upsertConflicts(conflicts);

    return {
      processed: pending.length,
      succeeded,
      failed: failedCount,
      blocked: false,
      message: `Sync completed. Saved ${pullResult.changes.length} change(s) to the local inbox.`,
      completed_at: nowIso(),
    };
  } catch (error) {
    return {
      processed: pending.length,
      succeeded,
      failed: failedCount,
      blocked: false,
      message: error instanceof Error ? `Sync pull failed: ${error.message}` : "Sync pull failed",
      completed_at: nowIso(),
    };
  }
}
