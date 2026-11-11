<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Permission Matrix</h1>
        <p class="subtitle">Inspect all permission codes grouped by module.</p>
      </div>
      <div class="actions">
        <button class="btn" type="button" @click="load">Refresh</button>
      </div>
    </header>

    <section class="card">
      <table class="table">
        <thead>
          <tr>
            <th>Module</th>
            <th>Code</th>
            <th>Description</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in permissions" :key="p.id">
            <td><span class="chip">{{ p.module }}</span></td>
            <td>{{ p.code }}</td>
            <td>{{ p.description }}</td>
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

const permissions = ref<Array<{ id: string; module: string; code: string; description: string }>>([]);
const error = ref("");

async function load(): Promise<void> {
  error.value = "";
  try {
    permissions.value = await apiRequest("/api/v1/permissions");
  } catch (e) {
    error.value = (e as Error).message;
  }
}

onMounted(load);
</script>

<style scoped></style>
