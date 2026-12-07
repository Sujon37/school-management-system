package class_subject

type ClassSubject struct {
	ClassID   string `json:"class_id"`
	SubjectID string `json:"subject_id"`
	CreatedAt string `json:"created_at"`
}

type AssignSubjectInput struct {
	ClassID   string `json:"class_id"`
	SubjectID string `json:"subject_id"`
}
