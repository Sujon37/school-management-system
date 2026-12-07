package exam

import (
	"context"
	"database/sql"
)

type ExamRepository struct {
	db *sql.DB
}

func NewExamRepository(db *sql.DB) *ExamRepository {
	return &ExamRepository{
		db: db,
	}
}

func (r *ExamRepository) CreateExam(ctx context.Context, exam *Exam) error {
	query := `
		INSERT INTO exams (
			id,
			class_id,
			subject_id,
			name,
			exam_date,
			total_marks
		)
		VALUES (?, ?, ?, ?, ?, ?)
		RETURNING created_at, updated_at
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		exam.ID,
		exam.ClassID,
		exam.SubjectID,
		exam.Name,
		exam.ExamDate,
		exam.TotalMarks,
	).Scan(
		&exam.CreatedAt,
		&exam.UpdatedAt,
	)
}

func (r *ExamRepository) GetExamByID(
	ctx context.Context,
	id string,
) (*Exam, error) {
	query := `
		SELECT
			id,
			class_id,
			subject_id,
			name,
			exam_date,
			total_marks,
			created_at,
			updated_at
		FROM exams
		WHERE id = ?
	`

	var exam Exam

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&exam.ID,
		&exam.ClassID,
		&exam.SubjectID,
		&exam.Name,
		&exam.ExamDate,
		&exam.TotalMarks,
		&exam.CreatedAt,
		&exam.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &exam, nil
}

func (r *ExamRepository) GetExamsByClass(
	ctx context.Context,
	classID string,
) ([]Exam, error) {
	query := `
		SELECT
			id,
			class_id,
			subject_id,
			name,
			exam_date,
			total_marks,
			created_at,
			updated_at
		FROM exams
		WHERE class_id = ?
		ORDER BY exam_date DESC
	`

	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exams []Exam

	for rows.Next() {
		var exam Exam

		err := rows.Scan(
			&exam.ID,
			&exam.ClassID,
			&exam.SubjectID,
			&exam.Name,
			&exam.ExamDate,
			&exam.TotalMarks,
			&exam.CreatedAt,
			&exam.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		exams = append(exams, exam)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exams, nil
}

func (r *ExamRepository) UpdateExam(
	ctx context.Context,
	id string,
	input UpdateExamInput,
) error {
	query := `
		UPDATE exams
		SET
			name = ?,
			exam_date = ?,
			total_marks = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		input.Name,
		input.ExamDate,
		input.TotalMarks,
		id,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *ExamRepository) DeleteExam(
	ctx context.Context,
	id string,
) error {
	query := `DELETE FROM exams WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}


func (r *ExamRepository) IsSubjectAssignedToClass(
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

