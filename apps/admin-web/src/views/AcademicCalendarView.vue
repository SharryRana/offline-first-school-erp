<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Academic Calendar</h1>
        <p class="subtitle">Publish campus-level events, exams, and holidays.</p>
      </div>
      <button class="btn" type="button" @click="load">Refresh</button>
    </header>

    <section class="card card-soft">
      <form class="grid-2" @submit.prevent="createEvent">
        <input v-model="form.campus_id" class="input" placeholder="Campus ID" />
        <input v-model="form.academic_year_id" class="input" placeholder="Academic Year ID (optional)" />
        <input v-model="form.title" class="input" placeholder="Title" />
        <input v-model="form.event_type" class="input" placeholder="holiday/exam/activity" />
        <input v-model="form.starts_on" class="input" type="date" />
        <input v-model="form.ends_on" class="input" type="date" />
        <input v-model="form.notes" class="input" placeholder="Notes" />
        <div class="actions"><button class="btn btn-primary" type="submit">Create Event</button></div>
      </form>
    </section>

    <section class="card">
      <table class="table">
        <thead><tr><th>Title</th><th>Type</th><th>Date Range</th></tr></thead>
        <tbody><tr v-for="e in events" :key="e.id"><td>{{ e.title }}</td><td>{{ e.event_type }}</td><td>{{ e.starts_on }} - {{ e.ends_on }}</td></tr></tbody>
      </table>
      <p v-if="error" class="error">{{ error }}</p>
    </section>
  </main>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { apiRequest } from "../services/api";

const events = ref<any[]>([]);
const error = ref("");
const form = reactive({
  campus_id: "",
  academic_year_id: "",
  title: "Winter Break",
  event_type: "holiday",
  starts_on: "2026-12-20",
  ends_on: "2027-01-05",
  notes: "Campus closed",
});

async function load(): Promise<void> {
  try {
    events.value = await apiRequest("/api/v1/academic-calendar");
  } catch (e) {
    error.value = (e as Error).message;
  }
}

async function createEvent(): Promise<void> {
  try {
    await apiRequest("/api/v1/academic-calendar", { method: "POST", body: JSON.stringify(form) });
    await load();
  } catch (e) {
    error.value = (e as Error).message;
  }
}

onMounted(load);
</script>

<style scoped></style>
