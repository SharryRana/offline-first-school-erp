package academics

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not_found")

type Service struct {
	db *pgxpool.Pool
}

type AcademicTermItem struct {
	ID             string `json:"id"`
	TenantID       string `json:"tenant_id"`
	CampusID       string `json:"campus_id"`
	AcademicYearID string `json:"academic_year_id"`
	Name           string `json:"name"`
	Code           string `json:"code"`
	StartsOn       string `json:"starts_on"`
	EndsOn         string `json:"ends_on"`
	Status         string `json:"status"`
}

type CreateAcademicTermInput struct {
	CampusID       string `json:"campus_id"`
	AcademicYearID string `json:"academic_year_id"`
	Name           string `json:"name"`
	Code           string `json:"code"`
	StartsOn       string `json:"starts_on"`
	EndsOn         string `json:"ends_on"`
}

type UpdateAcademicTermInput struct {
	Name     string `json:"name"`
	StartsOn string `json:"starts_on"`
	EndsOn   string `json:"ends_on"`
	Status   string `json:"status"`
}

type ClassItem struct {
	ID             string `json:"id"`
	TenantID       string `json:"tenant_id"`
	CampusID       string `json:"campus_id"`
	AcademicYearID string `json:"academic_year_id"`
	Name           string `json:"name"`
	Code           string `json:"code"`
	LevelOrder     int    `json:"level_order"`
	Status         string `json:"status"`
}

type CreateClassInput struct {
	CampusID       string `json:"campus_id"`
	AcademicYearID string `json:"academic_year_id"`
	Name           string `json:"name"`
	Code           string `json:"code"`
	LevelOrder     int    `json:"level_order"`
}

type UpdateClassInput struct {
	Name       string `json:"name"`
	LevelOrder int    `json:"level_order"`
	Status     string `json:"status"`
}

type SectionItem struct {
	ID                 string `json:"id"`
	TenantID           string `json:"tenant_id"`
	ClassID            string `json:"class_id"`
	Name               string `json:"name"`
	Capacity           int    `json:"capacity"`
	ClassTeacherUserID string `json:"class_teacher_user_id,omitempty"`
	Status             string `json:"status"`
}

type CreateSectionInput struct {
	Name               string `json:"name"`
	Capacity           int    `json:"capacity"`
	ClassTeacherUserID string `json:"class_teacher_user_id"`
}

type UpdateSectionInput struct {
	Name               string `json:"name"`
	Capacity           int    `json:"capacity"`
	ClassTeacherUserID string `json:"class_teacher_user_id"`
	Status             string `json:"status"`
}

type SubjectItem struct {
	ID           string `json:"id"`
	TenantID     string `json:"tenant_id"`
	CampusID     string `json:"campus_id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	SubjectType  string `json:"subject_type"`
	MaximumMarks int    `json:"maximum_marks"`
	PassMarks    int    `json:"pass_marks"`
	Status       string `json:"status"`
}

type CreateSubjectInput struct {
	CampusID     string `json:"campus_id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	SubjectType  string `json:"subject_type"`
	MaximumMarks int    `json:"maximum_marks"`
	PassMarks    int    `json:"pass_marks"`
}

type UpdateSubjectInput struct {
	Name         string `json:"name"`
	SubjectType  string `json:"subject_type"`
	MaximumMarks int    `json:"maximum_marks"`
	PassMarks    int    `json:"pass_marks"`
	Status       string `json:"status"`
}

type ClassSubjectItem struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	ClassID   string `json:"class_id"`
	SubjectID string `json:"subject_id"`
}

type SetClassSubjectsInput struct {
	SubjectIDs []string `json:"subject_ids"`
}

type TeacherAssignmentItem struct {
	ID            string `json:"id"`
	TenantID      string `json:"tenant_id"`
	ClassID       string `json:"class_id"`
	SectionID     string `json:"section_id,omitempty"`
	SubjectID     string `json:"subject_id"`
	TeacherUserID string `json:"teacher_user_id"`
	Status        string `json:"status"`
}

type AssignTeacherInput struct {
	ClassID       string `json:"class_id"`
	SectionID     string `json:"section_id"`
	SubjectID     string `json:"subject_id"`
	TeacherUserID string `json:"teacher_user_id"`
}

