<template>
  <div class="desktop-shell">
    <aside class="left-rail">
      <div class="brand">
        <div class="brand-dot"></div>
        <div>
          <h1>EduCore Desktop</h1>
          <p>Offline-first workspace</p>
        </div>
      </div>
      <button class="primary-btn" type="button">+ New Workspace</button>
      <nav>
        <a href="#">Dashboard</a>
        <a href="#">Attendance</a>
        <a href="#">Academics</a>
        <a href="#">Finance</a>
        <a href="#">Sync Center</a>
        <a href="#">Settings</a>
      </nav>
    </aside>

    <main class="main-stage">
      <header class="stage-head">
        <h2>Desktop Control Center</h2>
        <button class="ghost-btn" type="button" @click="store.runSync">Sync Now</button>
      </header>

      <section class="cards">
        <article class="card">
          <p class="label">Mode</p>
          <p class="value">{{ store.mode }}</p>
        </article>
        <article class="card">
          <p class="label">API Endpoint</p>
          <p class="value small">{{ store.apiBaseUrl }}</p>
        </article>
        <article class="card">
          <p class="label">Pending Outbox</p>
          <p class="value">{{ store.pendingCount }}</p>
        </article>
      </section>

      <section class="panel actions-panel">
        <h3>Offline Workflow</h3>
        <div class="action-row">
          <button class="primary-btn" type="button" @click="store.addDemoStudent">Add Demo Student</button>
          <button class="ghost-btn" type="button" @click="store.queueHeartbeat">Queue Heartbeat Event</button>
          <button class="ghost-btn" type="button" @click="store.runSync">Run Dry Sync</button>
          <button class="ghost-btn danger" type="button" @click="store.resetAll">Reset Local Data</button>
        </div>
        <p v-if="store.lastRun" class="muted">
          Last run: {{ store.lastRun.message }} (processed {{ store.lastRun.processed }}, success {{ store.lastRun.succeeded }}, failed {{ store.lastRun.failed }})
        </p>
      </section>

      <section class="table-grid">
        <article class="panel">
          <h3>Local Students</h3>
          <table class="table">
            <thead>
              <tr>
                <th>Admission</th>
                <th>Name</th>
                <th>Grade</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="student in store.students" :key="student.id">
                <td>{{ student.admission_no }}</td>
                <td>{{ student.full_name }}</td>
                <td>{{ student.grade_section }}</td>
              </tr>
              <tr v-if="store.students.length === 0">
                <td colspan="3" class="muted">No local students yet.</td>
              </tr>
            </tbody>
          </table>
        </article>

        <article class="panel">
          <h3>Outbox Events</h3>
          <table class="table">
            <thead>
              <tr>
                <th>Entity</th>
                <th>Operation</th>
                <th>Status</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="event in store.outbox" :key="event.event_id">
                <td>{{ event.entity_type }}</td>
                <td>{{ event.operation }}</td>
                <td>
                  <span :class="['pill', event.status]">{{ event.status }}</span>
                </td>
              </tr>
              <tr v-if="store.outbox.length === 0">
                <td colspan="3" class="muted">Outbox is empty.</td>
              </tr>
            </tbody>
          </table>
        </article>
      </section>

      <section class="table-grid">
        <article class="panel">
          <h3>Sync Checkpoints</h3>
          <table class="table">
            <thead>
              <tr>
                <th>Stream</th>
                <th>Cursor</th>
                <th>Updated</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="checkpoint in store.checkpoints" :key="checkpoint.stream">
                <td>{{ checkpoint.stream }}</td>
                <td>{{ checkpoint.cursor }}</td>
                <td>{{ checkpoint.updated_at }}</td>
              </tr>
              <tr v-if="store.checkpoints.length === 0">
                <td colspan="3" class="muted">No checkpoints yet.</td>
              </tr>
            </tbody>
          </table>
        </article>

        <article class="panel">
          <h3>Conflict Center</h3>
          <table class="table">
            <thead>
              <tr>
                <th>Entity</th>
                <th>Reason</th>
                <th>Status</th>
                <th>Action</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="conflict in store.conflicts" :key="conflict.conflict_id">
                <td>{{ conflict.entity_type }} / {{ conflict.entity_id }}</td>
                <td>{{ conflict.reason }}</td>
                <td>{{ conflict.resolved_at ? "resolved" : "open" }}</td>
                <td>
                  <button
                    v-if="!conflict.resolved_at"
                    class="ghost-btn"
                    type="button"
                    @click="store.resolveConflictAction(conflict.conflict_id, 'manual_keep_local')"
                  >
                    Resolve
                  </button>
                </td>
              </tr>
              <tr v-if="store.conflicts.length === 0">
                <td colspan="4" class="muted">No conflicts reported.</td>
              </tr>
            </tbody>
          </table>
        </article>
      </section>

      <section class="panel">
        <h3>Phase 2 Kickoff</h3>
        <p class="muted">SQLite-backed local-first writes, outbox push/pull scaffolding, checkpoints, and conflict workflow are active.</p>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from "vue";
