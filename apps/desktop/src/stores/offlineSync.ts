import { defineStore } from "pinia";
import type { LocalStudent, OutboxEvent, SyncCheckpoint, SyncConflict, SyncRunResult } from "../domain/offline";
import {
  clearOfflineStore,
  createStudent,
  enqueueOutboxEvent,
  initializeOfflineStore,
  listCheckpoints,
  listConflicts,
  markConflictResolved,
  listOutboxEvents,
  listStudents,
} from "../services/offlineStore";
import { runSyncCycle } from "../services/syncEngine";
import { resolveConflict } from "../services/syncApi";

function createDemoAdmissionNo(size: number): string {
  return `ADM-${String(size + 1).padStart(4, "0")}`;
}

export const useOfflineSyncStore = defineStore("offlineSync", {
  state: () => ({
    mode: (import.meta.env.VITE_DEPLOYMENT_MODE as string | undefined) ?? "standalone",
    apiBaseUrl: (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? "http://localhost:8080",
    syncAccessToken: (import.meta.env.VITE_SYNC_ACCESS_TOKEN as string | undefined) ?? "",
    students: [] as LocalStudent[],
    outbox: [] as OutboxEvent[],
    checkpoints: [] as SyncCheckpoint[],
    conflicts: [] as SyncConflict[],
    lastRun: null as SyncRunResult | null,
  }),
  getters: {
    pendingCount: (state) => state.outbox.filter((item) => item.status !== "synced").length,
  },
  actions: {
    async init(): Promise<void> {
      await initializeOfflineStore();
      await this.refresh();
    },
    async refresh(): Promise<void> {
      this.students = await listStudents();
      this.outbox = await listOutboxEvents();
      this.checkpoints = await listCheckpoints();
      this.conflicts = await listConflicts();
    },
    async addDemoStudent(): Promise<void> {
      await createStudent({
        admission_no: createDemoAdmissionNo(this.students.length),
        full_name: `Student ${this.students.length + 1}`,
        grade_section: `Grade ${((this.students.length % 8) + 1).toString()}-A`,
      });
      await this.refresh();
    },
    async queueHeartbeat(): Promise<void> {
      await enqueueOutboxEvent({
        entity_type: "device",
        entity_id: `device-${this.mode}`,
        operation: "update",
        payload: {
          state: "heartbeat",
          mode: this.mode,
          created_at: new Date().toISOString(),
        },
      });
      await this.refresh();
    },
    async runSync(): Promise<void> {
      this.lastRun = await runSyncCycle(this.mode, this.apiBaseUrl, this.syncAccessToken);
      await this.refresh();
    },
    async resolveConflictAction(conflictID: string, resolution: string): Promise<void> {
      if (this.syncAccessToken) {
        await resolveConflict(this.apiBaseUrl, conflictID, resolution, this.syncAccessToken);
      }
      await markConflictResolved(conflictID, resolution);
      await this.refresh();
    },
    async resetAll(): Promise<void> {
      await clearOfflineStore();
      this.lastRun = null;
      await this.refresh();
    },
  },
});
