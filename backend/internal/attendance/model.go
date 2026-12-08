package attendance

type Attendance struct {
	ID              string `json:"id"`
	StudentID       string `json:"student_id"`
	StudentName     string `json:"student_name,omitempty"`
	AdmissionNumber string `json:"admission_number,omitempty"`
	ClassID         string `json:"class_id"`
	SubjectID       string `json:"subject_id"`
	AttendanceDate  string `json:"attendance_date"`
	Status          string `json:"status"`
	MarkedBy        string `json:"marked_by"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type StudentAttendanceRecord struct {
	ID             string `json:"id"`
	StudentID      string `json:"student_id"`
	ClassID        string `json:"class_id"`
	ClassName      string `json:"class_name"`
	SubjectID      string `json:"subject_id"`
	SubjectName    string `json:"subject_name"`
	SubjectCode    string `json:"subject_code"`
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