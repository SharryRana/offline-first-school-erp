<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Session Control</h1>
        <p class="subtitle">View active sessions and revoke compromised logins instantly.</p>
      </div>
      <div class="actions">
        <button class="btn" type="button" @click="load">Refresh</button>
      </div>
    </header>

    <section class="card">
      <table class="table">
        <thead>
          <tr>
            <th>Session ID</th>
            <th>User ID</th>
            <th>Action</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in sessions" :key="s.id">
            <td>{{ s.id }}</td>
            <td>{{ s.user_id }}</td>
            <td>
              <button class="btn btn-danger" type="button" @click="revoke(s.id)">Revoke</button>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-if="error" class="error">{{ error }}</p>
    </section>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";
import { apiRequest } from "../services/api";

const sessions = ref<Array<{ id: string; user_id: string }>>([]);
const error = ref("");

async function load(): Promise<void> {
  error.value = "";
  try {
    sessions.value = await apiRequest("/api/v1/sessions");
  } catch (e) {
    error.value = (e as Error).message;
  }
}

async function revoke(id: string): Promise<void> {
  error.value = "";
  try {
    await apiRequest(`/api/v1/sessions/${id}/revoke`, { method: "POST" });
    await load();
  } catch (e) {
    error.value = (e as Error).message;
  }
}

onMounted(load);
</script>

<style scoped></style>
