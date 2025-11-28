package dto

type CreateUserResponse struct {
	Status string `json:"status"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}