type RoomItem struct {
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	CampusID string `json:"campus_id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
	Status   string `json:"status"`
}

type CreateRoomInput struct {
	CampusID string `json:"campus_id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
}

type UpdateRoomInput struct {
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
	Status   string `json:"status"`
}

type PeriodSettingItem struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	CampusID  string `json:"campus_id"`
	Name      string `json:"name"`
	StartsAt  string `json:"starts_at"`
	EndsAt    string `json:"ends_at"`
	SortOrder int    `json:"sort_order"`
	Status    string `json:"status"`
}

type CreatePeriodSettingInput struct {
	CampusID  string `json:"campus_id"`
	Name      string `json:"name"`
	StartsAt  string `json:"starts_at"`
	EndsAt    string `json:"ends_at"`
	SortOrder int    `json:"sort_order"`
}

type UpdatePeriodSettingInput struct {
	Name      string `json:"name"`
	StartsAt  string `json:"starts_at"`
	EndsAt    string `json:"ends_at"`
	SortOrder int    `json:"sort_order"`
	Status    string `json:"status"`
}

type CalendarEventItem struct {
	ID             string `json:"id"`
	TenantID       string `json:"tenant_id"`
	CampusID       string `json:"campus_id"`
	AcademicYearID string `json:"academic_year_id,omitempty"`
	Title          string `json:"title"`
	EventType      string `json:"event_type"`
	StartsOn       string `json:"starts_on"`
	EndsOn         string `json:"ends_on"`
	Notes          string `json:"notes"`
	Status         string `json:"status"`
}

type CreateCalendarEventInput struct {
	CampusID       string `json:"campus_id"`
	AcademicYearID string `json:"academic_year_id"`
	Title          string `json:"title"`
	EventType      string `json:"event_type"`
	StartsOn       string `json:"starts_on"`
	EndsOn         string `json:"ends_on"`
	Notes          string `json:"notes"`
}

type UpdateCalendarEventInput struct {
	Title     string `json:"title"`
	EventType string `json:"event_type"`
	StartsOn  string `json:"starts_on"`
	EndsOn    string `json:"ends_on"`
	Notes     string `json:"notes"`
	Status    string `json:"status"`
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

func (s *Service) ListAcademicTerms(ctx context.Context, tenantID string) ([]AcademicTermItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, campus_id, academic_year_id, name, code, starts_on::text, ends_on::text, status
		FROM academic_terms
		WHERE tenant_id = $1
		ORDER BY starts_on DESC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []AcademicTermItem{}
	for rows.Next() {
		var item AcademicTermItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.CampusID, &item.AcademicYearID, &item.Name, &item.Code, &item.StartsOn, &item.EndsOn, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) CreateAcademicTerm(ctx context.Context, tenantID string, input CreateAcademicTermInput) (AcademicTermItem, error) {
	if strings.TrimSpace(input.CampusID) == "" || strings.TrimSpace(input.AcademicYearID) == "" || strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Code) == "" {
		return AcademicTermItem{}, fmt.Errorf("campus_id, academic_year_id, name, and code are required")
	}
	var item AcademicTermItem
	err := s.db.QueryRow(ctx, `
		INSERT INTO academic_terms (tenant_id, campus_id, academic_year_id, name, code, starts_on, ends_on, status)
		VALUES ($1, $2::uuid, $3::uuid, $4, $5, $6::date, $7::date, 'active')
		RETURNING id, tenant_id, campus_id, academic_year_id, name, code, starts_on::text, ends_on::text, status
	`, tenantID, input.CampusID, input.AcademicYearID, strings.TrimSpace(input.Name), strings.TrimSpace(input.Code), input.StartsOn, input.EndsOn).Scan(
		&item.ID, &item.TenantID, &item.CampusID, &item.AcademicYearID, &item.Name, &item.Code, &item.StartsOn, &item.EndsOn, &item.Status,
	)
	if err != nil {
		return AcademicTermItem{}, err
	}
	return item, nil
}

func (s *Service) GetAcademicTerm(ctx context.Context, tenantID string, termID string) (AcademicTermItem, error) {
	var item AcademicTermItem
	err := s.db.QueryRow(ctx, `
		SELECT id, tenant_id, campus_id, academic_year_id, name, code, starts_on::text, ends_on::text, status
		FROM academic_terms
		WHERE tenant_id = $1 AND id = $2::uuid
	`, tenantID, termID).Scan(&item.ID, &item.TenantID, &item.CampusID, &item.AcademicYearID, &item.Name, &item.Code, &item.StartsOn, &item.EndsOn, &item.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AcademicTermItem{}, ErrNotFound
		}
		return AcademicTermItem{}, err
	}
	return item, nil
}

