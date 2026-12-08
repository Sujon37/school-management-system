package class_subject

import (
	"context"
	"database/sql"

	"github.com/Sujon37/school-management-system/internal/class"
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
			subject_id,
			teacher_id
		)
		VALUES (?, ?, ?)
		RETURNING created_at
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		assignment.ClassID,
		assignment.SubjectID,
		assignment.TeacherID,
	).Scan(
		&assignment.CreatedAt,
	)
}

func (r *ClassSubjectRepository) UpdateTeacher(ctx context.Context, classID, subjectID string, teacherID *string) error {
	query := `
		UPDATE class_subjects
		SET teacher_id = ?
		WHERE class_id = ?
		AND subject_id = ?
	`

	result, err := r.db.ExecContext(ctx, query, teacherID, classID, subjectID)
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

func (r *ClassSubjectRepository) GetAll(ctx context.Context) ([]ClassSubjectDetail, error) {
	query := `
		SELECT
			cs.class_id,
			c.name,
			cs.subject_id,
			s.name,
			s.code,
			cs.teacher_id,
			u.name,
			cs.created_at
		FROM class_subjects cs
		JOIN classes c ON cs.class_id = c.id
		JOIN subjects s ON cs.subject_id = s.id
		LEFT JOIN teachers t ON cs.teacher_id = t.id
		LEFT JOIN users u ON t.user_id = u.id
		ORDER BY c.numeric_level ASC, s.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assignments := make([]ClassSubjectDetail, 0)

	for rows.Next() {
		var item ClassSubjectDetail

		err := rows.Scan(
			&item.ClassID,
			&item.ClassName,
			&item.SubjectID,
			&item.SubjectName,
			&item.SubjectCode,
			&item.TeacherID,
			&item.TeacherName,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		assignments = append(assignments, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return assignments, nil
}

func (r *ClassSubjectRepository) GetSubjectsByClassID(ctx context.Context, classID string) ([]ClassSubjectItem, error) {
	query := `
		SELECT
			s.id,
			s.name,
			s.code,
			cs.teacher_id,
			u.name,
			s.created_at,
			s.updated_at
		FROM class_subjects cs
		JOIN subjects s ON cs.subject_id = s.id
		LEFT JOIN teachers t ON cs.teacher_id = t.id
		LEFT JOIN users u ON t.user_id = u.id
		WHERE cs.class_id = ?
		ORDER BY s.name
	`

	rows, err := r.db.QueryContext(ctx, query, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subjects := make([]ClassSubjectItem, 0)

	for rows.Next() {
		var sub ClassSubjectItem

		err := rows.Scan(
			&sub.ID,
			&sub.Name,
			&sub.Code,
			&sub.TeacherID,
			&sub.TeacherName,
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

func (r *ClassSubjectRepository) GetAssignmentsByTeacherID(ctx context.Context, teacherID string) ([]TeacherAssignment, error) {
	query := `
		SELECT
			cs.class_id,
			c.name,
			c.numeric_level,
			cs.subject_id,
			s.name,
			s.code,
			cs.created_at
		FROM class_subjects cs
		JOIN classes c ON cs.class_id = c.id
		JOIN subjects s ON cs.subject_id = s.id
		WHERE cs.teacher_id = ?
		ORDER BY c.numeric_level ASC, s.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, teacherID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assignments := make([]TeacherAssignment, 0)

	for rows.Next() {
		var item TeacherAssignment

		err := rows.Scan(
			&item.ClassID,
			&item.ClassName,
			&item.NumericLevel,
			&item.SubjectID,
			&item.SubjectName,
			&item.SubjectCode,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		assignments = append(assignments, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return assignments, nil
}

func (r *ClassSubjectRepository) IsTeacherAssigned(ctx context.Context, teacherID, classID, subjectID string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM class_subjects
			WHERE class_id = ?
			AND subject_id = ?
			AND teacher_id = ?
		)
	`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, classID, subjectID, teacherID).Scan(&exists)
	return exists, err
}

func (r *ClassSubjectRepository) RemoveSubject(ctx context.Context, classID, subjectID string) error {
	query := `
		DELETE FROM class_subjects
		WHERE class_id = ?
		AND subject_id = ?
	`

	result, err := r.db.ExecContext(ctx, query, classID, subjectID)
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
