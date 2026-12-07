package marks

import (
	"context"
	"database/sql"
	"errors"
)

type MarkRepository struct {
	db *sql.DB
}

func NewMarkRepository(db *sql.DB) *MarkRepository {
	return &MarkRepository{
		db: db,
	}
}

func (r *MarkRepository) CreateMark(ctx context.Context, mark *Mark) error {
	query := `
		INSERT INTO marks (
			id,
			student_id,
			exam_id,
			marks_obtained
		)
		VALUES (?, ?, ?, ?)
		RETURNING created_at, updated_at
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		mark.ID,
		mark.StudentID,
		mark.ExamID,
		mark.MarksObtained,
	).Scan(
		&mark.CreatedAt,
		&mark.UpdatedAt,
	)
}

func (r *MarkRepository) GetMarkByID(ctx context.Context, id string) (*Mark, error) {
	query := `
		SELECT
			id,
			student_id,
			exam_id,
			marks_obtained,
			created_at,
			updated_at
		FROM marks
		WHERE id = ?
	`

	mark := &Mark{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&mark.ID,
		&mark.StudentID,
		&mark.ExamID,
		&mark.MarksObtained,
		&mark.CreatedAt,
		&mark.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return mark, nil
}

func (r *MarkRepository) GetMarksByExam(ctx context.Context, examID string) ([]Mark, error) {
	query := `
		SELECT
			id,
			student_id,
			exam_id,
			marks_obtained,
			created_at,
			updated_at
		FROM marks
		WHERE exam_id = ?
		ORDER BY student_id
	`

	rows, err := r.db.QueryContext(ctx, query, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var marks []Mark

	for rows.Next() {
		var mark Mark

		err := rows.Scan(
			&mark.ID,
			&mark.StudentID,
			&mark.ExamID,
			&mark.MarksObtained,
			&mark.CreatedAt,
			&mark.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		marks = append(marks, mark)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return marks, nil
}

func (r *MarkRepository) UpdateMark(ctx context.Context, id string, marksObtained float64) error {
	query := `
		UPDATE marks
		SET
			marks_obtained = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	result, err := r.db.ExecContext(ctx, query, marksObtained, id)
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

func (r *MarkRepository) DeleteMark(ctx context.Context, id string) error {
	query := `DELETE FROM marks WHERE id = ?`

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

var _ = errors.Is
