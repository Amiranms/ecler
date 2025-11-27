package models

import (
	"time"

	"gorm.io/gorm"
)

type TestUser struct {
	gorm.Model
	Name string
}

type TestPost2 struct {
	gorm.Model
	UserId   int      `gorm:"not null"`
	TestUser TestUser `gorm:"foreignKey:UserId;references:ID"`
}

type User struct {
	gorm.Model
	Name      string    `gorm:"not null;size:255"`
	Email     string    `gorm:"uniqueIndex;not null;size:255"`
	Password  string    `gorm:"not null;size:255"` // TODO: have to be hashed
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

type Group struct {
	gorm.Model
	Name        string `gorm:"not null;size:255"`
	Description string `gorm:"type:text"`
	SessionID   string `gorm:"type:uuid;uniqueIndex;not null"`

	Session RootSession `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
}

type GroupMember struct {
	gorm.Model
	UserID     string `gorm:"type:uuid;not null;index"`
	GroupID    string `gorm:"type:uuid;not null;index"`
	IsOwner    bool   `gorm:"default:false;not null"`
	Role       string `gorm:"type:varchar(50);not null;default:'member'"`
	Permission string `gorm:"type:varchar(50);not null;default:'read'"`

	User  User  `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Group Group `gorm:"foreignKey:GroupID;constraint:OnDelete:CASCADE"`
}

type RootSession struct {
	gorm.Model
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

type Chat struct {
	gorm.Model
	SessionID string `gorm:"type:uuid;uniqueIndex;not null"` // 1 to 1 в MVP

	Session RootSession `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
}

type MessageMode string

const (
	MessageModeChat    MessageMode = "chat"
	MessageModeQuiz    MessageMode = "quiz"
	MessageModeRoadmap MessageMode = "roadmap"
)

type Message struct {
	gorm.Model
	ChatID  string      `gorm:"type:uuid;not null;index"`
	UserID  *string     `gorm:"type:uuid;index"`
	Content string      `gorm:"type:text;not null"`
	Mode    MessageMode `gorm:"type:varchar(20);not null;default:'chat';check:mode IN ('chat','quiz','roadmap')"`

	Chat Chat  `gorm:"foreignKey:ChatID;constraint:OnDelete:CASCADE"`
	User *User `gorm:"foreignKey:UserID;constraint:OnDelete:SET NULL"`
}

type MaterialAttachmentType string

const (
	MaterialAttachedToMessage MaterialAttachmentType = "message"
	MaterialAttachedToSession MaterialAttachmentType = "session"
)

type Material struct {
	gorm.Model
	MessageID  *string                `gorm:"type:uuid;index"`
	SessionID  *string                `gorm:"type:uuid;index"`
	AttachedTo MaterialAttachmentType `gorm:"type:varchar(20);not null;check:attached_to IN ('message','session')"`
	AuthorID   string                 `gorm:"type:uuid;not null;index"`
	FilePath   string                 `gorm:"not null;size:500"`

	Message *Message     `gorm:"foreignKey:MessageID;constraint:OnDelete:CASCADE"`
	Session *RootSession `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
	Author  User         `gorm:"foreignKey:AuthorID;constraint:OnDelete:SET NULL"`
}
