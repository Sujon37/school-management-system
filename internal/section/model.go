
package section

type Section struct {
	ID        string `json:"id"`
	ClassID   string `json:"class_id"`
	Name      string `json:"name"`
	Capacity  int    `json:"capacity"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type CreateSectionInput struct {
	ClassID  string `json:"class_id"`
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
}

type UpdateSectionInput struct {
	ClassID  string `json:"class_id"`
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
}
