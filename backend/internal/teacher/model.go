package teacher

type Teacher struct {
	ID             string  `json:"id"`
	UserID         string  `json:"user_id"`
	Name           string  `json:"name"`
	Email          string  `json:"email"`
	IsActive       bool    `json:"is_active"`
	EmployeeNumber string  `json:"employee_number"`
	DateOfBirth    *string `json:"date_of_birth"`
	Gender         *string `json:"gender"`
	Address        *string `json:"address"`
	HireDate       string  `json:"hire_date"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

type CreateTeacherInput struct {
	UserID         string  `json:"user_id"`
	EmployeeNumber string  `json:"employee_number"`
	DateOfBirth    *string `json:"date_of_birth"`
	Gender         *string `json:"gender"`
	Address        *string `json:"address"`
	HireDate       string  `json:"hire_date"`
}

type UpdateTeacherInput struct {
	DateOfBirth *string `json:"date_of_birth"`
	Gender      *string `json:"gender"`
	Address     *string `json:"address"`
	HireDate    string  `json:"hire_date"`
}
