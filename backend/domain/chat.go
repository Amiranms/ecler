package domain

type Chat struct {
	ID       uint
	Owner    Group
	Messages []Message
}
