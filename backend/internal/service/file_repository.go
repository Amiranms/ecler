package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"ecler.com/m/internal/domain"
)

type FileRepository struct {
	mu sync.RWMutex

	// In-memory storage
	users        map[uint]domain.User
	usersByEmail map[string]uint
	groups       map[uint]domain.Group
	sessions     map[uint]domain.Session
	chats        map[uint]domain.Chat
	messages     map[uint]domain.Message
	groupMembers map[uint][]domain.User // groupID -> users

	// Auto-increment counters
	nextUserID    uint
	nextGroupID   uint
	nextSessionID uint
	nextChatID    uint
	nextMessageID uint

	// File path for persistence
	filePath string
}

func NewFileRepository(filePath string) *FileRepository {
	repo := &FileRepository{
		users:        make(map[uint]domain.User),
		usersByEmail: make(map[string]uint),
		groups:       make(map[uint]domain.Group),
		sessions:     make(map[uint]domain.Session),
		chats:        make(map[uint]domain.Chat),
		messages:     make(map[uint]domain.Message),
		groupMembers: make(map[uint][]domain.User),
		filePath:     filePath,
	}

	repo.loadFromFile()

	return repo
}

func NewFileRepositoryWithoutPersistence() *FileRepository {
	return &FileRepository{
		users:        make(map[uint]domain.User),
		usersByEmail: make(map[string]uint),
		groups:       make(map[uint]domain.Group),
		sessions:     make(map[uint]domain.Session),
		chats:        make(map[uint]domain.Chat),
		messages:     make(map[uint]domain.Message),
		groupMembers: make(map[uint][]domain.User),
		filePath:     "",
	}
}

type fileStorage struct {
	Users         map[uint]domain.User    `json:"users"`
	UsersByEmail  map[string]uint         `json:"users_by_email"`
	Groups        map[uint]domain.Group   `json:"groups"`
	Sessions      map[uint]domain.Session `json:"sessions"`
	Chats         map[uint]domain.Chat    `json:"chats"`
	Messages      map[uint]domain.Message `json:"messages"`
	GroupMembers  map[uint][]domain.User  `json:"group_members"`
	NextUserID    uint                    `json:"next_user_id"`
	NextGroupID   uint                    `json:"next_group_id"`
	NextSessionID uint                    `json:"next_session_id"`
	NextChatID    uint                    `json:"next_chat_id"`
	NextMessageID uint                    `json:"next_message_id"`
}

func (r *FileRepository) loadFromFile() {
	if r.filePath == "" {
		return
	}

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return
	}

	var storage fileStorage
	if err := json.Unmarshal(data, &storage); err != nil {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.users = storage.Users
	if r.users == nil {
		r.users = make(map[uint]domain.User)
	}
	r.usersByEmail = storage.UsersByEmail
	if r.usersByEmail == nil {
		r.usersByEmail = make(map[string]uint)
	}
	r.groups = storage.Groups
	if r.groups == nil {
		r.groups = make(map[uint]domain.Group)
	}
	r.sessions = storage.Sessions
	if r.sessions == nil {
		r.sessions = make(map[uint]domain.Session)
	}
	r.chats = storage.Chats
	if r.chats == nil {
		r.chats = make(map[uint]domain.Chat)
	}
	r.messages = storage.Messages
	if r.messages == nil {
		r.messages = make(map[uint]domain.Message)
	}
	r.groupMembers = storage.GroupMembers
	if r.groupMembers == nil {
		r.groupMembers = make(map[uint][]domain.User)
	}
	r.nextUserID = storage.NextUserID
	r.nextGroupID = storage.NextGroupID
	r.nextSessionID = storage.NextSessionID
	r.nextChatID = storage.NextChatID
	r.nextMessageID = storage.NextMessageID
}