func (s *Service) UpdateAcademicTerm(ctx context.Context, tenantID string, termID string, input UpdateAcademicTermInput) (AcademicTermItem, error) {
	current, err := s.GetAcademicTerm(ctx, tenantID, termID)
	if err != nil {
		return AcademicTermItem{}, err
	}
	if strings.TrimSpace(input.Name) == "" {
		input.Name = current.Name
	}
	if strings.TrimSpace(input.StartsOn) == "" {
		input.StartsOn = current.StartsOn
	}
	if strings.TrimSpace(input.EndsOn) == "" {
		input.EndsOn = current.EndsOn
	}
	if strings.TrimSpace(input.Status) == "" {
		input.Status = current.Status
	}
	var item AcademicTermItem
	err = s.db.QueryRow(ctx, `
		UPDATE academic_terms
		SET name = $3, starts_on = $4::date, ends_on = $5::date, status = $6, updated_at = NOW()
		WHERE tenant_id = $1 AND id = $2::uuid
		RETURNING id, tenant_id, campus_id, academic_year_id, name, code, starts_on::text, ends_on::text, status
	`, tenantID, termID, strings.TrimSpace(input.Name), input.StartsOn, input.EndsOn, strings.TrimSpace(input.Status)).Scan(
		&item.ID, &item.TenantID, &item.CampusID, &item.AcademicYearID, &item.Name, &item.Code, &item.StartsOn, &item.EndsOn, &item.Status,
	)
	if err != nil {
		return AcademicTermItem{}, err
	}
	return item, nil
}

