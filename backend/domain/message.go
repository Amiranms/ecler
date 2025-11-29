package domain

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
