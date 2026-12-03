package types

type Student struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	Age           int    `json:"age"`
	FatherName    string `json:"father_name"`
	MotherName    string `json:"mother_name"`
	GuardianPhone string `json:"guardian_phone"`
}

type CreateStudentRequest struct {
	Name          string `json:"name"`
	Email         string `json:"email"`
	Age           int    `json:"age"`
	FatherName    string `json:"father_name"`
	MotherName    string `json:"mother_name"`
	GuardianPhone string `json:"guardian_phone"`
}
