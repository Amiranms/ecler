package main

import (
	"time"
)

type User struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name      string    `gorm:"not null;size:255"`
	Email     string    `gorm:"uniqueIndex;not null;size:255"`
	Password  string    `gorm:"not null;size:255"` // have to be hashed
	CreatedAt time.Time `gorm:"autoCreateTime"`

	GroupMembers []GroupMember `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Messages     []Message     `gorm:"foreignKey:UserID;constraint:OnDelete:SET NULL"`
	Materials    []Material    `gorm:"foreignKey:AuthorID;constraint:OnDelete:SET NULL"`
}

type Group struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string    `gorm:"not null;size:255"`
	Description string    `gorm:"type:text"`
	SessionID   string    `gorm:"type:uuid;uniqueIndex;not null"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`

	Session RootSession   `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
	Members []GroupMember `gorm:"foreignKey:GroupID;constraint:OnDelete:CASCADE"`
}

type GroupMember struct {
	ID         string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID     string    `gorm:"type:uuid;not null;index"`
	GroupID    string    `gorm:"type:uuid;not null;index"`
	IsOwner    bool      `gorm:"default:false;not null"`
	Role       string    `gorm:"type:varchar(50);not null;default:'member'"`
	Permission string    `gorm:"type:varchar(50);not null;default:'read'"`
	JoinedAt   time.Time `gorm:"autoCreateTime;not null"`

	User  User  `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Group Group `gorm:"foreignKey:GroupID;constraint:OnDelete:CASCADE"`
}

type RootSession struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

type Chat struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID string    `gorm:"type:uuid;uniqueIndex;not null"` // 1 to 1 в MVP
	CreatedAt time.Time `gorm:"autoCreateTime"`

	Session  RootSession `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
	Messages []Message   `gorm:"foreignKey:ChatID;constraint:OnDelete:CASCADE"`
}

type MessageMode string

const (
	MessageModeChat    MessageMode = "chat"
	MessageModeQuiz    MessageMode = "quiz"
	MessageModeRoadmap MessageMode = "roadmap"
)

type Message struct {
	ID        string      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ChatID    string      `gorm:"type:uuid;not null;index"`
	UserID    *string     `gorm:"type:uuid;index"`
	Content   string      `gorm:"type:text;not null"`
	Mode      MessageMode `gorm:"type:varchar(20);not null;default:'chat';check:mode IN ('chat','quiz','roadmap')"`
	CreatedAt time.Time   `gorm:"autoCreateTime;not null"`

	Chat      Chat       `gorm:"foreignKey:ChatID;constraint:OnDelete:CASCADE"`
	User      *User      `gorm:"foreignKey:UserID;constraint:OnDelete:SET NULL"`
	Materials []Material `gorm:"foreignKey:MessageID;constraint:OnDelete:CASCADE"`
}

type MaterialAttachmentType string

const (
	MaterialAttachedToMessage MaterialAttachmentType = "message"
	MaterialAttachedToSession MaterialAttachmentType = "session"
)

type Material struct {
	ID         string                 `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MessageID  *string                `gorm:"type:uuid;index"`
	SessionID  *string                `gorm:"type:uuid;index"`
	AttachedTo MaterialAttachmentType `gorm:"type:varchar(20);not null;check:attached_to IN ('message','session')"`
	AuthorID   string                 `gorm:"type:uuid;not null;index"`
	FilePath   string                 `gorm:"not null;size:500"`
	CreatedAt  time.Time              `gorm:"autoCreateTime;not null"`

	Message *Message     `gorm:"foreignKey:MessageID;constraint:OnDelete:CASCADE"`
	Session *RootSession `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
	Author  User         `gorm:"foreignKey:AuthorID;constraint:OnDelete:SET NULL"`
}
