package student

type Student struct {
	ID              string  `json:"id"`
	UserID          string  `json:"user_id"`
	Name            string  `json:"name"`
	Email           string  `json:"email"`
	IsActive        bool    `json:"is_active"`
	AdmissionNumber string  `json:"admission_number"`
	SectionID       *string `json:"section_id"`
	SectionName     *string `json:"section_name"`
	ClassID         *string `json:"class_id"`
	ClassName       *string `json:"class_name"`
	DateOfBirth     *string `json:"date_of_birth"`
	Gender          *string `json:"gender"`
	Address         *string `json:"address"`
	AdmissionDate   string  `json:"admission_date"`

	FatherName           *string `json:"father_name"`
	MotherName           *string `json:"mother_name"`
	GuardianName         *string `json:"guardian_name"`
	GuardianPhone        *string `json:"guardian_phone"`
	GuardianRelationship *string `json:"guardian_relationship"`

	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type CreateStudentInput struct {
	UserID               string  `json:"user_id"`
	AdmissionNumber      string  `json:"admission_number"`
	SectionID            *string `json:"section_id"`
	DateOfBirth          *string `json:"date_of_birth"`
	Gender               *string `json:"gender"`
	Address              *string `json:"address"`
	AdmissionDate        string  `json:"admission_date"`
	FatherName           *string `json:"father_name"`
	MotherName           *string `json:"mother_name"`
	GuardianName         *string `json:"guardian_name"`
	GuardianPhone        *string `json:"guardian_phone"`
	GuardianRelationship *string `json:"guardian_relationship"`
}

type UpdateStudentInput struct {
	SectionID            *string `json:"section_id"`
	DateOfBirth          *string `json:"date_of_birth"`
	Gender               *string `json:"gender"`
	Address              *string `json:"address"`
	AdmissionDate        string  `json:"admission_date"`
	FatherName           *string `json:"father_name"`
	MotherName           *string `json:"mother_name"`
	GuardianName         *string `json:"guardian_name"`
	GuardianPhone        *string `json:"guardian_phone"`
	GuardianRelationship *string `json:"guardian_relationship"`
}
