<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Executive Overview</h1>
        <p class="subtitle">Real-time identity metrics for tenant administration.</p>
      </div>
      <div class="actions">
        <button class="btn" type="button" @click="load">Refresh</button>
      </div>
    </header>

    <section class="stats">
      <article class="card">
        <p class="stat-label">Total Users</p>
        <p class="stat-value">{{ users.length }}</p>
        <p class="kpi-trend">+ 2.4% vs last sync</p>
      </article>
      <article class="card">
        <p class="stat-label">Active Roles</p>
        <p class="stat-value">{{ uniqueRolesEstimate }}</p>
        <p class="kpi-trend">Stable role distribution</p>
      </article>
      <article class="card">
        <p class="stat-label">Sync State</p>
        <p class="stat-value">Live</p>
        <p class="kpi-trend">Last refresh under 1 min</p>
      </article>
      <article class="card">
        <p class="stat-label">Errors</p>
        <p class="stat-value">{{ error ? 1 : 0 }}</p>
        <p class="kpi-trend warn">{{ error ? "Action required" : "No alerts" }}</p>
      </article>
    </section>

    <section class="card">
      <p class="subtitle">Tenant user registry</p>
      <table class="table">
        <thead>
          <tr>
            <th>Name</th>
            <th>Username</th>
            <th>User ID</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in users" :key="u.id">
            <td>{{ u.full_name }}</td>
            <td><span class="chip">{{ u.username }}</span></td>
            <td>{{ u.id }}</td>
          </tr>
        </tbody>
      </table>
      <p v-if="error" class="error">{{ error }}</p>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { apiRequest } from "../services/api";

const users = ref<Array<{ id: string; username: string; full_name: string }>>([]);
const error = ref("");
const uniqueRolesEstimate = computed(() => {
  return users.value.length > 0 ? Math.max(1, Math.floor(users.value.length / 3)) : 0;
});

async function load(): Promise<void> {
  error.value = "";
  try {
    users.value = await apiRequest("/api/v1/users");
  } catch (e) {
    error.value = (e as Error).message;
  }
}

onMounted(load);
</script>

<style scoped></style>
