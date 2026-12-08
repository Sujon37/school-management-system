package class

import (
	"context"
	"database/sql"
)

type ClassRepository struct {
	db *sql.DB
}

func NewClassRepository(db *sql.DB) *ClassRepository {
	return &ClassRepository{
		db: db,
	}
}

func (r *ClassRepository) Create(ctx context.Context, class *Class) error {

	query := `
		INSERT INTO classes (
			id,
			name,
			numeric_level
		)
		VALUES (?, ?, ?)
		RETURNING created_at, updated_at
	`
	err := r.db.QueryRowContext(
		ctx,
		query,
		class.ID,
		class.Name,
		class.NumericLevel,
	).Scan(
		&class.CreatedAt,
		&class.UpdatedAt,
	)

	return err
}

func (r *ClassRepository) GetByID(ctx context.Context, id string) (*Class, error) {

	query := `
		SELECT 
			id, 
			name,
			numeric_level,
			created_at,
			updated_at
		From classes
		Where id = ?
	`

	var class = &Class{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&class.ID,
		&class.Name,
		&class.NumericLevel,
		&class.CreatedAt,
		&class.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return class, nil
}

func (r *ClassRepository) GetAll(ctx context.Context) ([]Class, error) {

	query := `
		SELECT 
			id, 
			name,
			numeric_level,
			created_at,
			updated_at
		FROM classes
		ORDER BY numeric_level ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	classes := make([]Class, 0)

	for rows.Next() {
		var class Class

		err := rows.Scan(
			&class.ID,
			&class.Name,
			&class.NumericLevel,
			&class.CreatedAt,
			&class.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		classes = append(classes, class)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return classes, nil
}

func (r *ClassRepository) Update(ctx context.Context, class *Class) error {
	query := `
        UPDATE classes
        SET
            name = ?,
            numeric_level = ?,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = ?
    `

	result, err := r.db.ExecContext(
		ctx,
		query,
		class.Name,
		class.NumericLevel,
		class.ID,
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

func (r *ClassRepository) Delete(ctx context.Context, id string) error {
	query := `
        DELETE FROM classes
        WHERE id = ?
    `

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
