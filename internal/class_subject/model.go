package class_subject

type ClassSubject struct {
	ClassID   string  `json:"class_id"`
	SubjectID string  `json:"subject_id"`
	TeacherID *string `json:"teacher_id"`
	CreatedAt string  `json:"created_at"`
}

type AssignSubjectInput struct {
	ClassID   string  `json:"class_id"`
	SubjectID string  `json:"subject_id"`
	TeacherID *string `json:"teacher_id"`
}

type AssignTeacherInput struct {
	TeacherID *string `json:"teacher_id"`
}

type ClassSubjectDetail struct {
	ClassID     string  `json:"class_id"`
	ClassName   string  `json:"class_name"`
	SubjectID   string  `json:"subject_id"`
	SubjectName string  `json:"subject_name"`
	SubjectCode string  `json:"subject_code"`
	TeacherID   *string `json:"teacher_id"`
	TeacherName *string `json:"teacher_name"`
	CreatedAt   string  `json:"created_at"`
}

type ClassSubjectItem struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Code        string  `json:"code"`
	TeacherID   *string `json:"teacher_id"`
	TeacherName *string `json:"teacher_name"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type TeacherAssignment struct {
	ClassID      string `json:"class_id"`
	ClassName    string `json:"class_name"`
	NumericLevel int    `json:"numeric_level"`
	SubjectID    string `json:"subject_id"`
	SubjectName  string `json:"subject_name"`
	SubjectCode  string `json:"subject_code"`
	CreatedAt    string `json:"created_at"`
}
