<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Terms and Semesters</h1>
        <p class="subtitle">Manage academic terms per campus and academic year.</p>
      </div>
      <button class="btn" type="button" @click="load">Refresh</button>
    </header>

    <section class="card card-soft">
      <form class="grid-2" @submit.prevent="createTerm">
        <input v-model="form.campus_id" class="input" placeholder="Campus ID" />
        <input v-model="form.academic_year_id" class="input" placeholder="Academic Year ID" />
        <input v-model="form.name" class="input" placeholder="Term Name" />
        <input v-model="form.code" class="input" placeholder="Code (T1)" />
        <input v-model="form.starts_on" class="input" type="date" />
        <input v-model="form.ends_on" class="input" type="date" />
        <div class="actions">
          <button class="btn btn-primary" type="submit">Create Term</button>
        </div>
      </form>
    </section>

    <section class="card">
      <table class="table">
        <thead><tr><th>Name</th><th>Code</th><th>Dates</th></tr></thead>
        <tbody>
          <tr v-for="t in terms" :key="t.id"><td>{{ t.name }}</td><td>{{ t.code }}</td><td>{{ t.starts_on }} - {{ t.ends_on }}</td></tr>
        </tbody>
      </table>
      <p v-if="error" class="error">{{ error }}</p>
    </section>
  </main>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { apiRequest } from "../services/api";

const terms = ref<any[]>([]);
const error = ref("");
const form = reactive({
  campus_id: "",
  academic_year_id: "",
  name: "Term 1",
  code: "T1",
  starts_on: "2026-04-01",
  ends_on: "2026-08-31",
});

async function load(): Promise<void> {
  error.value = "";
  try {
    terms.value = await apiRequest("/api/v1/academic-terms");
  } catch (e) {
    error.value = (e as Error).message;
  }
}

async function createTerm(): Promise<void> {
  error.value = "";
  try {
    await apiRequest("/api/v1/academic-terms", { method: "POST", body: JSON.stringify(form) });
    await load();
  } catch (e) {
    error.value = (e as Error).message;
  }
}

onMounted(load);
</script>

<style scoped></style>
