<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Devices and Security</h1>
        <p class="subtitle">Manage trust and terminate all active sessions when needed.</p>
      </div>
    </header>

    <section class="grid-2">
      <article class="card">
        <h3>Security Actions</h3>
        <p class="subtitle">Use this when credentials are suspected to be exposed.</p>
        <div class="actions">
          <button class="btn btn-danger" type="button" @click="logoutAll">Logout All Sessions</button>
        </div>
      </article>

      <article class="card card-soft">
        <h3>Operational Guidance</h3>
        <ul class="guidance">
          <li>Review active sessions from the Sessions page.</li>
          <li>Revoke unknown or stale device sessions immediately.</li>
          <li>Force password reset after broad session revocation.</li>
        </ul>
      </article>
    </section>

    <p v-if="message" class="success">{{ message }}</p>
    <p v-if="error" class="error">{{ error }}</p>
  </main>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { apiRequest } from "../services/api";

const message = ref("");
const error = ref("");

async function logoutAll(): Promise<void> {
  message.value = "";
  error.value = "";
  try {
    await apiRequest("/api/v1/auth/logout-all", { method: "POST" });
    message.value = "All sessions revoked.";
  } catch (e) {
    error.value = (e as Error).message;
  }
}
</script>

<style scoped>
.guidance {
  margin: 0;
  padding-left: 18px;
  color: #334155;
}

h3 {
  margin-top: 0;
}
</style>
