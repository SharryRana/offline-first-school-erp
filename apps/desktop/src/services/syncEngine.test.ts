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
    updateOutboxEvents: vi.fn(async (next: OutboxEvent[]) => {
      state.outbox = state.outbox.map((event) => next.find((item) => item.event_id === event.event_id) ?? event);
    }),
    savePulledChanges: vi.fn(async (result: { cursor: string }) => {
      state.checkpoint = result.cursor;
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
    expect(offlineStore.savePulledChanges).toHaveBeenCalled();
    expect(result.succeeded).toBe(1);
    expect(result.failed).toBe(0);
  });

  it("retries a failed inbox save without re-pushing acknowledged events", async () => {
    const state = (offlineStore as unknown as { __state: { outbox: OutboxEvent[]; checkpoint: string } }).__state;
    state.checkpoint = "old";
    state.outbox = [{
      event_id: "evt-3",
      entity_type: "student",
      entity_id: "stu-3",
      operation: "create",
      base_version: 0,
      new_version: 1,
      payload: {},
      created_at: "2026-01-01T00:00:00Z",
      attempts: 0,
      status: "pending",
      last_error: "",
      synced_at: null,
    }];
    vi.mocked(syncApi.pushOutboxEvents).mockResolvedValue({
      accepted_event_ids: ["evt-3"],
      duplicate_event_ids: [],
      rejected_event_ids: [],
    });
    vi.mocked(syncApi.pullChanges).mockResolvedValue({
      stream: "entity_changes",
      cursor: "new",
      changes: [],
    });
    vi.mocked(syncApi.listConflicts).mockResolvedValue([]);
    vi.mocked(offlineStore.savePulledChanges).mockRejectedValueOnce(new Error("storage full"));

    const first = await runSyncCycle("cloud", "http://localhost:8080", "token");
    expect(first.message).toContain("storage full");
    expect(first.succeeded).toBe(1);
    expect(state.outbox[0].status).toBe("synced");
    expect(state.checkpoint).toBe("old");

    const second = await runSyncCycle("cloud", "http://localhost:8080", "token");
    expect(second.message).toContain("local inbox");
    expect(syncApi.pushOutboxEvents).toHaveBeenCalledTimes(1);
    expect(syncApi.pullChanges).toHaveBeenLastCalledWith("http://localhost:8080", "entity_changes", "old", 100, "token");
    expect(state.checkpoint).toBe("new");
  });
});
