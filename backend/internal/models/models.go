package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `gorm:"not null;size:255"`
	Email    string `gorm:"uniqueIndex;not null;size:255"`
	Password string `gorm:"not null;size:255"` // TODO: have to be hashed
}

type Group struct {
	gorm.Model
	Name        string `gorm:"not null;size:255"`
	Description string `gorm:"type:text"`
	SessionID   uint   `gorm:"type:uint;uniqueIndex;not null"`

	Session      RootSession   `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
	GroupMembers []GroupMember `gorm:"foreignKey:GroupID;constraint:OnDelete:CASCADE"`
}

type GroupMember struct {
	gorm.Model
	UserID     uint   `gorm:"type:uint;not null;index"`
	GroupID    uint   `gorm:"type:uint;not null;index"`
	IsOwner    bool   `gorm:"default:false;not null"`
	Role       string `gorm:"type:varchar(50);not null;default:'member'"`
	Permission string `gorm:"type:varchar(50);not null;default:'read'"`

	User  User  `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Group Group `gorm:"foreignKey:GroupID;constraint:OnDelete:CASCADE"`
}

type RootSession struct {
	gorm.Model
}

type Chat struct {
	gorm.Model
	SessionID uint `gorm:"type:uint;uniqueIndex;not null"` // 1 to 1 в MVP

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
	ChatID  uint        `gorm:"type:uint;not null;index"`
	UserID  *uint       `gorm:"type:uint;index"`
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
	MessageID  *uint                  `gorm:"type:uint;index"`
	SessionID  *uint                  `gorm:"type:uint;index"`
	AttachedTo MaterialAttachmentType `gorm:"type:varchar(20);not null;check:attached_to IN ('message','session')"`
	AuthorID   uint                   `gorm:"type:uint;not null;index"`
	FilePath   string                 `gorm:"not null;size:500"`

	Message *Message     `gorm:"foreignKey:MessageID;constraint:OnDelete:CASCADE"`
	Session *RootSession `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
	Author  User         `gorm:"foreignKey:AuthorID;constraint:OnDelete:SET NULL"`
}

type AuthSession struct {
	gorm.Model
	UserID      uint   `gorm:"type:uint;index"`
	RefreshHash string `gorm:"not null;size:255"`
	ExpiresAt   time.Time
	RevokedAt   *time.Time

	UserAgent string
	IPAddress string

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}

type InvitationStatus string

const (
	InvitationStatusPending  InvitationStatus = "pending"
	InvitationStatusAccepted InvitationStatus = "accepted"
	InvitationStatusDeclined InvitationStatus = "declined"
)

type GroupInvitation struct {
	gorm.Model
	GroupID      uint             `gorm:"type:uint;not null;index"`
	InviterID    uint             `gorm:"type:uint;not null;index"`
	InviteeEmail string           `gorm:"not null;size:255;index"`
	Status       InvitationStatus `gorm:"type:varchar(20);not null;default:'pending'"`

	Group   Group `gorm:"foreignKey:GroupID;constraint:OnDelete:CASCADE"`
	Inviter User  `gorm:"foreignKey:InviterID;constraint:OnDelete:CASCADE"`
}
