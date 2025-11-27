package service

// в тестах можно мокать Storage обычной
// реализцией через записиь в файл и обратно

type Storage interface {
	Find()
	Add()
	Update()
	Delete()
}

type Service struct {
	storage Storage
}

func (s Service) addUser() {

}
