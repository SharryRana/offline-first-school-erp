import { createRouter, createWebHistory } from "vue-router";
import LoginView from "./views/LoginView.vue";
import FirstAdminSetupView from "./views/FirstAdminSetupView.vue";
import UsersView from "./views/UsersView.vue";
import RolesView from "./views/RolesView.vue";
import PermissionsView from "./views/PermissionsView.vue";
import SessionsView from "./views/SessionsView.vue";
import DevicesSecurityView from "./views/DevicesSecurityView.vue";
import AcademicTermsView from "./views/AcademicTermsView.vue";
import ClassesView from "./views/ClassesView.vue";
import SubjectsView from "./views/SubjectsView.vue";
import TeacherAssignmentsView from "./views/TeacherAssignmentsView.vue";
import RoomsView from "./views/RoomsView.vue";
import PeriodSettingsView from "./views/PeriodSettingsView.vue";
import AcademicCalendarView from "./views/AcademicCalendarView.vue";

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", redirect: "/login" },
    { path: "/login", component: LoginView },
    { path: "/setup", component: FirstAdminSetupView },
    { path: "/users", component: UsersView },
    { path: "/roles", component: RolesView },
    { path: "/permissions", component: PermissionsView },
    { path: "/sessions", component: SessionsView },
    { path: "/security", component: DevicesSecurityView },
    { path: "/academic-terms", component: AcademicTermsView },
    { path: "/classes", component: ClassesView },
    { path: "/subjects", component: SubjectsView },
    { path: "/teacher-assignments", component: TeacherAssignmentsView },
    { path: "/rooms", component: RoomsView },
    { path: "/period-settings", component: PeriodSettingsView },
    { path: "/academic-calendar", component: AcademicCalendarView },
  ],
});
