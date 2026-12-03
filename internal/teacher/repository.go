
package teacher

import (
	"context"
	"database/sql"
)

type TeacherRepository struct {
	db *sql.DB
}

func NewTeacherRepository(db *sql.DB) *TeacherRepository {
	return &TeacherRepository{
		db: db,
	}
}

func (r *TeacherRepository) Create(ctx context.Context, teacher *Teacher) error {
	query := `
		INSERT INTO teachers (
			id,
			user_id,
			employee_number,
			date_of_birth,
			gender,
			address,
			hire_date
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		teacher.ID,
		teacher.UserID,
		teacher.EmployeeNumber,
		teacher.DateOfBirth,
		teacher.Gender,
		teacher.Address,
		teacher.HireDate,
	)

	return err
}

func (r *TeacherRepository) GetByID(ctx context.Context, id string) (*Teacher, error) {
	query := `
		SELECT
			id,
			user_id,
			employee_number,
			date_of_birth,
			gender,
			address,
			hire_date,
			created_at,
			updated_at
		FROM teachers
		WHERE id = ?
	`

	var teacher Teacher

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&teacher.ID,
		&teacher.UserID,
		&teacher.EmployeeNumber,
		&teacher.DateOfBirth,
		&teacher.Gender,
		&teacher.Address,
		&teacher.HireDate,
		&teacher.CreatedAt,
		&teacher.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &teacher, nil
}

func (r *TeacherRepository) GetAll(ctx context.Context) ([]Teacher, error) {
	query := `
		SELECT
			id,
			user_id,
			employee_number,
			date_of_birth,
			gender,
			address,
			hire_date,
			created_at,
			updated_at
		FROM teachers
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teachers := make([]Teacher, 0)

	for rows.Next() {
		var teacher Teacher

		err := rows.Scan(
			&teacher.ID,
			&teacher.UserID,
			&teacher.EmployeeNumber,
			&teacher.DateOfBirth,
			&teacher.Gender,
			&teacher.Address,
			&teacher.HireDate,
			&teacher.CreatedAt,
			&teacher.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		teachers = append(teachers, teacher)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return teachers, nil
}

func (r *TeacherRepository) Update(ctx context.Context, teacher *Teacher) error {
	query := `
		UPDATE teachers
		SET
			date_of_birth = ?,
			gender = ?,
			address = ?,
			hire_date = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		teacher.DateOfBirth,
		teacher.Gender,
		teacher.Address,
		teacher.HireDate,
		teacher.ID,
	)

	return err
}

func (r *TeacherRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM teachers WHERE id = ?`

	_, err := r.db.ExecContext(ctx, query, id)

	return err
}
