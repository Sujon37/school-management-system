
package subject

type Subject struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Code      string `json:"code"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type CreateSubjectInput struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type UpdateSubjectInput struct {
	Name string `json:"name"`
	Code string `json:"code"`
}