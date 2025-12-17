package service

import (
	"context"
	"fmt"

	"ecler.com/m/internal/domain"
)

type Repository interface {
	CreateUser(context.Context, domain.User) (domain.User, error)
	GetUser(context.Context, string) (domain.User, error)
	GetUserByID(context.Context, uint) (domain.User, error)
	UpdateUser(context.Context, domain.User) error
	CreateAuthSession(context.Context, domain.AuthSession) (domain.AuthSession, error)
	UpdateAuthSessionRefreshToken(context.Context, string, string) (domain.AuthSession, error)
	CreateRootSession(context.Context) (domain.Session, error)
	RevokeSession(context.Context, domain.AuthSession) error

	MakeUserRoot(context.Context, domain.Group, domain.User) error
	GetGroupById(context.Context, uint) (domain.Group, error) // duplication with GetGroup

	CreateChat(context.Context, domain.Chat) (domain.Chat, error)
	Chats(context.Context) ([]domain.Chat, error)
	Chat(context.Context, uint) (domain.Chat, error)
	DeleteChat(context.Context, uint) error

	GetChatHistory(context.Context, uint) ([]domain.Message, error)
	SendMsg(context.Context, domain.Message) error

	CreateGroup(context.Context, domain.Group) (domain.Group, error)
	GetGroups(context.Context) ([]domain.Group, error)
	GetGroup(context.Context, uint) (domain.Group, error)
	DeleteGroup(context.Context, uint) error
	InviteUser(context.Context, domain.GroupInvitation) error
	AcceptInvitation(context.Context, domain.GroupInvitation) error

	GetGroupMembers(context.Context, uint) ([]domain.User, error)
	DeleteUser(context.Context, uint) error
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
	createdUser, err := s.r.CreateUser(ctx, user)
	if err != nil {
		return err
	}
	_, err = s.CreateUserRootGroup(ctx, createdUser)
	return err
}

func (s *Service) GetUser(ctx context.Context, email string) (domain.User, error) {
	return s.r.GetUser(ctx, email)
}

func (s *Service) UpdateUserName(ctx context.Context, id uint, name string) (domain.User, error) {
	user, err := s.r.GetUserByID(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("user with id = %v not found: %w", id, err)
	}

	user.Name = name
	if err := s.r.UpdateUser(ctx, user); err != nil {
		return domain.User{}, fmt.Errorf("update user failed: %w", err)
	}

	return user, nil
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

func (s *Service) CreateUserChat(ctx context.Context, userID uint) (domain.Chat, error) {
	// eсли root-chatещe нет, он будет создан
	return s.GetUserRootChat(ctx, userID)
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

func (s *Service) GetUserChats(ctx context.Context, email string) ([]domain.Chat, error) {
	user, err := s.r.GetUser(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("user with email = %v not found: %w", email, err)
	}

	chats, err := s.r.Chats(ctx)
	if err != nil {
		return nil, fmt.Errorf("error while getting chats: %w", err)
	}

	allowedGroupIDs := make(map[uint]struct{}, len(user.Groups))
	for _, g := range user.Groups {
		allowedGroupIDs[g.ID] = struct{}{}
	}

	var userChats []domain.Chat
	for _, chat := range chats {
		if _, ok := allowedGroupIDs[chat.Owner.ID]; ok {
			userChats = append(userChats, chat)
		}
	}
	return userChats, nil
}

func (s *Service) GetUserGroups(ctx context.Context, email string) ([]domain.Group, error) {
	user, err := s.r.GetUser(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("user with email = %v not found: %w", email, err)
	}
	return user.Groups, nil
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

func (s *Service) GetChatHistory(ctx context.Context, chatId uint) ([]domain.Message, error) {
	msgs, err := s.r.GetChatHistory(ctx, chatId)

	if err != nil {
		return nil, fmt.Errorf("error while getting history of chat with id = %v : %w", chatId, err)
	}

	return msgs, nil
}

func (s *Service) GetUserRootChat(ctx context.Context, userID uint) (domain.Chat, error) {
	user, err := s.r.GetUserByID(ctx, userID)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("user with id = %v not found: %w", userID, err)
	}

	if user.RootGroup.ID == 0 {
		return domain.Chat{}, fmt.Errorf("root group for user with id = %v not found", userID)
	}

	chats, err := s.r.Chats(ctx)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("error while getting chats: %w", err)
	}

	for _, chat := range chats {
		if chat.Owner.ID == user.RootGroup.ID {
			return chat, nil
		}
	}

	// Если чата ещё нет — создаём его для root-группы пользователя.
	newChat, err := s.CreateChat(ctx, user.RootGroup.ID)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("failed to create root chat for user with id = %v: %w", userID, err)
	}

	return newChat, nil
}