func (r *FileRepository) saveToFile() error {
	if r.filePath == "" {
		return nil
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	storage := fileStorage{
		Users:         r.users,
		UsersByEmail:  r.usersByEmail,
		Groups:        r.groups,
		Sessions:      r.sessions,
		Chats:         r.chats,
		Messages:      r.messages,
		GroupMembers:  r.groupMembers,
		NextUserID:    r.nextUserID,
		NextGroupID:   r.nextGroupID,
		NextSessionID: r.nextSessionID,
		NextChatID:    r.nextChatID,
		NextMessageID: r.nextMessageID,
	}

	data, err := json.MarshalIndent(storage, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.filePath, data, 0644)
}

func (r *FileRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.usersByEmail[user.Email]; exists {
		return domain.User{}, fmt.Errorf("user with email %s already exists", user.Email)
	}

	r.nextUserID++
	user.ID = r.nextUserID
	user.Password = ""
	r.users[user.ID] = user
	r.usersByEmail[user.Email] = user.ID

	if err := r.saveToFile(); err != nil {
		return domain.User{}, err
	}

	return user, nil
}

func (r *FileRepository) GetUser(ctx context.Context, email string) (domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	userID, exists := r.usersByEmail[email]
	if !exists {
		return domain.User{}, fmt.Errorf("user with email %s not found", email)
	}

	user, exists := r.users[userID]
	if !exists {
		return domain.User{}, fmt.Errorf("user with id %d not found", userID)
	}

	user.Groups = r.getUserGroupsUnsafe(userID)
	user.RootGroup = r.getUserRootGroupUnsafe(userID)

	return user, nil
}

func (r *FileRepository) GetUserByID(ctx context.Context, id uint) (domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return domain.User{}, fmt.Errorf("user with id %d not found", id)
	}

	user.Groups = r.getUserGroupsUnsafe(id)
	user.RootGroup = r.getUserRootGroupUnsafe(id)

	return user, nil
}

func (r *FileRepository) UpdateUser(ctx context.Context, user domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.users[user.ID]
	if !exists {
		return fmt.Errorf("user with id %d not found", user.ID)
	}

	existing.Name = user.Name
	r.users[user.ID] = existing

	if err := r.saveToFile(); err != nil {
		return err
	}
	return nil
}

func (r *FileRepository) getUserGroupsUnsafe(userID uint) []domain.Group {
	var groups []domain.Group
	for groupID, members := range r.groupMembers {
		for _, member := range members {
			if member.ID == userID {
				if group, exists := r.groups[groupID]; exists {
					groups = append(groups, group)
				}
				break
			}
		}
	}
	return groups
}

func (r *FileRepository) getUserRootGroupUnsafe(userID uint) domain.Group {
	for groupID, members := range r.groupMembers {
		for _, member := range members {
			if member.ID == userID {
				if group, exists := r.groups[groupID]; exists {
					return group
				}
				break
			}
		}
	}
	return domain.Group{}
}

func (r *FileRepository) DeleteUser(ctx context.Context, id uint) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[id]
	if !exists {
		return fmt.Errorf("user with id %d not found", id)
	}

	delete(r.users, id)
	delete(r.usersByEmail, user.Email)

	// Убираем пользователя из всех групп
	for gid, members := range r.groupMembers {
		filtered := members[:0]
		for _, m := range members {
			if m.ID != id {
				filtered = append(filtered, m)
			}
		}
		if len(filtered) == 0 {
			delete(r.groupMembers, gid)
		} else {
			r.groupMembers[gid] = filtered
		}
	}

	if err := r.saveToFile(); err != nil {
		return err
	}

	return nil
}

func (r *FileRepository) CreateRootSession(ctx context.Context) (domain.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextSessionID++
	session := domain.Session{ID: r.nextSessionID}
	r.sessions[session.ID] = session

	if err := r.saveToFile(); err != nil {
		return domain.Session{}, err
	}

	return session, nil
}

func (r *FileRepository) CreateGroup(ctx context.Context, g domain.Group) (domain.Group, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextGroupID++
	g.ID = r.nextGroupID
	r.groups[g.ID] = g

	if err := r.saveToFile(); err != nil {
		return domain.Group{}, err
	}

	return g, nil
}

func (r *FileRepository) MakeUserRoot(ctx context.Context, g domain.Group, u domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.groups[g.ID]; !exists {
		return fmt.Errorf("group with id %d not found", g.ID)
	}

	if _, exists := r.users[u.ID]; !exists {
		return fmt.Errorf("user with id %d not found", u.ID)
	}

	if r.groupMembers[g.ID] == nil {
		r.groupMembers[g.ID] = []domain.User{}
	}
	r.groupMembers[g.ID] = append(r.groupMembers[g.ID], u)

	if err := r.saveToFile(); err != nil {
		return err
	}

	return nil
}

