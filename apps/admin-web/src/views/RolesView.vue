<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Role Management</h1>
        <p class="subtitle">Create and review tenant roles for permissions assignment.</p>
      </div>
      <div class="actions">
        <button class="btn" type="button" @click="load">Refresh</button>
      </div>
    </header>

    <section class="card card-soft">
      <form class="inline-form" @submit.prevent="createRole">
        <input v-model="roleName" class="input" placeholder="Role name (e.g. Academic Coordinator)" />
        <button class="btn btn-primary" type="submit">Create Role</button>
      </form>
    </section>

    <section class="card">
      <table class="table">
        <thead>
          <tr>
            <th>Role Name</th>
            <th>Code</th>
            <th>Role ID</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in roles" :key="r.id">
            <td>{{ r.name }}</td>
            <td><span class="chip">{{ r.code }}</span></td>
            <td>{{ r.id }}</td>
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

const roles = ref<Array<{ id: string; name: string; code: string }>>([]);
const roleName = ref("Academic Coordinator");
const error = ref("");

async function load(): Promise<void> {
  error.value = "";
  try {
    roles.value = await apiRequest("/api/v1/roles");
  } catch (e) {
    error.value = (e as Error).message;
  }
}

async function createRole(): Promise<void> {
  error.value = "";
  try {
    await apiRequest("/api/v1/roles", {
      method: "POST",
      body: JSON.stringify({ name: roleName.value }),
    });
    await load();
  } catch (e) {
    error.value = (e as Error).message;
  }
}

onMounted(load);
</script>

<style scoped></style>
