package student

import (
	"context"
	"database/sql"
)

type StudentRepository struct {
	db *sql.DB
}

func NewStudentRepository(db *sql.DB) *StudentRepository {
	return &StudentRepository{
		db: db,
	}
}

const studentSelectQuery = `
	SELECT
		s.id,
		s.user_id,
		u.name,
		u.email,
		u.is_active,
		s.admission_number,
		s.date_of_birth,
		s.gender,
		s.address,
		s.admission_date,
		s.father_name,
		s.mother_name,
		s.guardian_name,
		s.guardian_phone,
		s.guardian_relationship,
		s.section_id,
		sec.name,
		sec.class_id,
		c.name,
		s.created_at,
		s.updated_at
	FROM students s
	JOIN users u ON s.user_id = u.id
	LEFT JOIN sections sec ON s.section_id = sec.id
	LEFT JOIN classes c ON sec.class_id = c.id
`

type scanner interface {
	Scan(dest ...any) error
}

func scanStudent(row scanner) (*Student, error) {
	student := &Student{}
	var isActive int

	err := row.Scan(
		&student.ID,
		&student.UserID,
		&student.Name,
		&student.Email,
		&isActive,
		&student.AdmissionNumber,
		&student.DateOfBirth,
		&student.Gender,
		&student.Address,
		&student.AdmissionDate,
		&student.FatherName,
		&student.MotherName,
		&student.GuardianName,
		&student.GuardianPhone,
		&student.GuardianRelationship,
		&student.SectionID,
		&student.SectionName,
		&student.ClassID,
		&student.ClassName,
		&student.CreatedAt,
		&student.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	student.IsActive = isActive == 1
	return student, nil
}

func (r *StudentRepository) Create(ctx context.Context, student *Student) error {
	query := `
		INSERT INTO students (
			id,
			user_id,
			admission_number,
			date_of_birth,
			gender,
			address,
			admission_date,
			father_name,
			mother_name,
			guardian_name,
			guardian_phone,
			guardian_relationship,
			section_id
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING created_at, updated_at
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		student.ID,
		student.UserID,
		student.AdmissionNumber,
		student.DateOfBirth,
		student.Gender,
		student.Address,
		student.AdmissionDate,
		student.FatherName,
		student.MotherName,
		student.GuardianName,
		student.GuardianPhone,
		student.GuardianRelationship,
		student.SectionID,
	).Scan(
		&student.CreatedAt,
		&student.UpdatedAt,
	)
}

func (r *StudentRepository) GetByID(ctx context.Context, id string) (*Student, error) {
	query := studentSelectQuery + ` WHERE s.id = ?;`
	return scanStudent(r.db.QueryRowContext(ctx, query, id))
}

func (r *StudentRepository) GetByUserID(ctx context.Context, userID string) (*Student, error) {
	query := studentSelectQuery + ` WHERE s.user_id = ?;`
	return scanStudent(r.db.QueryRowContext(ctx, query, userID))
}

func (r *StudentRepository) GetAll(ctx context.Context) ([]Student, error) {
	query := studentSelectQuery + ` ORDER BY s.created_at DESC;`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	students := make([]Student, 0)

	for rows.Next() {
		student, err := scanStudent(rows)
		if err != nil {
			return nil, err
		}
		students = append(students, *student)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return students, nil
}

func (r *StudentRepository) GetByClassID(ctx context.Context, classID string) ([]Student, error) {
	query := studentSelectQuery + ` WHERE sec.class_id = ? ORDER BY sec.name ASC, u.name ASC;`

	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	students := make([]Student, 0)

	for rows.Next() {
		student, err := scanStudent(rows)
		if err != nil {
			return nil, err
		}
		students = append(students, *student)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return students, nil
}

func (r *StudentRepository) Update(ctx context.Context, student *Student) error {
	query := `
		UPDATE students
		SET
			date_of_birth = ?,
			gender = ?,
			address = ?,
			admission_date = ?,
			father_name = ?,
			mother_name = ?,
			guardian_name = ?,
			guardian_phone = ?,
			guardian_relationship = ?,
			section_id = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?;
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		student.DateOfBirth,
		student.Gender,
		student.Address,
		student.AdmissionDate,
		student.FatherName,
		student.MotherName,
		student.GuardianName,
		student.GuardianPhone,
		student.GuardianRelationship,
		student.SectionID,
		student.ID,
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

func (r *StudentRepository) Delete(ctx context.Context, id string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM attendance WHERE student_id = ?;`, id); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM marks WHERE student_id = ?;`, id); err != nil {
		return err
	}

	result, err := tx.ExecContext(ctx, `DELETE FROM students WHERE id = ?;`, id)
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

	return tx.Commit()
}
