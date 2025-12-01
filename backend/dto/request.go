package dto

type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateChatRequest struct {
	GroupId uint `json:"group_id"`
}

type CreateGroupRequest struct {
	Email string `json:"email"`
}
