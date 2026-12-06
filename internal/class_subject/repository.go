package class_subject

import (
	"context"
	"database/sql"

	"github.com/Sujon37/school-management-system/internal/class"
	"github.com/Sujon37/school-management-system/internal/subject"
)

type ClassSubjectRepository struct {
	db *sql.DB
}

func NewClassSubjectRepository(db *sql.DB) *ClassSubjectRepository {
	return &ClassSubjectRepository{
		db: db,
	}
}

func (r *ClassSubjectRepository) AssignSubject(ctx context.Context, assignment *ClassSubject) error {
	query := `
		INSERT INTO class_subjects (
			class_id,
			subject_id
		)
		VALUES (?, ?)
		RETURNING created_at
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		assignment.ClassID,
		assignment.SubjectID,
	).Scan(
		&assignment.CreatedAt,
	)
}

func (r *ClassSubjectRepository) GetSubjectsByClassID(ctx context.Context, classID string) ([]subject.Subject, error) {
	query := `
		SELECT
			s.id,
			s.name,
			s.code,
			s.created_at,
			s.updated_at
		FROM class_subjects cs
		JOIN subjects s ON cs.subject_id = s.id
		WHERE cs.class_id = ?
		ORDER BY s.name
	`

	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subjects := make([]subject.Subject, 0)

	for rows.Next() {
		var sub subject.Subject

		err := rows.Scan(
			&sub.ID,
			&sub.Name,
			&sub.Code,
			&sub.CreatedAt,
			&sub.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		subjects = append(subjects, sub)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return subjects, nil
}

func (r *ClassSubjectRepository) GetClassesBySubjectID(ctx context.Context, subjectID string) ([]class.Class, error) {
	query := `
		SELECT
			c.id,
			c.name,
			c.numeric_level,
			c.created_at,
			c.updated_at
		FROM class_subjects cs
		JOIN classes c ON cs.class_id = c.id
		WHERE cs.subject_id = ?
		ORDER BY c.numeric_level
	`

	rows, err := r.db.QueryContext(ctx, query, subjectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	classes := make([]class.Class, 0)

	for rows.Next() {
		var cls class.Class

		err := rows.Scan(
			&cls.ID,
			&cls.Name,
			&cls.NumericLevel,
			&cls.CreatedAt,
			&cls.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		classes = append(classes, cls)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return classes, nil
}

func (r *ClassSubjectRepository) RemoveSubject(ctx context.Context, classID, subjectID string) error {
	query := `
		DELETE FROM class_subjects
		WHERE class_id = ?
		AND subject_id = ?
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		classID,
		subjectID,
	)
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
