package portal

import (
	"context"
	"database/sql"
)

type PortalRepository struct {
	db *sql.DB
}

func NewPortalRepository(db *sql.DB) *PortalRepository {
	return &PortalRepository{
		db: db,
	}
}

func (r *PortalRepository) GetExamsByClassID(ctx context.Context, classID string) ([]ExamDetail, error) {
	query := `
		SELECT
			e.id,
			e.class_id,
			c.name,
			e.subject_id,
			s.name,
			s.code,
			e.name,
			e.exam_date,
			e.total_marks,
			e.created_at,
			e.updated_at
		FROM exams e
		JOIN classes c ON e.class_id = c.id
		JOIN subjects s ON e.subject_id = s.id
		WHERE e.class_id = ?
		ORDER BY e.exam_date DESC, s.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	exams := make([]ExamDetail, 0)

	for rows.Next() {
		var item ExamDetail
		err := rows.Scan(
			&item.ID,
			&item.ClassID,
			&item.ClassName,
			&item.SubjectID,
			&item.SubjectName,
			&item.SubjectCode,
			&item.Name,
			&item.ExamDate,
			&item.TotalMarks,
			&item.CreatedAt,
			&item.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		exams = append(exams, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exams, nil
}

func (r *PortalRepository) GetExamsByTeacherID(ctx context.Context, teacherID string) ([]ExamDetail, error) {
	query := `
		SELECT
			e.id,
			e.class_id,
			c.name,
			e.subject_id,
			s.name,
			s.code,
			e.name,
			e.exam_date,
			e.total_marks,
			e.created_at,
			e.updated_at
		FROM exams e
		JOIN class_subjects cs ON e.class_id = cs.class_id AND e.subject_id = cs.subject_id
		JOIN classes c ON e.class_id = c.id
		JOIN subjects s ON e.subject_id = s.id
		WHERE cs.teacher_id = ?
		ORDER BY e.exam_date DESC, c.numeric_level ASC, s.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, teacherID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	exams := make([]ExamDetail, 0)

	for rows.Next() {
		var item ExamDetail
		err := rows.Scan(
			&item.ID,
			&item.ClassID,
			&item.ClassName,
			&item.SubjectID,
			&item.SubjectName,
			&item.SubjectCode,
			&item.Name,
			&item.ExamDate,
			&item.TotalMarks,
			&item.CreatedAt,
			&item.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		exams = append(exams, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exams, nil
}

func (r *PortalRepository) IsTeacherAssignedToClass(ctx context.Context, teacherID, classID string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM class_subjects
			WHERE teacher_id = ? AND class_id = ?
		)
	`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, teacherID, classID).Scan(&exists)
	return exists, err
}

func (r *PortalRepository) CountUpcomingExamsByClass(ctx context.Context, classID, today string) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM exams WHERE class_id = ? AND exam_date >= ?`,
		classID,
		today,
	).Scan(&count)
	return count, err
}

func (r *PortalRepository) GetAdminDashboard(ctx context.Context, today string) (*AdminDashboard, error) {
	dash := &AdminDashboard{
		TodayAttendance: TodayAttendanceStats{Date: today},
	}

	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM students`).Scan(&dash.TotalStudents); err != nil {
		return nil, err
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teachers`).Scan(&dash.TotalTeachers); err != nil {
		return nil, err
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM classes`).Scan(&dash.TotalClasses); err != nil {
		return nil, err
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sections`).Scan(&dash.TotalSections); err != nil {
		return nil, err
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM subjects`).Scan(&dash.TotalSubjects); err != nil {
		return nil, err
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM exams WHERE exam_date >= ?`, today).Scan(&dash.UpcomingExams); err != nil {
		return nil, err
	}

	attendanceQuery := `
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN status = 'present' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'absent' THEN 1 ELSE 0 END), 0)
		FROM attendance
		WHERE attendance_date = ?
	`
	if err := r.db.QueryRowContext(ctx, attendanceQuery, today).Scan(
		&dash.TodayAttendance.Total,
		&dash.TodayAttendance.Present,
		&dash.TodayAttendance.Absent,
	); err != nil {
		return nil, err
	}

	return dash, nil
}

func (r *PortalRepository) GetTeacherDashboardStats(ctx context.Context, teacherID, today string) (classes, subjects, students, upcomingExams int, err error) {
	if err = r.db.QueryRowContext(
		ctx,
		`SELECT COUNT(DISTINCT class_id), COUNT(*) FROM class_subjects WHERE teacher_id = ?`,
		teacherID,
	).Scan(&classes, &subjects); err != nil {
		return
	}

	studentQuery := `
		SELECT COUNT(DISTINCT s.id)
		FROM students s
		JOIN sections sec ON s.section_id = sec.id
		WHERE sec.class_id IN (
			SELECT DISTINCT class_id FROM class_subjects WHERE teacher_id = ?
		)
	`
	if err = r.db.QueryRowContext(ctx, studentQuery, teacherID).Scan(&students); err != nil {
		return
	}

	examQuery := `
		SELECT COUNT(*)
		FROM exams e
		JOIN class_subjects cs ON e.class_id = cs.class_id AND e.subject_id = cs.subject_id
		WHERE cs.teacher_id = ? AND e.exam_date >= ?
	`
	err = r.db.QueryRowContext(ctx, examQuery, teacherID, today).Scan(&upcomingExams)
	return
}