func (s *Service) GetGroupMembers(ctx context.Context, groupId uint) ([]domain.User, error) {
	members, err := s.r.GetGroupMembers(ctx, groupId)

	if err != nil {
		return nil, fmt.Errorf("error while getting members of group with id = %v : %w", groupId, err)
	}

	return members, nil
}

func (s *Service) SendMsg(ctx context.Context, msg domain.Message) error {
	err := s.allowedToChat(ctx, msg)
	if err != nil {
		return fmt.Errorf("user with id = %v is not allowed to send messages to chat with id = %v: %w", msg.UserID, msg.ChatID, err)
	}

	if err := s.r.SendMsg(ctx, msg); err != nil {
		return fmt.Errorf("error while sending msg of user with id = %v to chat with id = %v: %w", msg.UserID, msg.ChatID, err)
	}
	return nil
}

func (s *Service) Login(ctx context.Context, email, password string) (domain.User, error) {
	user, err := s.r.GetUser(ctx, email)
	if err != nil {
		return domain.User{}, fmt.Errorf("invalid credentials")
	}

	return user, nil
}

func (s *Service) CreateAuthSession(ctx context.Context, ss domain.AuthSession) (domain.AuthSession, error) {
	return s.r.CreateAuthSession(ctx, ss)
}

func (s *Service) UpdateAuthSessionRefreshToken(ctx context.Context, old, new string) (domain.AuthSession, error) {
	return s.r.UpdateAuthSessionRefreshToken(ctx, old, new)
}

func (s *Service) RevokeSession(ctx context.Context, ss domain.AuthSession) error {
	return s.r.RevokeSession(ctx, ss)
}

func (s *Service) InviteUser(ctx context.Context, gi domain.GroupInvitation) error {
	return s.r.InviteUser(ctx, gi)
}

func (s *Service) AcceptInvitation(ctx context.Context, inv domain.GroupInvitation) error {
	return s.r.AcceptInvitation(ctx, inv)
}

func (s *Service) GetUserByID(ctx context.Context, id uint) (domain.User, error) {
	return s.r.GetUserByID(ctx, id)
}

func (s *Service) DeleteUser(ctx context.Context, id uint) error {
	return s.r.DeleteUser(ctx, id)
}

// ------- internal ---------

func (s *Service) allowedToChat(ctx context.Context, msg domain.Message) error {
	chat, err := s.r.Chat(ctx, msg.ChatID)
	if err != nil {
		return fmt.Errorf("chat with id = %v not found: %w", msg.ChatID, err)
	}

	user, err := s.r.GetUserByID(ctx, msg.UserID)
	if err != nil {
		return fmt.Errorf("user with id = %v not found: %w", msg.UserID, err)
	}

	if user.RootGroup.ID == chat.Owner.ID {
		return nil
	}

	members, err := s.r.GetGroupMembers(ctx, chat.Owner.ID)
	if err != nil {
		return fmt.Errorf("failed to get members for group with id = %v: %w", chat.Owner.ID, err)
	}

	for _, m := range members {
		if m.ID == msg.UserID {
			return nil
		}
	}
	return fmt.Errorf("not allowed to send msg")
}

// z ,sk ,kbpjr r njve?
// xnj,s yfgbcfnm xnj-nj rhfcbdjt
// yj gjkexbkjcm jgznm ujdyj
