import { beforeEach, describe, expect, it, vi } from "vitest";

import type { OutboxEvent } from "../domain/offline";
import { runSyncCycle } from "./syncEngine";

vi.mock("./offlineStore", () => {
  const state = {
    outbox: [] as OutboxEvent[],
    checkpoint: "",
    conflicts: [] as unknown[],
  };

  return {
    listOutboxEvents: vi.fn(async () => state.outbox),
    replaceOutboxEvents: vi.fn(async (next: OutboxEvent[]) => {
      state.outbox = next;
    }),
    markCheckpoint: vi.fn(async (_stream: string, cursor: string) => {
      state.checkpoint = cursor;
    }),
    getCheckpointCursor: vi.fn(async () => state.checkpoint),
    upsertConflicts: vi.fn(async (items: unknown[]) => {
      state.conflicts = items;
    }),
    __state: state,
  };
});

vi.mock("./syncApi", () => {
  return {
    pushOutboxEvents: vi.fn(),
    pullChanges: vi.fn(),
    listConflicts: vi.fn(),
  };
});

const offlineStore = await import("./offlineStore");
const syncApi = await import("./syncApi");

describe("runSyncCycle", () => {
  beforeEach(() => {
    (offlineStore as unknown as { __state: { outbox: OutboxEvent[]; checkpoint: string } }).__state.outbox = [];
    (offlineStore as unknown as { __state: { outbox: OutboxEvent[]; checkpoint: string } }).__state.checkpoint = "";
    vi.clearAllMocks();
  });

  it("keeps events failed in standalone mode", async () => {
    const event: OutboxEvent = {
      event_id: "evt-1",
      entity_type: "student",
      entity_id: "stu-1",
      operation: "create",
      base_version: 0,
      new_version: 1,
      payload: { id: "stu-1" },
      created_at: new Date().toISOString(),
      attempts: 0,
      status: "pending",
      last_error: "",
      synced_at: null,
    };
    (offlineStore as unknown as { __state: { outbox: OutboxEvent[] } }).__state.outbox = [event];

    const result = await runSyncCycle("standalone", "http://localhost:8080", "");

    expect(result.blocked).toBe(true);
    expect(result.failed).toBe(1);
  });

  it("pushes and pulls when token provided", async () => {
    const event: OutboxEvent = {
      event_id: "evt-2",
      entity_type: "student",
      entity_id: "stu-2",
      operation: "create",
      base_version: 0,
      new_version: 1,
      payload: { id: "stu-2" },
      created_at: new Date().toISOString(),
      attempts: 0,
      status: "pending",
      last_error: "",
      synced_at: null,
    };
    (offlineStore as unknown as { __state: { outbox: OutboxEvent[] } }).__state.outbox = [event];

    vi.mocked(syncApi.pushOutboxEvents).mockResolvedValue({
      accepted_event_ids: ["evt-2"],
      duplicate_event_ids: [],
      rejected_event_ids: [],
    });
    vi.mocked(syncApi.pullChanges).mockResolvedValue({
      stream: "entity_changes",
      cursor: new Date().toISOString(),
      changes: [],
    });
    vi.mocked(syncApi.listConflicts).mockResolvedValue([]);

    const result = await runSyncCycle("cloud", "http://localhost:8080", "token-1");

    expect(syncApi.pushOutboxEvents).toHaveBeenCalled();
    expect(syncApi.pullChanges).toHaveBeenCalled();
    expect(result.succeeded).toBe(1);
    expect(result.failed).toBe(0);
  });
});
