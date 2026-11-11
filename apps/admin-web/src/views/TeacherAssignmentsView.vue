<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Teacher Assignments</h1>
        <p class="subtitle">Assign teachers to class/section/subject combinations.</p>
      </div>
      <button class="btn" type="button" @click="load">Refresh</button>
    </header>

    <section class="card card-soft">
      <form class="grid-2" @submit.prevent="createAssignment">
        <input v-model="form.class_id" class="input" placeholder="Class ID" />
        <input v-model="form.section_id" class="input" placeholder="Section ID (optional)" />
        <input v-model="form.subject_id" class="input" placeholder="Subject ID" />
        <input v-model="form.teacher_user_id" class="input" placeholder="Teacher User ID" />
        <div class="actions">
          <button class="btn btn-primary" type="submit">Assign Teacher</button>
        </div>
      </form>
    </section>

    <section class="card">
      <table class="table">
        <thead><tr><th>Class</th><th>Section</th><th>Subject</th><th>Teacher</th></tr></thead>
        <tbody>
          <tr v-for="a in assignments" :key="a.id">
            <td>{{ a.class_id }}</td>
            <td>{{ a.section_id || '-' }}</td>
            <td>{{ a.subject_id }}</td>
            <td>{{ a.teacher_user_id }}</td>
          </tr>
        </tbody>
      </table>
      <p v-if="error" class="error">{{ error }}</p>
    </section>
  </main>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { apiRequest } from "../services/api";

const assignments = ref<any[]>([]);
const error = ref("");
const form = reactive({ class_id: "", section_id: "", subject_id: "", teacher_user_id: "" });

async function load(): Promise<void> {
  try {
    assignments.value = await apiRequest("/api/v1/teacher-assignments");
  } catch (e) {
    error.value = (e as Error).message;
  }
}

async function createAssignment(): Promise<void> {
  try {
    await apiRequest("/api/v1/teacher-assignments", { method: "POST", body: JSON.stringify(form) });
    await load();
  } catch (e) {
    error.value = (e as Error).message;
  }
}

onMounted(load);
</script>

<style scoped></style>
