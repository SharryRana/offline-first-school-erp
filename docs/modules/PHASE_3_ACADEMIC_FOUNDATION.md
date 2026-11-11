# Phase 3 - Academic Foundation

## Objective
Implement core academic master-data required before admissions and student operations.

## Implemented Modules
- Academic Terms/Semesters
- Classes
- Sections
- Subjects
- Class Subjects
- Teacher Assignments
- Rooms
- Period Settings
- Academic Calendar

## API Endpoints
- GET /api/v1/academic-terms
- POST /api/v1/academic-terms
- GET /api/v1/academic-terms/{term_id}
- PATCH /api/v1/academic-terms/{term_id}
- DELETE /api/v1/academic-terms/{term_id}
- GET /api/v1/classes
- POST /api/v1/classes
- GET /api/v1/classes/{class_id}
- PATCH /api/v1/classes/{class_id}
- DELETE /api/v1/classes/{class_id}
- GET /api/v1/classes/{class_id}/sections
- POST /api/v1/classes/{class_id}/sections
- PATCH /api/v1/sections/{section_id}
- DELETE /api/v1/sections/{section_id}
- GET /api/v1/subjects
- POST /api/v1/subjects
- GET /api/v1/subjects/{subject_id}
- PATCH /api/v1/subjects/{subject_id}
- DELETE /api/v1/subjects/{subject_id}
- GET /api/v1/classes/{class_id}/subjects
- POST /api/v1/classes/{class_id}/subjects
- GET /api/v1/teacher-assignments
- POST /api/v1/teacher-assignments
- DELETE /api/v1/teacher-assignments/{assignment_id}
- GET /api/v1/rooms
- POST /api/v1/rooms
- PATCH /api/v1/rooms/{room_id}
- DELETE /api/v1/rooms/{room_id}
- GET /api/v1/period-settings
- POST /api/v1/period-settings
- PATCH /api/v1/period-settings/{period_id}
- DELETE /api/v1/period-settings/{period_id}
- GET /api/v1/academic-calendar
- POST /api/v1/academic-calendar
- PATCH /api/v1/academic-calendar/{event_id}
- DELETE /api/v1/academic-calendar/{event_id}

## Backend Files
- services/api/internal/academics/service.go
- services/api/internal/httpserver/router.go
- services/api/migrations/0004_academics_init.up.sql
- services/api/migrations/0004_academics_init.down.sql

## Frontend Files
- apps/admin-web/src/views/AcademicTermsView.vue
- apps/admin-web/src/views/ClassesView.vue
- apps/admin-web/src/views/SubjectsView.vue
- apps/admin-web/src/views/TeacherAssignmentsView.vue
- apps/admin-web/src/views/RoomsView.vue
- apps/admin-web/src/views/PeriodSettingsView.vue
- apps/admin-web/src/views/AcademicCalendarView.vue
- apps/admin-web/src/router.ts
- apps/admin-web/src/App.vue
