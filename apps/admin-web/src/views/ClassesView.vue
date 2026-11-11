<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Classes and Sections</h1>
        <p class="subtitle">Create classes and manage sections with capacity and class teacher.</p>
      </div>
      <button class="btn" type="button" @click="load">Refresh</button>
    </header>

    <section class="grid-2">
      <article class="card">
        <h3>Create Class</h3>
        <form class="page-wrap" @submit.prevent="createClass">
          <input v-model="classForm.campus_id" class="input" placeholder="Campus ID" />
          <input v-model="classForm.academic_year_id" class="input" placeholder="Academic Year ID" />
          <input v-model="classForm.name" class="input" placeholder="Class Name" />
          <input v-model="classForm.code" class="input" placeholder="Code" />
          <input v-model.number="classForm.level_order" class="input" type="number" placeholder="Order" />
          <button class="btn btn-primary" type="submit">Create Class</button>
        </form>
      </article>
      <article class="card card-soft">
        <h3>Class Detail</h3>
        <div class="inline-form">
          <input v-model="selectedClassId" class="input" placeholder="Class ID" />
          <button class="btn" type="button" @click="loadClassDetail">Load</button>
        </div>
        <p class="subtitle" v-if="selectedClass">{{ selectedClass.name }} ({{ selectedClass.code }})</p>
      </article>
    </section>

    <section class="card">
      <h3>Classes</h3>
      <table class="table">
        <thead><tr><th>Name</th><th>Code</th><th>Order</th><th>ID</th></tr></thead>
        <tbody><tr v-for="c in classes" :key="c.id"><td>{{ c.name }}</td><td>{{ c.code }}</td><td>{{ c.level_order }}</td><td>{{ c.id }}</td></tr></tbody>
      </table>
    </section>

    <section class="card" v-if="selectedClassId">
      <h3>Sections</h3>
      <form class="inline-form" @submit.prevent="createSection">
        <input v-model="sectionForm.name" class="input" placeholder="Section Name" />
        <button class="btn btn-primary" type="submit">Add Section</button>
      </form>
      <table class="table">
        <thead><tr><th>Name</th><th>Capacity</th><th>Teacher</th></tr></thead>
        <tbody><tr v-for="s in sections" :key="s.id"><td>{{ s.name }}</td><td>{{ s.capacity }}</td><td>{{ s.class_teacher_user_id || '-' }}</td></tr></tbody>
      </table>
    </section>

    <p v-if="error" class="error">{{ error }}</p>
  </main>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { apiRequest } from "../services/api";

const classes = ref<any[]>([]);
const sections = ref<any[]>([]);
const selectedClass = ref<any | null>(null);
const selectedClassId = ref("");
const error = ref("");

const classForm = reactive({ campus_id: "", academic_year_id: "", name: "Grade 1", code: "G1", level_order: 1 });
const sectionForm = reactive({ name: "A", capacity: 35, class_teacher_user_id: "" });

async function load(): Promise<void> {
  error.value = "";
  try {
    classes.value = await apiRequest("/api/v1/classes");
  } catch (e) {
    error.value = (e as Error).message;
  }
}

async function createClass(): Promise<void> {
  error.value = "";
  try {
    await apiRequest("/api/v1/classes", { method: "POST", body: JSON.stringify(classForm) });
    await load();
  } catch (e) {
    error.value = (e as Error).message;
  }
}

async function loadClassDetail(): Promise<void> {
  if (!selectedClassId.value) return;
  try {
    selectedClass.value = await apiRequest(`/api/v1/classes/${selectedClassId.value}`);
    sections.value = await apiRequest(`/api/v1/classes/${selectedClassId.value}/sections`);
  } catch (e) {
    error.value = (e as Error).message;
  }
}

async function createSection(): Promise<void> {
  if (!selectedClassId.value) return;
  try {
    await apiRequest(`/api/v1/classes/${selectedClassId.value}/sections`, { method: "POST", body: JSON.stringify(sectionForm) });
    await loadClassDetail();
  } catch (e) {
    error.value = (e as Error).message;
  }
}

onMounted(load);
</script>

<style scoped></style>
