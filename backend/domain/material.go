package domain

type Material struct {
	ID         uint
	MessageID  *uint
	SessionID  *uint
	AttachedTo string
	AuthorID   uint
	FilePath   string
}
