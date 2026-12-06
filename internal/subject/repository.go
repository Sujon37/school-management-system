
package subject

import (
	"context"
	"database/sql"
)

type SubjectRepository struct {
	db *sql.DB
}

func NewSubjectRepository(db *sql.DB) *SubjectRepository {
	return &SubjectRepository{
		db: db,
	}
}

func (r *SubjectRepository) Create(ctx context.Context, subject *Subject) error {
	query := `
		INSERT INTO subjects (
			id,
			name,
			code
		)
		VALUES (?, ?, ?)
		RETURNING created_at, updated_at
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		subject.ID,
		subject.Name,
		subject.Code,
	).Scan(
		&subject.CreatedAt,
		&subject.UpdatedAt,
	)
}

func (r *SubjectRepository) GetByID(ctx context.Context, id string) (*Subject, error) {
	query := `
		SELECT
			id,
			name,
			code,
			created_at,
			updated_at
		FROM subjects
		WHERE id = ?
	`

	var subject Subject

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&subject.ID,
		&subject.Name,
		&subject.Code,
		&subject.CreatedAt,
		&subject.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &subject, nil
}

func (r *SubjectRepository) GetAll(ctx context.Context) ([]Subject, error) {
	query := `
		SELECT
			id,
			name,
			code,
			created_at,
			updated_at
		FROM subjects
		ORDER BY name
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subjects := make([]Subject, 0)

	for rows.Next() {
		var subject Subject

		err := rows.Scan(
			&subject.ID,
			&subject.Name,
			&subject.Code,
			&subject.CreatedAt,
			&subject.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		subjects = append(subjects, subject)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return subjects, nil
}

func (r *SubjectRepository) Update(ctx context.Context, subject *Subject) error {
	query := `
		UPDATE subjects
		SET
			name = ?,
			code = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		subject.Name,
		subject.Code,
		subject.ID,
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

func (r *SubjectRepository) Delete(ctx context.Context, id string) error {
	query := `
		DELETE FROM subjects
		WHERE id = ?
	`

	result, err := r.db.ExecContext(ctx, query, id)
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