func (s *Service) DeleteAcademicTerm(ctx context.Context, tenantID string, termID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM academic_terms WHERE tenant_id = $1 AND id = $2::uuid`, tenantID, termID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListClasses(ctx context.Context, tenantID string) ([]ClassItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, campus_id, academic_year_id, name, code, level_order, status
		FROM classes
		WHERE tenant_id = $1
		ORDER BY level_order ASC, name ASC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ClassItem{}
	for rows.Next() {
		var item ClassItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.CampusID, &item.AcademicYearID, &item.Name, &item.Code, &item.LevelOrder, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) CreateClass(ctx context.Context, tenantID string, input CreateClassInput) (ClassItem, error) {
	if strings.TrimSpace(input.CampusID) == "" || strings.TrimSpace(input.AcademicYearID) == "" || strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Code) == "" {
		return ClassItem{}, fmt.Errorf("campus_id, academic_year_id, name, and code are required")
	}
	var item ClassItem
	err := s.db.QueryRow(ctx, `
		INSERT INTO classes (tenant_id, campus_id, academic_year_id, name, code, level_order, status)
		VALUES ($1, $2::uuid, $3::uuid, $4, $5, $6, 'active')
		RETURNING id, tenant_id, campus_id, academic_year_id, name, code, level_order, status
	`, tenantID, input.CampusID, input.AcademicYearID, strings.TrimSpace(input.Name), strings.TrimSpace(input.Code), input.LevelOrder).Scan(
		&item.ID, &item.TenantID, &item.CampusID, &item.AcademicYearID, &item.Name, &item.Code, &item.LevelOrder, &item.Status,
	)
	if err != nil {
		return ClassItem{}, err
	}
	return item, nil
}

func (s *Service) GetClass(ctx context.Context, tenantID string, classID string) (ClassItem, error) {
	var item ClassItem
	err := s.db.QueryRow(ctx, `
		SELECT id, tenant_id, campus_id, academic_year_id, name, code, level_order, status
		FROM classes
		WHERE tenant_id = $1 AND id = $2::uuid
	`, tenantID, classID).Scan(&item.ID, &item.TenantID, &item.CampusID, &item.AcademicYearID, &item.Name, &item.Code, &item.LevelOrder, &item.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClassItem{}, ErrNotFound
		}
		return ClassItem{}, err
	}
	return item, nil
}

func (s *Service) UpdateClass(ctx context.Context, tenantID string, classID string, input UpdateClassInput) (ClassItem, error) {
	current, err := s.GetClass(ctx, tenantID, classID)
	if err != nil {
		return ClassItem{}, err
	}
	if strings.TrimSpace(input.Name) == "" {
		input.Name = current.Name
	}
	if input.LevelOrder == 0 {
		input.LevelOrder = current.LevelOrder
	}
	if strings.TrimSpace(input.Status) == "" {
		input.Status = current.Status
	}
	var item ClassItem
	err = s.db.QueryRow(ctx, `
		UPDATE classes
		SET name = $3, level_order = $4, status = $5, updated_at = NOW()
		WHERE tenant_id = $1 AND id = $2::uuid
		RETURNING id, tenant_id, campus_id, academic_year_id, name, code, level_order, status
	`, tenantID, classID, strings.TrimSpace(input.Name), input.LevelOrder, strings.TrimSpace(input.Status)).Scan(
		&item.ID, &item.TenantID, &item.CampusID, &item.AcademicYearID, &item.Name, &item.Code, &item.LevelOrder, &item.Status,
	)
	if err != nil {
		return ClassItem{}, err
	}
	return item, nil
}

func (s *Service) DeleteClass(ctx context.Context, tenantID string, classID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM classes WHERE tenant_id = $1 AND id = $2::uuid`, tenantID, classID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListSections(ctx context.Context, tenantID string, classID string) ([]SectionItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, class_id, name, capacity, COALESCE(class_teacher_user_id::text, ''), status
		FROM sections
		WHERE tenant_id = $1 AND class_id = $2::uuid
		ORDER BY name ASC
	`, tenantID, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SectionItem{}
	for rows.Next() {
		var item SectionItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.ClassID, &item.Name, &item.Capacity, &item.ClassTeacherUserID, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) CreateSection(ctx context.Context, tenantID string, classID string, input CreateSectionInput) (SectionItem, error) {
	if strings.TrimSpace(input.Name) == "" {
		return SectionItem{}, fmt.Errorf("name is required")
	}
	var item SectionItem
	err := s.db.QueryRow(ctx, `
		INSERT INTO sections (tenant_id, class_id, name, capacity, class_teacher_user_id, status)
		VALUES ($1, $2::uuid, $3, $4, NULLIF($5, '')::uuid, 'active')
		RETURNING id, tenant_id, class_id, name, capacity, COALESCE(class_teacher_user_id::text, ''), status
	`, tenantID, classID, strings.TrimSpace(input.Name), input.Capacity, strings.TrimSpace(input.ClassTeacherUserID)).Scan(
		&item.ID, &item.TenantID, &item.ClassID, &item.Name, &item.Capacity, &item.ClassTeacherUserID, &item.Status,
	)
	if err != nil {
		return SectionItem{}, err
	}
	return item, nil
}

func (s *Service) UpdateSection(ctx context.Context, tenantID string, sectionID string, input UpdateSectionInput) (SectionItem, error) {
	var item SectionItem
	err := s.db.QueryRow(ctx, `
		UPDATE sections
		SET
			name = COALESCE(NULLIF($3, ''), name),
			capacity = CASE WHEN $4 >= 0 THEN $4 ELSE capacity END,
			class_teacher_user_id = COALESCE(NULLIF($5, '')::uuid, class_teacher_user_id),
			status = COALESCE(NULLIF($6, ''), status),
			updated_at = NOW()
		WHERE tenant_id = $1 AND id = $2::uuid
		RETURNING id, tenant_id, class_id, name, capacity, COALESCE(class_teacher_user_id::text, ''), status
	`, tenantID, sectionID, strings.TrimSpace(input.Name), input.Capacity, strings.TrimSpace(input.ClassTeacherUserID), strings.TrimSpace(input.Status)).Scan(
		&item.ID, &item.TenantID, &item.ClassID, &item.Name, &item.Capacity, &item.ClassTeacherUserID, &item.Status,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SectionItem{}, ErrNotFound
		}
		return SectionItem{}, err
	}
	return item, nil
}

func (s *Service) DeleteSection(ctx context.Context, tenantID string, sectionID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM sections WHERE tenant_id = $1 AND id = $2::uuid`, tenantID, sectionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListSubjects(ctx context.Context, tenantID string) ([]SubjectItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, campus_id, code, name, subject_type, maximum_marks, pass_marks, status
		FROM subjects
		WHERE tenant_id = $1
		ORDER BY name ASC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SubjectItem{}
	for rows.Next() {
		var item SubjectItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.CampusID, &item.Code, &item.Name, &item.SubjectType, &item.MaximumMarks, &item.PassMarks, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) CreateSubject(ctx context.Context, tenantID string, input CreateSubjectInput) (SubjectItem, error) {
	if strings.TrimSpace(input.CampusID) == "" || strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" {
		return SubjectItem{}, fmt.Errorf("campus_id, code, and name are required")
	}
	if input.MaximumMarks <= 0 {
		input.MaximumMarks = 100
	}
	if input.PassMarks <= 0 {
		input.PassMarks = 40
	}
	if strings.TrimSpace(input.SubjectType) == "" {
		input.SubjectType = "theory"
	}

	var item SubjectItem
	err := s.db.QueryRow(ctx, `
		INSERT INTO subjects (tenant_id, campus_id, code, name, subject_type, maximum_marks, pass_marks, status)
		VALUES ($1, $2::uuid, $3, $4, $5, $6, $7, 'active')
		RETURNING id, tenant_id, campus_id, code, name, subject_type, maximum_marks, pass_marks, status
	`, tenantID, input.CampusID, strings.TrimSpace(input.Code), strings.TrimSpace(input.Name), strings.TrimSpace(input.SubjectType), input.MaximumMarks, input.PassMarks).Scan(
		&item.ID, &item.TenantID, &item.CampusID, &item.Code, &item.Name, &item.SubjectType, &item.MaximumMarks, &item.PassMarks, &item.Status,
	)
	if err != nil {
		return SubjectItem{}, err
	}
	return item, nil
}

func (s *Service) GetSubject(ctx context.Context, tenantID string, subjectID string) (SubjectItem, error) {
	var item SubjectItem
	err := s.db.QueryRow(ctx, `
		SELECT id, tenant_id, campus_id, code, name, subject_type, maximum_marks, pass_marks, status
		FROM subjects
		WHERE tenant_id = $1 AND id = $2::uuid
	`, tenantID, subjectID).Scan(&item.ID, &item.TenantID, &item.CampusID, &item.Code, &item.Name, &item.SubjectType, &item.MaximumMarks, &item.PassMarks, &item.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SubjectItem{}, ErrNotFound
		}
		return SubjectItem{}, err
	}
	return item, nil
}

func (s *Service) UpdateSubject(ctx context.Context, tenantID string, subjectID string, input UpdateSubjectInput) (SubjectItem, error) {
	current, err := s.GetSubject(ctx, tenantID, subjectID)
	if err != nil {
		return SubjectItem{}, err
	}
	if strings.TrimSpace(input.Name) == "" {
		input.Name = current.Name
	}
	if strings.TrimSpace(input.SubjectType) == "" {
		input.SubjectType = current.SubjectType
	}
	if input.MaximumMarks <= 0 {
		input.MaximumMarks = current.MaximumMarks
	}
	if input.PassMarks <= 0 {
		input.PassMarks = current.PassMarks
	}
	if strings.TrimSpace(input.Status) == "" {
		input.Status = current.Status
	}

	var item SubjectItem
	err = s.db.QueryRow(ctx, `
		UPDATE subjects
		SET name = $3, subject_type = $4, maximum_marks = $5, pass_marks = $6, status = $7, updated_at = NOW()
		WHERE tenant_id = $1 AND id = $2::uuid
		RETURNING id, tenant_id, campus_id, code, name, subject_type, maximum_marks, pass_marks, status
	`, tenantID, subjectID, strings.TrimSpace(input.Name), strings.TrimSpace(input.SubjectType), input.MaximumMarks, input.PassMarks, strings.TrimSpace(input.Status)).Scan(
		&item.ID, &item.TenantID, &item.CampusID, &item.Code, &item.Name, &item.SubjectType, &item.MaximumMarks, &item.PassMarks, &item.Status,
	)
	if err != nil {
		return SubjectItem{}, err
	}
	return item, nil
}

func (s *Service) DeleteSubject(ctx context.Context, tenantID string, subjectID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM subjects WHERE tenant_id = $1 AND id = $2::uuid`, tenantID, subjectID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListClassSubjects(ctx context.Context, tenantID string, classID string) ([]ClassSubjectItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, class_id, subject_id
		FROM class_subjects
		WHERE tenant_id = $1 AND class_id = $2::uuid
		ORDER BY created_at DESC
	`, tenantID, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ClassSubjectItem{}
	for rows.Next() {
		var item ClassSubjectItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.ClassID, &item.SubjectID); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) SetClassSubjects(ctx context.Context, tenantID string, classID string, input SetClassSubjectsInput) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM class_subjects WHERE tenant_id = $1 AND class_id = $2::uuid`, tenantID, classID); err != nil {
		return err
	}
	for _, subjectID := range input.SubjectIDs {
		if strings.TrimSpace(subjectID) == "" {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO class_subjects (tenant_id, class_id, subject_id)
			VALUES ($1, $2::uuid, $3::uuid)
			ON CONFLICT DO NOTHING
		`, tenantID, classID, subjectID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Service) ListTeacherAssignments(ctx context.Context, tenantID string) ([]TeacherAssignmentItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, class_id, COALESCE(section_id::text, ''), subject_id, teacher_user_id, status
		FROM teacher_assignments
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []TeacherAssignmentItem{}
	for rows.Next() {
		var item TeacherAssignmentItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.ClassID, &item.SectionID, &item.SubjectID, &item.TeacherUserID, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) AssignTeacher(ctx context.Context, tenantID string, input AssignTeacherInput) (TeacherAssignmentItem, error) {
	if strings.TrimSpace(input.ClassID) == "" || strings.TrimSpace(input.SubjectID) == "" || strings.TrimSpace(input.TeacherUserID) == "" {
		return TeacherAssignmentItem{}, fmt.Errorf("class_id, subject_id, and teacher_user_id are required")
	}
	var item TeacherAssignmentItem
	err := s.db.QueryRow(ctx, `
		INSERT INTO teacher_assignments (tenant_id, class_id, section_id, subject_id, teacher_user_id, status)
		VALUES ($1, $2::uuid, NULLIF($3, '')::uuid, $4::uuid, $5::uuid, 'active')
		RETURNING id, tenant_id, class_id, COALESCE(section_id::text, ''), subject_id, teacher_user_id, status
	`, tenantID, input.ClassID, strings.TrimSpace(input.SectionID), input.SubjectID, input.TeacherUserID).Scan(
		&item.ID, &item.TenantID, &item.ClassID, &item.SectionID, &item.SubjectID, &item.TeacherUserID, &item.Status,
	)
	if err != nil {
		return TeacherAssignmentItem{}, err
	}
	return item, nil
}

func (s *Service) DeleteTeacherAssignment(ctx context.Context, tenantID string, assignmentID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM teacher_assignments WHERE tenant_id = $1 AND id = $2::uuid`, tenantID, assignmentID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListRooms(ctx context.Context, tenantID string) ([]RoomItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, campus_id, code, name, capacity, status
		FROM rooms
		WHERE tenant_id = $1
		ORDER BY name ASC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RoomItem{}
	for rows.Next() {
		var item RoomItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.CampusID, &item.Code, &item.Name, &item.Capacity, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) CreateRoom(ctx context.Context, tenantID string, input CreateRoomInput) (RoomItem, error) {
	if strings.TrimSpace(input.CampusID) == "" || strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" {
		return RoomItem{}, fmt.Errorf("campus_id, code, and name are required")
	}
	var item RoomItem
	err := s.db.QueryRow(ctx, `
		INSERT INTO rooms (tenant_id, campus_id, code, name, capacity, status)
		VALUES ($1, $2::uuid, $3, $4, $5, 'active')
		RETURNING id, tenant_id, campus_id, code, name, capacity, status
	`, tenantID, input.CampusID, strings.TrimSpace(input.Code), strings.TrimSpace(input.Name), input.Capacity).Scan(
		&item.ID, &item.TenantID, &item.CampusID, &item.Code, &item.Name, &item.Capacity, &item.Status,
	)
	if err != nil {
		return RoomItem{}, err
	}
	return item, nil
}

func (s *Service) UpdateRoom(ctx context.Context, tenantID string, roomID string, input UpdateRoomInput) (RoomItem, error) {
	var item RoomItem
	err := s.db.QueryRow(ctx, `
		UPDATE rooms
		SET
			name = COALESCE(NULLIF($3, ''), name),
			capacity = CASE WHEN $4 >= 0 THEN $4 ELSE capacity END,
			status = COALESCE(NULLIF($5, ''), status),
			updated_at = NOW()
		WHERE tenant_id = $1 AND id = $2::uuid
		RETURNING id, tenant_id, campus_id, code, name, capacity, status
	`, tenantID, roomID, strings.TrimSpace(input.Name), input.Capacity, strings.TrimSpace(input.Status)).Scan(
		&item.ID, &item.TenantID, &item.CampusID, &item.Code, &item.Name, &item.Capacity, &item.Status,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return RoomItem{}, ErrNotFound
		}
		return RoomItem{}, err
	}
	return item, nil
}

func (s *Service) DeleteRoom(ctx context.Context, tenantID string, roomID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM rooms WHERE tenant_id = $1 AND id = $2::uuid`, tenantID, roomID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListPeriodSettings(ctx context.Context, tenantID string) ([]PeriodSettingItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, campus_id, name, starts_at::text, ends_at::text, sort_order, status
		FROM period_settings
		WHERE tenant_id = $1
		ORDER BY sort_order ASC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []PeriodSettingItem{}
	for rows.Next() {
		var item PeriodSettingItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.CampusID, &item.Name, &item.StartsAt, &item.EndsAt, &item.SortOrder, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) CreatePeriodSetting(ctx context.Context, tenantID string, input CreatePeriodSettingInput) (PeriodSettingItem, error) {
	if strings.TrimSpace(input.CampusID) == "" || strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.StartsAt) == "" || strings.TrimSpace(input.EndsAt) == "" {
		return PeriodSettingItem{}, fmt.Errorf("campus_id, name, starts_at, and ends_at are required")
	}
	var item PeriodSettingItem
	err := s.db.QueryRow(ctx, `
		INSERT INTO period_settings (tenant_id, campus_id, name, starts_at, ends_at, sort_order, status)
		VALUES ($1, $2::uuid, $3, $4::time, $5::time, $6, 'active')
		RETURNING id, tenant_id, campus_id, name, starts_at::text, ends_at::text, sort_order, status
	`, tenantID, input.CampusID, strings.TrimSpace(input.Name), input.StartsAt, input.EndsAt, input.SortOrder).Scan(
		&item.ID, &item.TenantID, &item.CampusID, &item.Name, &item.StartsAt, &item.EndsAt, &item.SortOrder, &item.Status,
	)
	if err != nil {
		return PeriodSettingItem{}, err
	}
	return item, nil
}

func (s *Service) UpdatePeriodSetting(ctx context.Context, tenantID string, periodID string, input UpdatePeriodSettingInput) (PeriodSettingItem, error) {
	var item PeriodSettingItem
	err := s.db.QueryRow(ctx, `
		UPDATE period_settings
		SET
			name = COALESCE(NULLIF($3, ''), name),
			starts_at = COALESCE(NULLIF($4, '')::time, starts_at),
			ends_at = COALESCE(NULLIF($5, '')::time, ends_at),
			sort_order = CASE WHEN $6 >= 0 THEN $6 ELSE sort_order END,
			status = COALESCE(NULLIF($7, ''), status),
			updated_at = NOW()
		WHERE tenant_id = $1 AND id = $2::uuid
		RETURNING id, tenant_id, campus_id, name, starts_at::text, ends_at::text, sort_order, status
	`, tenantID, periodID, strings.TrimSpace(input.Name), strings.TrimSpace(input.StartsAt), strings.TrimSpace(input.EndsAt), input.SortOrder, strings.TrimSpace(input.Status)).Scan(
		&item.ID, &item.TenantID, &item.CampusID, &item.Name, &item.StartsAt, &item.EndsAt, &item.SortOrder, &item.Status,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PeriodSettingItem{}, ErrNotFound
		}
		return PeriodSettingItem{}, err
	}
	return item, nil
}

func (s *Service) DeletePeriodSetting(ctx context.Context, tenantID string, periodID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM period_settings WHERE tenant_id = $1 AND id = $2::uuid`, tenantID, periodID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListCalendarEvents(ctx context.Context, tenantID string) ([]CalendarEventItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, campus_id, COALESCE(academic_year_id::text, ''), title, event_type, starts_on::text, ends_on::text, notes, status
		FROM academic_calendar_events
		WHERE tenant_id = $1
		ORDER BY starts_on DESC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []CalendarEventItem{}
	for rows.Next() {
		var item CalendarEventItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.CampusID, &item.AcademicYearID, &item.Title, &item.EventType, &item.StartsOn, &item.EndsOn, &item.Notes, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) CreateCalendarEvent(ctx context.Context, tenantID string, input CreateCalendarEventInput) (CalendarEventItem, error) {
	if strings.TrimSpace(input.CampusID) == "" || strings.TrimSpace(input.Title) == "" || strings.TrimSpace(input.EventType) == "" {
		return CalendarEventItem{}, fmt.Errorf("campus_id, title, and event_type are required")
	}
	var item CalendarEventItem
	err := s.db.QueryRow(ctx, `
		INSERT INTO academic_calendar_events (tenant_id, campus_id, academic_year_id, title, event_type, starts_on, ends_on, notes, status)
		VALUES ($1, $2::uuid, NULLIF($3, '')::uuid, $4, $5, $6::date, $7::date, $8, 'active')
		RETURNING id, tenant_id, campus_id, COALESCE(academic_year_id::text, ''), title, event_type, starts_on::text, ends_on::text, notes, status
	`, tenantID, input.CampusID, strings.TrimSpace(input.AcademicYearID), strings.TrimSpace(input.Title), strings.TrimSpace(input.EventType), input.StartsOn, input.EndsOn, strings.TrimSpace(input.Notes)).Scan(
		&item.ID, &item.TenantID, &item.CampusID, &item.AcademicYearID, &item.Title, &item.EventType, &item.StartsOn, &item.EndsOn, &item.Notes, &item.Status,
	)
	if err != nil {
		return CalendarEventItem{}, err
	}
	return item, nil
}

func (s *Service) UpdateCalendarEvent(ctx context.Context, tenantID string, eventID string, input UpdateCalendarEventInput) (CalendarEventItem, error) {
	var item CalendarEventItem
	err := s.db.QueryRow(ctx, `
		UPDATE academic_calendar_events
		SET
			title = COALESCE(NULLIF($3, ''), title),
			event_type = COALESCE(NULLIF($4, ''), event_type),
			starts_on = COALESCE(NULLIF($5, '')::date, starts_on),
			ends_on = COALESCE(NULLIF($6, '')::date, ends_on),
			notes = COALESCE($7, notes),
			status = COALESCE(NULLIF($8, ''), status),
			updated_at = NOW()
		WHERE tenant_id = $1 AND id = $2::uuid
		RETURNING id, tenant_id, campus_id, COALESCE(academic_year_id::text, ''), title, event_type, starts_on::text, ends_on::text, notes, status
	`, tenantID, eventID, strings.TrimSpace(input.Title), strings.TrimSpace(input.EventType), strings.TrimSpace(input.StartsOn), strings.TrimSpace(input.EndsOn), input.Notes, strings.TrimSpace(input.Status)).Scan(
		&item.ID, &item.TenantID, &item.CampusID, &item.AcademicYearID, &item.Title, &item.EventType, &item.StartsOn, &item.EndsOn, &item.Notes, &item.Status,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CalendarEventItem{}, ErrNotFound
		}
		return CalendarEventItem{}, err
	}
	return item, nil
}

func (s *Service) DeleteCalendarEvent(ctx context.Context, tenantID string, eventID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM academic_calendar_events WHERE tenant_id = $1 AND id = $2::uuid`, tenantID, eventID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
