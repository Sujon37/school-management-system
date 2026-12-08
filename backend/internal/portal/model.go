package portal

import (
	"github.com/Sujon37/school-management-system/internal/attendance"
	"github.com/Sujon37/school-management-system/internal/marks"
)

type ExamDetail struct {
	ID          string  `json:"id"`
	ClassID     string  `json:"class_id"`
	ClassName   string  `json:"class_name"`
	SubjectID   string  `json:"subject_id"`
	SubjectName string  `json:"subject_name"`
	SubjectCode string  `json:"subject_code"`
	Name        string  `json:"name"`
	ExamDate    string  `json:"exam_date"`
	TotalMarks  float64 `json:"total_marks"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type AttendanceSummary struct {
	TotalClasses int     `json:"total_classes"`
	Present      int     `json:"present"`
	Absent       int     `json:"absent"`
	Percentage   float64 `json:"percentage"`
}

type StudentAttendanceResponse struct {
	Summary AttendanceSummary                    `json:"summary"`
	Records []attendance.StudentAttendanceRecord `json:"records"`
}

type MarksSummary struct {
	TotalExams    int     `json:"total_exams"`
	TotalMarks    float64 `json:"total_marks"`
	ObtainedMarks float64 `json:"obtained_marks"`
	Percentage    float64 `json:"percentage"`
}

type StudentMarksResponse struct {
	Summary MarksSummary              `json:"summary"`
	Records []marks.StudentMarkRecord `json:"records"`
}

type TodayAttendanceStats struct {
	Date    string `json:"date"`
	Total   int    `json:"total"`
	Present int    `json:"present"`
	Absent  int    `json:"absent"`
}

type AdminDashboard struct {
	TotalStudents   int                  `json:"total_students"`
	TotalTeachers   int                  `json:"total_teachers"`
	TotalClasses    int                  `json:"total_classes"`
	TotalSections   int                  `json:"total_sections"`
	TotalSubjects   int                  `json:"total_subjects"`
	UpcomingExams   int                  `json:"upcoming_exams"`
	TodayAttendance TodayAttendanceStats `json:"today_attendance"`
}

type TeacherDashboard struct {
	TeacherID        string `json:"teacher_id"`
	TeacherName      string `json:"teacher_name"`
	AssignedClasses  int    `json:"assigned_classes"`
	AssignedSubjects int    `json:"assigned_subjects"`
	TotalStudents    int    `json:"total_students"`
	UpcomingExams    int    `json:"upcoming_exams"`
}

type StudentDashboard struct {
	StudentID     string            `json:"student_id"`
	StudentName   string            `json:"student_name"`
	ClassID       *string           `json:"class_id"`
	ClassName     *string           `json:"class_name"`
	SectionID     *string           `json:"section_id"`
	SectionName   *string           `json:"section_name"`
	TotalSubjects int               `json:"total_subjects"`
	UpcomingExams int               `json:"upcoming_exams"`
	Attendance    AttendanceSummary `json:"attendance"`
	Marks         MarksSummary      `json:"marks"`
}
