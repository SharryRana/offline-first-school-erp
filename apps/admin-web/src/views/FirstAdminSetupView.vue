<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">First Admin Setup</h1>
        <p class="subtitle">Initialize the first tenant, campus, and owner account.</p>
      </div>
    </header>

    <section class="card">
      <form class="grid-2" @submit.prevent="setup">
        <div class="field">
          <label for="tenant_name">Tenant Name</label>
          <input id="tenant_name" v-model="form.tenant_name" class="input" />
        </div>
        <div class="field">
          <label for="tenant_code">Tenant Code</label>
          <input id="tenant_code" v-model="form.tenant_code" class="input" />
        </div>

        <div class="field">
          <label for="campus_name">Campus Name</label>
          <input id="campus_name" v-model="form.campus_name" class="input" />
        </div>
        <div class="field">
          <label for="campus_code">Campus Code</label>
          <input id="campus_code" v-model="form.campus_code" class="input" />
        </div>

        <div class="field">
          <label for="campus_city">Campus City</label>
          <input id="campus_city" v-model="form.campus_city" class="input" />
        </div>

        <div class="field">
          <label for="admin_full_name">Admin Full Name</label>
          <input id="admin_full_name" v-model="form.admin_full_name" class="input" />
        </div>
        <div class="field">
          <label for="admin_username">Admin Username</label>
          <input id="admin_username" v-model="form.admin_username" class="input" />
        </div>
        <div class="field">
          <label for="admin_email">Admin Email</label>
          <input id="admin_email" v-model="form.admin_email" class="input" />
        </div>

        <div class="field">
          <label for="admin_password">Admin Password</label>
          <input id="admin_password" v-model="form.admin_password" class="input" type="password" />
        </div>

        <div class="actions">
          <button class="btn btn-primary" type="submit">Run Initial Setup</button>
        </div>
      </form>

      <p v-if="message" class="success">{{ message }}</p>
      <p v-if="error" class="error">{{ error }}</p>
    </section>
  </main>
</template>

<script setup lang="ts">
import { reactive, ref } from "vue";
import { apiRequest } from "../services/api";

const message = ref("");
const error = ref("");
const form = reactive({
  tenant_name: "Bright Future School System",
  tenant_code: "bright-future",
  campus_name: "Main Campus",
  campus_code: "main",
  campus_city: "Multan",
  admin_full_name: "System Owner",
  admin_username: "owner",
  admin_email: "owner@school.test",
  admin_password: "StrongPass123",
});

async function setup(): Promise<void> {
  message.value = "";
  error.value = "";
  try {
    await apiRequest("/api/v1/setup/first-admin", {
      method: "POST",
      body: JSON.stringify(form),
    });
    message.value = "Setup completed.";
  } catch (e) {
    error.value = (e as Error).message;
  }
}
</script>

<style scoped></style>