import { useOfflineSyncStore } from "./stores/offlineSync";

const store = useOfflineSyncStore();

onMounted(() => {
  void store.init();
});
</script>

<style scoped>
.desktop-shell {
  min-height: 100vh;
  display: grid;
  grid-template-columns: 250px 1fr;
  font-family: Manrope, "Segoe UI", Arial, sans-serif;
  background: radial-gradient(circle at 20% -20%, #ffffff 0%, #f2f6fd 42%, #eaf0fa 100%);
  color: #0f172a;
}

.left-rail {
  border-right: 1px solid #d6e1f2;
  background: #f8fbff;
  padding: 16px;
  display: grid;
  gap: 14px;
  align-content: start;
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
}

.brand-dot {
  width: 14px;
  height: 14px;
  border-radius: 999px;
  background: #2f6fd6;
  box-shadow: 0 0 0 4px rgba(47, 111, 214, 0.15);
}

.brand h1 {
  margin: 0;
  font-size: 1.05rem;
}

.brand p {
  margin: 3px 0 0;
  color: #64748b;
  font-size: 0.82rem;
}

.primary-btn {
  border: 0;
  border-radius: 10px;
  background: linear-gradient(135deg, #123f7d, #235ab2);
  color: #ffffff;
  font-weight: 700;
  padding: 10px;
  cursor: pointer;
}

.danger {
  color: #b42318;
  border-color: #f2c4c4;
  background: #fff6f6;
}

nav {
  display: grid;
  gap: 6px;
}

nav a {
  color: #0f172a;
  text-decoration: none;
  padding: 9px 10px;
  border-radius: 8px;
  font-weight: 700;
  font-size: 0.92rem;
}

nav a:first-child {
  background: #e8f0fb;
  color: #123f7d;
}

.main-stage {
  padding: 18px;
  display: grid;
  align-content: start;
  gap: 14px;
}

.stage-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid #d6e1f2;
  padding-bottom: 10px;
}

.stage-head h2 {
  margin: 0;
}

.ghost-btn {
  border: 1px solid #c7d5ec;
  border-radius: 9px;
  background: #ffffff;
  padding: 8px 11px;
  font-weight: 700;
  cursor: pointer;
}

.cards {
  display: grid;
  grid-template-columns: repeat(3, minmax(160px, 1fr));
  gap: 12px;
}

.card {
  background: #ffffff;
  border: 1px solid #d6e1f2;
  border-radius: 14px;
  box-shadow: 0 10px 24px rgba(17, 24, 39, 0.07);
  padding: 14px;
}

.label {
  margin: 0;
  color: #64748b;
  font-size: 0.78rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.value {
  margin: 8px 0 0;
  color: #123f7d;
  font-weight: 800;
  font-size: 1.2rem;
}

.value.small {
  font-size: 0.9rem;
  word-break: break-all;
}

.panel {
  background: #ffffff;
  border: 1px solid #d6e1f2;
  border-radius: 14px;
  padding: 16px;
}

.panel h3 {
  margin-top: 0;
}

.muted {
  margin: 0;
  color: #64748b;
}

.actions-panel {
  display: grid;
  gap: 10px;
}

.action-row {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.table-grid {
  display: grid;
  gap: 12px;
  grid-template-columns: repeat(2, minmax(280px, 1fr));
}

.table {
  width: 100%;
  border-collapse: collapse;
}

.table th,
.table td {
  border-bottom: 1px solid #d6e1f2;
  padding: 8px;
  text-align: left;
  font-size: 0.9rem;
}

.table th {
  color: #64748b;
  text-transform: uppercase;
  font-size: 0.78rem;
  letter-spacing: 0.04em;
}

.pill {
  display: inline-block;
  border-radius: 999px;
  padding: 3px 8px;
  font-weight: 700;
  font-size: 0.74rem;
}

.pill.pending {
  background: #eef4ff;
  color: #123f7d;
}

.pill.synced {
  background: #e8f9ef;
  color: #1f8a4c;
}

.pill.failed {
  background: #fff2f2;
  color: #b42318;
}

@media (max-width: 900px) {
  .desktop-shell {
    grid-template-columns: 1fr;
  }

  .cards {
    grid-template-columns: 1fr;
  }

  .table-grid {
    grid-template-columns: 1fr;
  }
}
</style>
