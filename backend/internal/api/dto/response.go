package dto

import "ecler.com/m/internal/domain"

type CreatedUserResponse struct {
	Status string `json:"status"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

type CreatedChatResponse struct {
	Status string `json:"status"`
	ChatId uint   `json:"chat_id"`
}

type ChatsResponse struct {
	Status string        `json:"status"`
	Chats  []domain.Chat `json:"chats"`
}

type ChatResponse struct {
	Status string      `json:"status"`
	Chat   domain.Chat `json:"chat"`
}

type GroupsResponse struct {
	Status string         `json:"status"`
	Groups []domain.Group `json:"groups"`
}

type CreatedGroupResponse struct {
	Status string       `json:"status"`
	Group  domain.Group `json:"group"`
}

type GroupResponse struct {
	Status string       `json:"status"`
	Group  domain.Group `json:"group"`
}

type GroupMembersResponse struct {
	Status  string        `json:"status"`
	Members []domain.User `json:"members"`
}

type ChatHistoryResponse struct {
	Status   string           `json:"status"`
	ChatId   uint             `json:"chat_id"`
	Messages []domain.Message `json:"messages"`
}

type LoginResponse struct {
	Status string `json:"status"`
	Token  string `json:"token"`
}

type RefreshResponse struct {
	Status string `json:"status"`
	Token  string `json:"token"`
}
