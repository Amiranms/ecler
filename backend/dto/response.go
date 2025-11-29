package dto

type CreatedUserResponse struct {
	Status string `json:"status"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

type CreatedChatResponse struct {
	Status string `json:"status"`
	ChatId uint   `json:"chat_id"`
}
