CREATE TABLE IF NOT EXISTS academic_terms (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  campus_id UUID NOT NULL REFERENCES campuses(id),
  academic_year_id UUID NOT NULL REFERENCES academic_years(id),
  name TEXT NOT NULL,
  code TEXT NOT NULL,
  starts_on DATE NOT NULL,
  ends_on DATE NOT NULL,
  status TEXT NOT NULL DEFAULT 'active',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, academic_year_id, code)
);

CREATE TABLE IF NOT EXISTS classes (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  campus_id UUID NOT NULL REFERENCES campuses(id),
  academic_year_id UUID NOT NULL REFERENCES academic_years(id),
  name TEXT NOT NULL,
  code TEXT NOT NULL,
  level_order INT NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'active',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, campus_id, academic_year_id, code)
);

CREATE TABLE IF NOT EXISTS sections (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  class_id UUID NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  capacity INT NOT NULL DEFAULT 0,
  class_teacher_user_id UUID REFERENCES users(id),
  status TEXT NOT NULL DEFAULT 'active',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, class_id, name)
);

CREATE TABLE IF NOT EXISTS subjects (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  campus_id UUID NOT NULL REFERENCES campuses(id),
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  subject_type TEXT NOT NULL DEFAULT 'theory',
  maximum_marks INT NOT NULL DEFAULT 100,
  pass_marks INT NOT NULL DEFAULT 40,
  status TEXT NOT NULL DEFAULT 'active',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, campus_id, code)
);

CREATE TABLE IF NOT EXISTS class_subjects (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  class_id UUID NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
  subject_id UUID NOT NULL REFERENCES subjects(id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, class_id, subject_id)
);

CREATE TABLE IF NOT EXISTS teacher_assignments (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  class_id UUID NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
  section_id UUID REFERENCES sections(id) ON DELETE CASCADE,
  subject_id UUID NOT NULL REFERENCES subjects(id),
  teacher_user_id UUID NOT NULL REFERENCES users(id),
  status TEXT NOT NULL DEFAULT 'active',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS rooms (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  campus_id UUID NOT NULL REFERENCES campuses(id),
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  capacity INT NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'active',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (tenant_id, campus_id, code)
);

CREATE TABLE IF NOT EXISTS period_settings (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  campus_id UUID NOT NULL REFERENCES campuses(id),
  name TEXT NOT NULL,
  starts_at TIME NOT NULL,
  ends_at TIME NOT NULL,
  sort_order INT NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'active',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS academic_calendar_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  campus_id UUID NOT NULL REFERENCES campuses(id),
  academic_year_id UUID REFERENCES academic_years(id),
  title TEXT NOT NULL,
  event_type TEXT NOT NULL,
  starts_on DATE NOT NULL,
  ends_on DATE NOT NULL,
  notes TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'active',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_academic_terms_tenant ON academic_terms (tenant_id, campus_id, academic_year_id);
CREATE INDEX IF NOT EXISTS idx_classes_tenant ON classes (tenant_id, campus_id, academic_year_id);
CREATE INDEX IF NOT EXISTS idx_sections_tenant ON sections (tenant_id, class_id);
CREATE INDEX IF NOT EXISTS idx_subjects_tenant ON subjects (tenant_id, campus_id);
CREATE INDEX IF NOT EXISTS idx_teacher_assignments_tenant ON teacher_assignments (tenant_id, class_id, subject_id);
CREATE INDEX IF NOT EXISTS idx_rooms_tenant ON rooms (tenant_id, campus_id);
CREATE INDEX IF NOT EXISTS idx_period_settings_tenant ON period_settings (tenant_id, campus_id, sort_order);
CREATE INDEX IF NOT EXISTS idx_academic_calendar_tenant ON academic_calendar_events (tenant_id, campus_id, starts_on);

INSERT INTO permissions (code, module, description)
VALUES
  ('academics.terms.view', 'academics', 'View academic terms'),
  ('academics.terms.manage', 'academics', 'Manage academic terms'),
  ('academics.classes.view', 'academics', 'View classes and sections'),
  ('academics.classes.manage', 'academics', 'Manage classes and sections'),
  ('academics.subjects.view', 'academics', 'View subjects and class subjects'),
  ('academics.subjects.manage', 'academics', 'Manage subjects and class subjects'),
  ('academics.teachers.view', 'academics', 'View teacher assignments'),
  ('academics.teachers.manage', 'academics', 'Manage teacher assignments'),
  ('academics.rooms.view', 'academics', 'View rooms'),
  ('academics.rooms.manage', 'academics', 'Manage rooms'),
  ('academics.periods.view', 'academics', 'View period settings'),
  ('academics.periods.manage', 'academics', 'Manage period settings'),
  ('academics.calendar.view', 'academics', 'View academic calendar'),
  ('academics.calendar.manage', 'academics', 'Manage academic calendar')
ON CONFLICT (code) DO NOTHING;
