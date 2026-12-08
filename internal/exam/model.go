package exam

type Exam struct {
	ID          string  `json:"id"`
	ClassID     string  `json:"class_id"`
	ClassName   string  `json:"class_name,omitempty"`
	SubjectID   string  `json:"subject_id"`
	SubjectName string  `json:"subject_name,omitempty"`
	SubjectCode string  `json:"subject_code,omitempty"`
	Name        string  `json:"name"`
	ExamDate    string  `json:"exam_date"`
	TotalMarks  float64 `json:"total_marks"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type CreateExamInput struct {
	ClassID    string  `json:"class_id"`
	SubjectID  string  `json:"subject_id"`
	Name       string  `json:"name"`
	ExamDate   string  `json:"exam_date"`
	TotalMarks float64 `json:"total_marks"`
}

type UpdateExamInput struct {
	Name       string  `json:"name"`
	ExamDate   string  `json:"exam_date"`
	TotalMarks float64 `json:"total_marks"`
}
