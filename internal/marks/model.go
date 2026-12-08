package marks

type Mark struct {
	ID              string  `json:"id"`
	StudentID       string  `json:"student_id"`
	StudentName     string  `json:"student_name,omitempty"`
	AdmissionNumber string  `json:"admission_number,omitempty"`
	ExamID          string  `json:"exam_id"`
	MarksObtained   float64 `json:"marks_obtained"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

type StudentMarkRecord struct {
	ID            string  `json:"id"`
	ExamID        string  `json:"exam_id"`
	ExamName      string  `json:"exam_name"`
	ExamDate      string  `json:"exam_date"`
	TotalMarks    float64 `json:"total_marks"`
	MarksObtained float64 `json:"marks_obtained"`
	ClassID       string  `json:"class_id"`
	ClassName     string  `json:"class_name"`
	SubjectID     string  `json:"subject_id"`
	SubjectName   string  `json:"subject_name"`
	SubjectCode   string  `json:"subject_code"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

type CreateMarkInput struct {
	StudentID     string  `json:"student_id"`
	ExamID        string  `json:"exam_id"`
	MarksObtained float64 `json:"marks_obtained"`
}

type UpdateMarkInput struct {
	MarksObtained float64 `json:"marks_obtained"`
}
