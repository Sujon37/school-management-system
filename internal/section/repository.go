
package section

import (
	"context"
	"database/sql"
)

type SectionRepository struct {
	db *sql.DB
}

func NewSectionRepository(db *sql.DB) *SectionRepository {
	return &SectionRepository{
		db: db,
	}
}

func (r *SectionRepository) Create(ctx context.Context, section *Section) error {

	query := `
        INSERT INTO sections (
            id,
            class_id,
            name,
            capacity
        )
        VALUES (?, ?, ?, ?)
        RETURNING created_at, updated_at;
    `

	err := r.db.QueryRowContext(
		ctx,
		query,
		section.ID,
		section.ClassID,
		section.Name,
		section.Capacity,
	).Scan(
		&section.CreatedAt,
		&section.UpdatedAt,
	)

	if err != nil {
		return err
	}

	return nil
}

func (r *SectionRepository) GetByID(ctx context.Context, id string) (*Section, error) {

	query := `
        SELECT
            id,
            class_id,
            name,
            capacity,
            created_at,
            updated_at
        FROM sections
        WHERE id = ?;
    `

	row := r.db.QueryRowContext(ctx, query, id)

	section := &Section{}

	err := row.Scan(
		&section.ID,
		&section.ClassID,
		&section.Name,
		&section.Capacity,
		&section.CreatedAt,
		&section.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return section, nil
}

func (r *SectionRepository) GetAll(ctx context.Context) ([]Section, error) {

	query := `
        SELECT
            id,
            class_id,
            name,
            capacity,
            created_at,
            updated_at
        FROM sections
        ORDER BY created_at DESC;
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sections := []Section{}

	for rows.Next() {
		var section Section

		err := rows.Scan(
			&section.ID,
			&section.ClassID,
			&section.Name,
			&section.Capacity,
			&section.CreatedAt,
			&section.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		sections = append(sections, section)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sections, nil
}

func (r *SectionRepository) Update(ctx context.Context, section *Section) error {

	query := `
        UPDATE sections
        SET
            class_id = ?,
            name = ?,
            capacity = ?,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = ?;
    `

	result, err := r.db.ExecContext(
		ctx,
		query,
		section.ClassID,
		section.Name,
		section.Capacity,
		section.ID,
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

func (r *SectionRepository) Delete(ctx context.Context, id string) error {

	query := `
        DELETE FROM sections
        WHERE id = ?;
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
