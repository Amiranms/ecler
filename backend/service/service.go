package service

import (
	"context"
	"fmt"

	"ecler.com/m/domain"
)

// в тестах можно мокать Storage обычной
// реализцией через записиь в файл и обратно
type Repository interface {
	CreateUser(context.Context, domain.User) (domain.User, error)
	GetUser(context.Context, string) (domain.User, error)

	CreateRootSession(context.Context) (domain.Session, error)
	MakeUserRoot(context.Context, domain.Group, domain.User) error
	GetGroupById(context.Context, uint) (domain.Group, error) // duplication with GetGroup 

	CreateChat(context.Context, domain.Chat) (domain.Chat, error)
	Chats(context.Context) ([]domain.Chat, error)
	Chat(context.Context, uint) (domain.Chat, error)
	DeleteChat(context.Context, uint) error

	CreateGroup(context.Context, domain.Group) (domain.Group, error)
	GetGroups(context.Context) ([]domain.Group, error)
	GetGroup(context.Context, uint) (domain.Group, error)
	DeleteGroup(context.Context, uint) error
}

type Service struct {
	r Repository
}

func NewService(r Repository) *Service {
	return &Service{
		r: r,
	}
}
func (s *Service) CreateUser(ctx context.Context, user domain.User) error {
	// важно, при создании пользователя также необходимо создать группу
	// это будет рутовая группая пользака. К ней будет привязана также сессия

	createdUser, err := s.r.CreateUser(ctx, user)
	if err != nil {
		return err
	}
	// TODO: здесь теоретически возможна ситуация, что пользак остался без рутовой сессии
	_, err = s.CreateUserRootGroup(ctx, createdUser)
	return err
}

func (s *Service) CreateUserRootGroup(ctx context.Context, user domain.User) (domain.Group, error) {
	sess, err := s.r.CreateRootSession(ctx)
	if err != nil {
		return domain.Group{}, fmt.Errorf("session creation failed:%w", err)
	}
	gname := user.Name + "-root-group"
	g := domain.Group{
		Name:        gname,
		RootSession: sess,
	}
	createdGroup, err := s.r.CreateGroup(ctx, g)
	if err != nil {
		return domain.Group{}, fmt.Errorf("root group creation failed:%w", err)
	}

	err = s.r.MakeUserRoot(ctx, createdGroup, user)
	if err != nil {
		return domain.Group{}, fmt.Errorf("add user root group failed:%w", err)
	}

	return createdGroup, nil
}

func (s *Service) CreateChat(ctx context.Context, GroupId uint) (domain.Chat, error) {
	g, err := s.r.GetGroupById(ctx, GroupId)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("error while getting group by id:%w", err)
	}
	c := domain.Chat{
		Owner:    g,
		Messages: []domain.Message{},
	}
	newC, err := s.r.CreateChat(ctx, c)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("error while creating chat:%w", err)
	}
	return newC, nil
}

func (s *Service) GetChats(ctx context.Context) ([]domain.Chat, error) {
	chats, err := s.r.Chats(ctx)
	if err != nil {
		return nil, fmt.Errorf("error while getting chats: %w", err)
	}
	return chats, err
}

func (s *Service) GetChat(ctx context.Context, id uint) (domain.Chat, error) {
	chat, err := s.r.Chat(ctx, id)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("error while geting chat with id = %d: %w", id, err)
	}
	return chat, nil
}

func (s *Service) DeleteChat(ctx context.Context, id uint) error {
	err := s.r.DeleteChat(ctx, id)

	if err != nil {
		return err
	}

	return nil
}

func (s *Service) GetGroups(ctx context.Context) ([]domain.Group, error) {
	return s.r.GetGroups(ctx)
}

// TODO: cейчас любая группа для юзера ставит его овнером. Тем временем root группу мы по этому полю определяем.
// нужно разделить и создать новое поле isRoot
func (s *Service) CreateGroup(ctx context.Context, ownerEmail string) (domain.Group, error) {
	user, err := s.r.GetUser(ctx, ownerEmail)
	if err != nil {
		return domain.Group{}, fmt.Errorf("owner user with email = %v not found: %w", ownerEmail, err)
	}

	g, err := s.CreateUserRootGroup(ctx, user)
	if err != nil {
		return domain.Group{}, fmt.Errorf("group creation failed with error: %w", err)
	}
	return g, nil
}

func (s *Service) GetGroup(ctx context.Context, groupId uint) (domain.Group, error) {
	g, err := s.r.GetGroup(ctx, groupId)

	if err != nil {
		return domain.Group{}, fmt.Errorf("group with id = %v not found: %w", groupId, err)
	}

	return g, nil
}

func (s *Service) DeleteGroup(ctx context.Context, groupId uint) error {

	err := s.r.DeleteGroup(ctx, groupId)

	if err != nil {
		return fmt.Errorf("group with id = %v not deletion failed: %w", groupId, err)
	}

	return nil
}
