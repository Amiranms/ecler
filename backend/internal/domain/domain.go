package domain

import "time"

type Chat struct {
	ID       uint
	Owner    Group
	Messages []Message
}

type Group struct {
	ID          uint
	Name        string
	Description string
	RootSession Session
}

type Material struct {
	ID         uint
	MessageID  *uint
	SessionID  *uint
	AttachedTo string
	AuthorID   uint
	FilePath   string
}

type MessageMode string

type MessageContent string

type Message struct {
	ID      uint
	ChatID  uint
	UserID  uint
	Content MessageContent
	Mode    MessageMode
}

// MODE
// const (
// 	MessageModeChat    MessageMode = "chat"
// 	MessageModeQuiz    MessageMode = "quiz"
// 	MessageModeRoadmap MessageMode = "roadmap"
// )

type Session struct {
	ID uint
}

type User struct {
	ID        uint
	Name      string
	Password  string
	Email     string
	RootGroup Group
	Groups    []Group
}

type AuthSession struct {
	ID          uint
	UserID      uint
	RefreshHash string
	ExpiresAt   time.Time
	UserAgent   string
	IPAddress   string
}


type GroupInvitation struct {
	ID           uint
	GroupID      uint
	InviterID    uint
	InviteeEmail string
}
