
package attendance

type Attendance struct {
	ID             string `json:"id"`
	StudentID      string `json:"student_id"`
	ClassID        string `json:"class_id"`
	SubjectID      string `json:"subject_id"`
	AttendanceDate string `json:"attendance_date"`
	Status         string `json:"status"`
	MarkedBy       string `json:"marked_by"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type MarkAttendanceInput struct {
	StudentID      string `json:"student_id"`
	ClassID        string `json:"class_id"`
	SubjectID      string `json:"subject_id"`
	AttendanceDate string `json:"attendance_date"`
	Status         string `json:"status"`
	MarkedBy       string `json:"-"`
}

type UpdateAttendanceInput struct {
	Status string `json:"status"`
}
