package marks

type Mark struct {
    ID            string  `json:"id"`
    StudentID     string  `json:"student_id"`
    ExamID        string  `json:"exam_id"`
    MarksObtained float64 `json:"marks_obtained"`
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
