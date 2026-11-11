<template>
  <div class="app-shell">
    <aside class="sidebar">
      <div class="brand">
        <div class="brand-badge">EC</div>
        <div>
          <h1>EduCore ERP</h1>
          <p>Central High · 2023-24</p>
        </div>
      </div>

      <button class="quick-action" type="button">+ Quick Action</button>

      <nav class="nav-links">
        <router-link to="/users">Dashboard</router-link>
        <router-link to="/setup">First Admin Setup</router-link>
        <router-link to="/academic-terms">Terms</router-link>
        <router-link to="/classes">Classes</router-link>
        <router-link to="/subjects">Subjects</router-link>
        <router-link to="/teacher-assignments">Teacher Assignments</router-link>
        <router-link to="/rooms">Rooms</router-link>
        <router-link to="/period-settings">Period Settings</router-link>
        <router-link to="/academic-calendar">Academic Calendar</router-link>
        <router-link to="/roles">Roles</router-link>
        <router-link to="/permissions">Permission Matrix</router-link>
        <router-link to="/sessions">Sessions</router-link>
        <router-link to="/security">Devices and Security</router-link>
        <router-link to="/login">Login</router-link>
      </nav>

      <div class="sidebar-foot">
        <span>Help Center</span>
        <span>Logout</span>
      </div>
    </aside>

    <div class="main-area">
      <header class="topbar">
        <input class="search" placeholder="Search..." />
        <div class="topbar-actions">
          <button class="sync" type="button">Sync Now</button>
          <button class="create" type="button">Create New</button>
          <div class="avatar">AD</div>
        </div>
      </header>

      <main class="content">
        <router-view />
      </main>
    </div>
  </div>
</template>

<style scoped>
.app-shell {
  display: grid;
  grid-template-columns: 250px 1fr;
  min-height: 100vh;
  background: transparent;
}

.sidebar {
  border-right: 1px solid #d9e2ef;
  background: #f8fbff;
  padding: 14px;
  display: grid;
  grid-template-rows: auto auto 1fr auto;
  gap: 14px;
}

.brand {
  display: flex;
  gap: 10px;
  align-items: center;
}

.brand-badge {
  width: 34px;
  height: 34px;
  border-radius: 8px;
  background: #123f7d;
  color: #ffffff;
  display: grid;
  place-items: center;
  font-size: 0.75rem;
  font-weight: 800;
}

.brand h1 {
  margin: 0;
  font-size: 1.15rem;
}

.brand p {
  margin: 2px 0 0;
  color: #64748b;
  font-size: 0.78rem;
}

.quick-action {
  border: 0;
  background: linear-gradient(135deg, #123f7d, #245cb6);
  color: #ffffff;
  font-weight: 700;
  border-radius: 10px;
  padding: 10px;
  cursor: pointer;
}

.nav-links {
  display: grid;
  gap: 6px;
  align-content: start;
}

.nav-links a {
  color: #0f172a;
  text-decoration: none;
  padding: 9px 10px;
  border-radius: 8px;
  font-weight: 700;
  font-size: 0.92rem;
}

.nav-links a.router-link-active {
  background: #e8f0fb;
  color: #123f7d;
}

.sidebar-foot {
  border-top: 1px solid #d9e2ef;
  padding-top: 12px;
  display: grid;
  gap: 8px;
  font-size: 0.9rem;
  color: #334155;
}

.main-area {
  display: grid;
  grid-template-rows: auto 1fr;
}

.topbar {
  border-bottom: 1px solid #d9e2ef;
  background: #ffffff;
  padding: 10px 18px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.search {
  width: min(420px, 100%);
  border: 1px solid #d9e2ef;
  border-radius: 10px;
  padding: 9px 12px;
}

.topbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.sync,
.create {
  border-radius: 9px;
  padding: 8px 11px;
  font-weight: 700;
  cursor: pointer;
  border: 1px solid #d9e2ef;
  background: #ffffff;
}

.create {
  border-color: #123f7d;
  background: #123f7d;
  color: #ffffff;
}

.avatar {
  width: 33px;
  height: 33px;
  border-radius: 999px;
  background: #dbe8fb;
  color: #123f7d;
  font-weight: 800;
  display: grid;
  place-items: center;
}

.content {
  padding: 18px;
}

@media (max-width: 980px) {
  .app-shell {
    grid-template-columns: 1fr;
  }

  .sidebar {
    grid-template-rows: auto;
    border-right: 0;
    border-bottom: 1px solid #d9e2ef;
  }

  .sidebar-foot {
    display: none;
  }
}
</style>
