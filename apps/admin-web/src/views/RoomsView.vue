<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Rooms</h1>
        <p class="subtitle">Maintain room inventory for classes and timetables.</p>
      </div>
      <button class="btn" type="button" @click="load">Refresh</button>
    </header>

    <section class="card card-soft">
      <form class="inline-form" @submit.prevent="createRoom">
        <input v-model="form.campus_id" class="input" placeholder="Campus ID" />
        <input v-model="form.code" class="input" placeholder="Code" />
        <input v-model="form.name" class="input" placeholder="Room Name" />
        <button class="btn btn-primary" type="submit">Create Room</button>
      </form>
    </section>

    <section class="card">
      <table class="table">
        <thead><tr><th>Code</th><th>Name</th><th>Capacity</th></tr></thead>
        <tbody><tr v-for="r in rooms" :key="r.id"><td>{{ r.code }}</td><td>{{ r.name }}</td><td>{{ r.capacity }}</td></tr></tbody>
      </table>
      <p v-if="error" class="error">{{ error }}</p>
    </section>
  </main>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { apiRequest } from "../services/api";

const rooms = ref<any[]>([]);
const error = ref("");
const form = reactive({ campus_id: "", code: "R-101", name: "Room 101", capacity: 40 });

async function load(): Promise<void> {
  try {
    rooms.value = await apiRequest("/api/v1/rooms");
  } catch (e) {
    error.value = (e as Error).message;
  }
}

async function createRoom(): Promise<void> {
  try {
    await apiRequest("/api/v1/rooms", { method: "POST", body: JSON.stringify(form) });
    await load();
  } catch (e) {
    error.value = (e as Error).message;
  }
}

onMounted(load);
</script>

<style scoped></style>
