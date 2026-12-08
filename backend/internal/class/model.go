package class

type Class struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	NumericLevel int    `json:"numeric_level"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type CreateClassInput struct {
	Name         string `json:"name"`
	NumericLevel int    `json:"numeric_level"`
}

type UpdateClassInput struct {
	Name         string `json:"name"`
	NumericLevel int    `json:"numeric_level"`
}
