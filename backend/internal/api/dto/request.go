package dto

type SignUpRequest struct {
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

type SendMsgRequest struct {
	UserId  uint   `json:"user_id"`
	Content string `json:"content"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type InviteUserToGroupRequest struct {
	FromId  uint   `json:"from_id"`
	ToEmail string `json:"to_email"`
}

type UpdateUserRequest struct {
	Name string `json:"name"`
}
