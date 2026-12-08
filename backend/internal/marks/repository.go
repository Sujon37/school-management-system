package marks

import (
	"context"
	"database/sql"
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
			m.id,
			m.student_id,
			u.name,
			s.admission_number,
			m.exam_id,
			m.marks_obtained,
			m.created_at,
			m.updated_at
		FROM marks m
		JOIN students s ON m.student_id = s.id
		JOIN users u ON s.user_id = u.id
		WHERE m.id = ?
	`

	mark := &Mark{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&mark.ID,
		&mark.StudentID,
		&mark.StudentName,
		&mark.AdmissionNumber,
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
			m.id,
			m.student_id,
			u.name,
			s.admission_number,
			m.exam_id,
			m.marks_obtained,
			m.created_at,
			m.updated_at
		FROM marks m
		JOIN students s ON m.student_id = s.id
		JOIN users u ON s.user_id = u.id
		WHERE m.exam_id = ?
		ORDER BY u.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	marks := make([]Mark, 0)

	for rows.Next() {
		var mark Mark

		err := rows.Scan(
			&mark.ID,
			&mark.StudentID,
			&mark.StudentName,
			&mark.AdmissionNumber,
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

func (r *MarkRepository) GetMarksByStudentID(ctx context.Context, studentID string) ([]StudentMarkRecord, error) {
	query := `
		SELECT
			m.id,
			m.exam_id,
			e.name,
			e.exam_date,
			e.total_marks,
			m.marks_obtained,
			e.class_id,
			c.name,
			e.subject_id,
			sub.name,
			sub.code,
			m.created_at,
			m.updated_at
		FROM marks m
		JOIN exams e ON m.exam_id = e.id
		JOIN classes c ON e.class_id = c.id
		JOIN subjects sub ON e.subject_id = sub.id
		WHERE m.student_id = ?
		ORDER BY e.exam_date DESC, sub.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := make([]StudentMarkRecord, 0)

	for rows.Next() {
		var rec StudentMarkRecord

		err := rows.Scan(
			&rec.ID,
			&rec.ExamID,
			&rec.ExamName,
			&rec.ExamDate,
			&rec.TotalMarks,
			&rec.MarksObtained,
			&rec.ClassID,
			&rec.ClassName,
			&rec.SubjectID,
			&rec.SubjectName,
			&rec.SubjectCode,
			&rec.CreatedAt,
			&rec.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		records = append(records, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return records, nil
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
