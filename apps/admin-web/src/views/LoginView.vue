<template>
  <main class="page-wrap">
    <header class="page-head">
      <div>
        <h1 class="title">Admin Login</h1>
        <p class="subtitle">Access tenancy, user, and RBAC controls from one place.</p>
      </div>
    </header>

    <section class="card login-card">
      <form class="login-form" @submit.prevent="login">
        <div class="field">
          <label for="identifier">Username or Email</label>
          <input id="identifier" v-model="identifier" class="input" placeholder="owner" />
        </div>

        <div class="field">
          <label for="password">Password</label>
          <input id="password" v-model="password" class="input" type="password" placeholder="Enter password" />
        </div>

        <button class="btn btn-primary" type="submit">Login</button>
      </form>

      <p v-if="error" class="error">{{ error }}</p>
    </section>
  </main>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import { apiRequest, setToken } from "../services/api";

const router = useRouter();
const identifier = ref("owner");
const password = ref("StrongPass123");
const error = ref("");

async function login(): Promise<void> {
  error.value = "";
  try {
    const data = await apiRequest("/api/v1/auth/login", {
      method: "POST",
      body: JSON.stringify({
        identifier: identifier.value,
        password: password.value,
        device_id: "admin-web",
      }),
    });
    setToken(data.access_token);
    await router.push("/users");
  } catch (e) {
    error.value = (e as Error).message;
  }
}
</script>

<style scoped>
.login-card {
  max-width: 540px;
}

.login-form {
  display: grid;
  gap: 14px;
}
</style>
