package domain

type Group struct {
	ID uint
	Name string
	Description string
	RootSession Session
}
