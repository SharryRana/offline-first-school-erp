<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Period Settings</h1>
        <p class="subtitle">Configure daily period slots used by timetable workflows.</p>
      </div>
      <button class="btn" type="button" @click="load">Refresh</button>
    </header>

    <section class="card card-soft">
      <form class="grid-2" @submit.prevent="createPeriod">
        <input v-model="form.campus_id" class="input" placeholder="Campus ID" />
        <input v-model="form.name" class="input" placeholder="Period Name" />
        <input v-model="form.starts_at" class="input" type="time" />
        <input v-model="form.ends_at" class="input" type="time" />
        <input v-model.number="form.sort_order" class="input" type="number" placeholder="Order" />
        <div class="actions"><button class="btn btn-primary" type="submit">Create Period</button></div>
      </form>
    </section>

    <section class="card">
      <table class="table">
        <thead><tr><th>Name</th><th>Starts</th><th>Ends</th><th>Order</th></tr></thead>
        <tbody><tr v-for="p in periods" :key="p.id"><td>{{ p.name }}</td><td>{{ p.starts_at }}</td><td>{{ p.ends_at }}</td><td>{{ p.sort_order }}</td></tr></tbody>
      </table>
      <p v-if="error" class="error">{{ error }}</p>
    </section>
  </main>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { apiRequest } from "../services/api";

const periods = ref<any[]>([]);
const error = ref("");
const form = reactive({ campus_id: "", name: "Period 1", starts_at: "08:00", ends_at: "08:45", sort_order: 1 });

async function load(): Promise<void> {
  try {
    periods.value = await apiRequest("/api/v1/period-settings");
  } catch (e) {
    error.value = (e as Error).message;
  }
}

async function createPeriod(): Promise<void> {
  try {
    await apiRequest("/api/v1/period-settings", { method: "POST", body: JSON.stringify(form) });
    await load();
  } catch (e) {
    error.value = (e as Error).message;
  }
}

onMounted(load);
</script>

<style scoped></style>
