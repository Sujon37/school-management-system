package attendance

import (
	"context"
	"database/sql"
)

type AttendanceRepository struct {
	db *sql.DB
}

func NewAttendanceRepository(db *sql.DB) *AttendanceRepository {
	return &AttendanceRepository{
		db: db,
	}
}

func (r *AttendanceRepository) CreateAttendance(
	ctx context.Context,
	attendance *Attendance,
) error {
	query := `
		INSERT INTO attendance (
			id,
			student_id,
			class_id,
			subject_id,
			attendance_date,
			status,
			marked_by
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		RETURNING created_at, updated_at
	`

	var markedBy any
	if attendance.MarkedBy != "" {
		markedBy = attendance.MarkedBy
	}

	return r.db.QueryRowContext(
		ctx,
		query,
		attendance.ID,
		attendance.StudentID,
		attendance.ClassID,
		attendance.SubjectID,
		attendance.AttendanceDate,
		attendance.Status,
		markedBy,
	).Scan(
		&attendance.CreatedAt,
		&attendance.UpdatedAt,
	)
}

func (r *AttendanceRepository) GetAttendanceByID(
	ctx context.Context,
	id string,
) (*Attendance, error) {
	query := `
		SELECT
			a.id,
			a.student_id,
			u.name,
			s.admission_number,
			a.class_id,
			a.subject_id,
			a.attendance_date,
			a.status,
			a.marked_by,
			a.created_at,
			a.updated_at
		FROM attendance a
		JOIN students s ON a.student_id = s.id
		JOIN users u ON s.user_id = u.id
		WHERE a.id = ?
	`

	var attendance Attendance
	var markedBy sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&attendance.ID,
		&attendance.StudentID,
		&attendance.StudentName,
		&attendance.AdmissionNumber,
		&attendance.ClassID,
		&attendance.SubjectID,
		&attendance.AttendanceDate,
		&attendance.Status,
		&markedBy,
		&attendance.CreatedAt,
		&attendance.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if markedBy.Valid {
		attendance.MarkedBy = markedBy.String
	}

	return &attendance, nil
}

func (r *AttendanceRepository) GetAttendanceByClassSubjectDate(
	ctx context.Context,
	classID string,
	subjectID string,
	date string,
) ([]Attendance, error) {
	query := `
		SELECT
			a.id,
			a.student_id,
			u.name,
			s.admission_number,
			a.class_id,
			a.subject_id,
			a.attendance_date,
			a.status,
			a.marked_by,
			a.created_at,
			a.updated_at
		FROM attendance a
		JOIN students s ON a.student_id = s.id
		JOIN users u ON s.user_id = u.id
		WHERE a.class_id = ?
		AND a.subject_id = ?
		AND a.attendance_date = ?
		ORDER BY u.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, classID, subjectID, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	attendances := make([]Attendance, 0)

	for rows.Next() {
		var attendance Attendance
		var markedBy sql.NullString

		err := rows.Scan(
			&attendance.ID,
			&attendance.StudentID,
			&attendance.StudentName,
			&attendance.AdmissionNumber,
			&attendance.ClassID,
			&attendance.SubjectID,
			&attendance.AttendanceDate,
			&attendance.Status,
			&markedBy,
			&attendance.CreatedAt,
			&attendance.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if markedBy.Valid {
			attendance.MarkedBy = markedBy.String
		}

		attendances = append(attendances, attendance)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return attendances, nil
}

func (r *AttendanceRepository) GetByStudentID(
	ctx context.Context,
	studentID string,
) ([]StudentAttendanceRecord, error) {
	query := `
		SELECT
			a.id,
			a.student_id,
			a.class_id,
			c.name,
			a.subject_id,
			sub.name,
			sub.code,
			a.attendance_date,
			a.status,
			a.marked_by,
			a.created_at,
			a.updated_at
		FROM attendance a
		JOIN classes c ON a.class_id = c.id
		JOIN subjects sub ON a.subject_id = sub.id
		WHERE a.student_id = ?
		ORDER BY a.attendance_date DESC, sub.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := make([]StudentAttendanceRecord, 0)

	for rows.Next() {
		var rec StudentAttendanceRecord
		var markedBy sql.NullString

		err := rows.Scan(
			&rec.ID,
			&rec.StudentID,
			&rec.ClassID,
			&rec.ClassName,
			&rec.SubjectID,
			&rec.SubjectName,
			&rec.SubjectCode,
			&rec.AttendanceDate,
			&rec.Status,
			&markedBy,
			&rec.CreatedAt,
			&rec.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if markedBy.Valid {
			rec.MarkedBy = markedBy.String
		}

		records = append(records, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return records, nil
}

func (r *AttendanceRepository) UpdateAttendance(
	ctx context.Context,
	id string,
	status string,
) error {
	query := `
		UPDATE attendance
		SET
			status = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	result, err := r.db.ExecContext(ctx, query, status, id)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *AttendanceRepository) IsSubjectAssignedToClass(
	ctx context.Context,
	classID string,
	subjectID string,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM class_subjects
			WHERE class_id = ?
			AND subject_id = ?
		)
	`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, classID, subjectID).Scan(&exists)
	return exists, err
}

func (r *AttendanceRepository) IsStudentInClass(
	ctx context.Context,
	studentID string,
	classID string,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM students s
			JOIN sections sec ON s.section_id = sec.id
			WHERE s.id = ?
			AND sec.class_id = ?
		)
	`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, studentID, classID).Scan(&exists)
	return exists, err
}
