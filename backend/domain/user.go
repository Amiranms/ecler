package domain

type User struct {
	ID        uint
	Name      string
	Password  string
	Email     string
	RootGroup Group
	Groups    []Group
}
