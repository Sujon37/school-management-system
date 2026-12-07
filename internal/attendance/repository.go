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

	var markedBy interface{}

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
			id,
			student_id,
			class_id,
			subject_id,
			attendance_date,
			status,
			marked_by,
			created_at,
			updated_at
		FROM attendance
		WHERE id = ?
	`

	var attendance Attendance
	var markedBy sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&attendance.ID,
		&attendance.StudentID,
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
			id,
			student_id,
			class_id,
			subject_id,
			attendance_date,
			status,
			marked_by,
			created_at,
			updated_at
		FROM attendance
		WHERE class_id = ?
		AND subject_id = ?
		AND attendance_date = ?
		ORDER BY student_id
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		classID,
		subjectID,
		date,
	)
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

	err := r.db.QueryRowContext(
		ctx,
		query,
		classID,
		subjectID,
	).Scan(&exists)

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
			JOIN sections sec
				ON s.section_id = sec.id
			WHERE s.id = ?
			AND sec.class_id = ?
		)
	`

	var exists bool

	err := r.db.QueryRowContext(
		ctx,
		query,
		studentID,
		classID,
	).Scan(&exists)

	return exists, err
}
