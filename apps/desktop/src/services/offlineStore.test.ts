import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { beforeEach, describe, expect, it, vi } from "vitest";

import type { SyncPullResult } from "../domain/offline";

vi.mock("sql.js", async (importOriginal) => {
  const actual = await importOriginal<typeof import("sql.js")>();
  const require = createRequire(import.meta.url);
  const wasmBinary = Uint8Array.from(readFileSync(require.resolve("sql.js/dist/sql-wasm.wasm"))).buffer;
  return { default: () => actual.default({ wasmBinary }) };
});

const batch: SyncPullResult = {
  stream: "entity_changes",
  cursor: "new-cursor",
  changes: [{
    stream: "entity_changes",
    event_id: "event-1",
    entity_type: "student",
    entity_id: "student-1",
    operation: "create",
    payload: { full_name: "Student" },
    created_at: "2026-01-01T00:00:00Z",
  }],
};

describe("pulled change persistence", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
    vi.resetModules();
    localStorage.clear();
  });

  it.each([1, 2])("keeps the previous cursor when persistence step %i fails, then retries safely", async (failedWrite) => {
    let store = await import("./offlineStore");
    await store.initializeOfflineStore();
    await store.savePulledChanges({ stream: "entity_changes", cursor: "old-cursor", changes: [] });

    const originalSetItem = Storage.prototype.setItem;
    let writes = 0;
    const storageSpy = vi.spyOn(Storage.prototype, "setItem").mockImplementation(function (this: Storage, key, value) {
      writes += 1;
      if (writes === failedWrite) {
        throw new Error("storage full");
      }
      return originalSetItem.call(this, key, value);
    });

    await expect(store.savePulledChanges(batch)).rejects.toThrow("storage full");
    expect(await store.getCheckpointCursor("entity_changes")).toBe("old-cursor");
    storageSpy.mockRestore();

    vi.resetModules();
    store = await import("./offlineStore");
    expect(await store.getCheckpointCursor("entity_changes")).toBe("old-cursor");
    expect(await store.listPulledChanges()).toHaveLength(failedWrite === 1 ? 0 : 1);

    await store.savePulledChanges(batch);
    await store.savePulledChanges(batch);
    vi.resetModules();
    store = await import("./offlineStore");
    expect(await store.getCheckpointCursor("entity_changes")).toBe("new-cursor");
    expect(await store.listPulledChanges()).toEqual(batch.changes);
  });

  it("does not advance the cursor for a malformed batch", async () => {
    const store = await import("./offlineStore");
    await store.savePulledChanges({ stream: "entity_changes", cursor: "old-cursor", changes: [] });

    await expect(store.savePulledChanges({
      ...batch,
      changes: [{ ...batch.changes[0], stream: "other-stream" }],
    })).rejects.toThrow("Invalid sync change");

    expect(await store.getCheckpointCursor("entity_changes")).toBe("old-cursor");
    expect(await store.listPulledChanges()).toEqual([]);
  });

  it("keeps events queued while a sync is in progress", async () => {
    const store = await import("./offlineStore");
    const first = await store.enqueueOutboxEvent({ entity_type: "device", entity_id: "1", operation: "update", payload: {} });
    const second = await store.enqueueOutboxEvent({ entity_type: "device", entity_id: "2", operation: "update", payload: {} });

    await store.updateOutboxEvents([{ ...first, status: "synced", attempts: 1 }]);

    const events = await store.listOutboxEvents();
    expect(events.find((event) => event.event_id === first.event_id)?.status).toBe("synced");
    expect(events.find((event) => event.event_id === second.event_id)?.status).toBe("pending");
  });

  it("removes inbox changes when local data is reset", async () => {
    const store = await import("./offlineStore");
    await store.savePulledChanges(batch);
    await store.clearOfflineStore();
    expect(await store.listPulledChanges()).toEqual([]);
    expect(await store.getCheckpointCursor("entity_changes")).toBe("");
  });

  it("does not overwrite a corrupt saved database", async () => {
    localStorage.setItem("desktop.phase2.sqlite", "invalid");
    const store = await import("./offlineStore");

    await expect(store.initializeOfflineStore()).rejects.toThrow("saved local database is invalid");
    expect(localStorage.getItem("desktop.phase2.sqlite")).toBe("invalid");
  });
});
