package repository

import "ecler.com/m/internal/models"

type ChatGroupMessages struct {
	models.Chat
	GroupID          uint
	GroupName        string
	GroupDescription string
	SessionID        uint
	MessageID        *uint
	MessageChatID    *uint
	MessageUserID    *uint
	MessageContent   *string
	MessageMode      *string
}
