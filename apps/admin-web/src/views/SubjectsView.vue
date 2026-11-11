<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Subjects and Class Subjects</h1>
        <p class="subtitle">Manage subject catalog and map subjects to classes.</p>
      </div>
      <button class="btn" type="button" @click="load">Refresh</button>
    </header>

    <section class="grid-2">
      <article class="card">
        <h3>Create Subject</h3>
        <form class="page-wrap" @submit.prevent="createSubject">
          <input v-model="subjectForm.campus_id" class="input" placeholder="Campus ID" />
          <input v-model="subjectForm.code" class="input" placeholder="Code" />
          <input v-model="subjectForm.name" class="input" placeholder="Subject Name" />
          <input v-model="subjectForm.subject_type" class="input" placeholder="theory/practical" />
          <button class="btn btn-primary" type="submit">Create Subject</button>
        </form>
      </article>
      <article class="card card-soft">
        <h3>Subject Detail</h3>
        <div class="inline-form">
          <input v-model="subjectDetailId" class="input" placeholder="Subject ID" />
          <button class="btn" type="button" @click="loadSubjectDetail">Load</button>
        </div>
        <p class="subtitle" v-if="subjectDetail">{{ subjectDetail.name }} · max {{ subjectDetail.maximum_marks }}</p>
      </article>
    </section>

    <section class="card">
      <table class="table">
        <thead><tr><th>Code</th><th>Name</th><th>Type</th><th>ID</th></tr></thead>
        <tbody><tr v-for="s in subjects" :key="s.id"><td>{{ s.code }}</td><td>{{ s.name }}</td><td>{{ s.subject_type }}</td><td>{{ s.id }}</td></tr></tbody>
      </table>
    </section>

    <section class="card">
      <h3>Class Subjects</h3>
      <div class="inline-form">
        <input v-model="classSubjectClassId" class="input" placeholder="Class ID" />
        <button class="btn" type="button" @click="loadClassSubjects">Load</button>
      </div>
      <textarea v-model="classSubjectIdsCsv" class="input" rows="3" placeholder="Subject IDs comma-separated"></textarea>
      <div class="actions"><button class="btn btn-primary" type="button" @click="saveClassSubjects">Save Mapping</button></div>
      <p class="subtitle">{{ classSubjects.length }} linked subject(s)</p>
    </section>

    <p v-if="error" class="error">{{ error }}</p>
  </main>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { apiRequest } from "../services/api";

const subjects = ref<any[]>([]);
const classSubjects = ref<any[]>([]);
const subjectDetail = ref<any | null>(null);
const subjectDetailId = ref("");
const classSubjectClassId = ref("");
const classSubjectIdsCsv = ref("");
const error = ref("");

const subjectForm = reactive({ campus_id: "", code: "MATH-101", name: "Mathematics", subject_type: "theory", maximum_marks: 100, pass_marks: 40 });

async function load(): Promise<void> {
  error.value = "";
  try {
    subjects.value = await apiRequest("/api/v1/subjects");
  } catch (e) {
    error.value = (e as Error).message;
  }
}

async function createSubject(): Promise<void> {
  try {
    await apiRequest("/api/v1/subjects", { method: "POST", body: JSON.stringify(subjectForm) });
    await load();
  } catch (e) {
    error.value = (e as Error).message;
  }
}

async function loadSubjectDetail(): Promise<void> {
  if (!subjectDetailId.value) return;
  subjectDetail.value = await apiRequest(`/api/v1/subjects/${subjectDetailId.value}`);
}

async function loadClassSubjects(): Promise<void> {
  if (!classSubjectClassId.value) return;
  classSubjects.value = await apiRequest(`/api/v1/classes/${classSubjectClassId.value}/subjects`);
}

async function saveClassSubjects(): Promise<void> {
  if (!classSubjectClassId.value) return;
  const subject_ids = classSubjectIdsCsv.value.split(",").map((x) => x.trim()).filter(Boolean);
  await apiRequest(`/api/v1/classes/${classSubjectClassId.value}/subjects`, { method: "POST", body: JSON.stringify({ subject_ids }) });
  await loadClassSubjects();
}

onMounted(load);
</script>

<style scoped></style>
