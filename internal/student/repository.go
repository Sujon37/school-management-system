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
    `

	_, err := r.db.ExecContext(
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
	)

	if err != nil {
		return err
	}

	return nil
}

func (r *StudentRepository) GetByID(ctx context.Context, id string) (*Student, error) {

	query := `
        SELECT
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
            section_id,
            created_at,
            updated_at
        FROM students
        WHERE id = ?;
    `

	row := r.db.QueryRowContext(ctx, query, id)

	student := &Student{}

	err := row.Scan(
		&student.ID,
		&student.UserID,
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
		&student.CreatedAt,
		&student.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return student, nil
}

func (r *StudentRepository) GetAll(ctx context.Context) ([]Student, error) {

	query := `
		SELECT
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
			section_id,
			created_at,
			updated_at
		FROM students;
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	students := []Student{}

	for rows.Next() {
		var student Student

		err := rows.Scan(
			&student.ID,
			&student.UserID,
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
			&student.CreatedAt,
			&student.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		students = append(students, student)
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

    _, err := r.db.ExecContext(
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

    return nil
}

func (r *StudentRepository) Delete(ctx context.Context, id string) error {

    query := `
        DELETE FROM students
        WHERE id = ?;
    `

    _, err := r.db.ExecContext(ctx, query, id)

    if err != nil {
        return err
    }

    return nil
}
