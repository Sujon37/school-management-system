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

const teacherSelectQuery = `
	SELECT
		t.id,
		t.user_id,
		u.name,
		u.email,
		u.is_active,
		t.employee_number,
		t.date_of_birth,
		t.gender,
		t.address,
		t.hire_date,
		t.created_at,
		t.updated_at
	FROM teachers t
	JOIN users u ON t.user_id = u.id
`

type scanner interface {
	Scan(dest ...any) error
}

func scanTeacher(row scanner) (*Teacher, error) {
	teacher := &Teacher{}
	var isActive int

	err := row.Scan(
		&teacher.ID,
		&teacher.UserID,
		&teacher.Name,
		&teacher.Email,
		&isActive,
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

	teacher.IsActive = isActive == 1
	return teacher, nil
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
		RETURNING created_at, updated_at
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		teacher.ID,
		teacher.UserID,
		teacher.EmployeeNumber,
		teacher.DateOfBirth,
		teacher.Gender,
		teacher.Address,
		teacher.HireDate,
	).Scan(
		&teacher.CreatedAt,
		&teacher.UpdatedAt,
	)
}

func (r *TeacherRepository) GetByID(ctx context.Context, id string) (*Teacher, error) {
	query := teacherSelectQuery + ` WHERE t.id = ?`
	return scanTeacher(r.db.QueryRowContext(ctx, query, id))
}

func (r *TeacherRepository) GetByUserID(ctx context.Context, userID string) (*Teacher, error) {
	query := teacherSelectQuery + ` WHERE t.user_id = ?`
	return scanTeacher(r.db.QueryRowContext(ctx, query, userID))
}

func (r *TeacherRepository) GetAll(ctx context.Context) ([]Teacher, error) {
	query := teacherSelectQuery + ` ORDER BY t.created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teachers := make([]Teacher, 0)

	for rows.Next() {
		teacher, err := scanTeacher(rows)
		if err != nil {
			return nil, err
		}
		teachers = append(teachers, *teacher)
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

	result, err := r.db.ExecContext(
		ctx,
		query,
		teacher.DateOfBirth,
		teacher.Gender,
		teacher.Address,
		teacher.HireDate,
		teacher.ID,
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

func (r *TeacherRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM teachers WHERE id = ?`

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