func (r *FileRepository) GetGroupById(ctx context.Context, groupId uint) (domain.Group, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	group, exists := r.groups[groupId]
	if !exists {
		return domain.Group{}, fmt.Errorf("group with id %d not found", groupId)
	}

	return group, nil
}

func (r *FileRepository) GetGroup(ctx context.Context, groupId uint) (domain.Group, error) {
	return r.GetGroupById(ctx, groupId)
}

func (r *FileRepository) GetGroups(ctx context.Context) ([]domain.Group, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	groups := make([]domain.Group, 0, len(r.groups))
	for _, group := range r.groups {
		groups = append(groups, group)
	}

	return groups, nil
}

func (r *FileRepository) DeleteGroup(ctx context.Context, groupId uint) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.groups[groupId]; !exists {
		return fmt.Errorf("group with id %d not found", groupId)
	}

	delete(r.groups, groupId)
	delete(r.groupMembers, groupId)

	if err := r.saveToFile(); err != nil {
		return err
	}

	return nil
}

func (r *FileRepository) GetGroupMembers(ctx context.Context, groupId uint) ([]domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	members, exists := r.groupMembers[groupId]
	if !exists {
		return []domain.User{}, nil
	}

	return members, nil
}

func (r *FileRepository) CreateChat(ctx context.Context, c domain.Chat) (domain.Chat, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextChatID++
	c.ID = r.nextChatID
	c.Messages = []domain.Message{}
	r.chats[c.ID] = c

	if err := r.saveToFile(); err != nil {
		return domain.Chat{}, err
	}

	return c, nil
}

func (r *FileRepository) Chats(ctx context.Context) ([]domain.Chat, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	chats := make([]domain.Chat, 0, len(r.chats))
	for _, chat := range r.chats {
		chat.Messages = r.getChatMessagesUnsafe(chat.ID)
		chats = append(chats, chat)
	}

	return chats, nil
}

func (r *FileRepository) Chat(ctx context.Context, id uint) (domain.Chat, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	chat, exists := r.chats[id]
	if !exists {
		return domain.Chat{}, fmt.Errorf("chat with id %d not found", id)
	}

	chat.Messages = r.getChatMessagesUnsafe(id)
	return chat, nil
}

func (r *FileRepository) getChatMessagesUnsafe(chatID uint) []domain.Message {
	var messages []domain.Message
	for _, msg := range r.messages {
		if msg.ChatID == chatID {
			messages = append(messages, msg)
		}
	}
	return messages
}

func (r *FileRepository) DeleteChat(ctx context.Context, id uint) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.chats[id]; !exists {
		return fmt.Errorf("chat with id %d not found", id)
	}

	delete(r.chats, id)

	for msgID, msg := range r.messages {
		if msg.ChatID == id {
			delete(r.messages, msgID)
		}
	}

	if err := r.saveToFile(); err != nil {
		return err
	}

	return nil
}

func (r *FileRepository) GetChatHistory(ctx context.Context, chatId uint) ([]domain.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.getChatMessagesUnsafe(chatId), nil
}

func (r *FileRepository) SendMsg(ctx context.Context, msg domain.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.chats[msg.ChatID]; !exists {
		return fmt.Errorf("chat with id %d not found", msg.ChatID)
	}

	r.nextMessageID++
	msg.ID = r.nextMessageID
	r.messages[msg.ID] = msg

	if err := r.saveToFile(); err != nil {
		return err
	}

	return nil
}

// --- Auth session methods to satisfy Repository interface ---

func (r *FileRepository) CreateAuthSession(ctx context.Context, ss domain.AuthSession) (domain.AuthSession, error) {
	return ss, nil
}

func (r *FileRepository) UpdateAuthSessionRefreshToken(ctx context.Context, old, new string) (domain.AuthSession, error) {
	return domain.AuthSession{}, nil
}

func (r *FileRepository) RevokeSession(ctx context.Context, ss domain.AuthSession) error {
	return nil
}

// --- Group invitations methods to satisfy Repository interface ---

func (r *FileRepository) InviteUser(ctx context.Context, inv domain.GroupInvitation) error {
	return nil
}

func (r *FileRepository) AcceptInvitation(ctx context.Context, inv domain.GroupInvitation) error {
	return nil
}
