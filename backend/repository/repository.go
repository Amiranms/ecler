package repository

import (
	"context"
	"fmt"
	"log"

	"ecler.com/m/domain"
	"ecler.com/m/initializers"
	"ecler.com/m/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) ConenctToDB() {
	GetEnv := initializers.GetEnv
	dbHost := GetEnv("DB_HOST", "localhost")
	dbUser := GetEnv("POSTGRES_USER", "postgres")
	dbPassword := GetEnv("POSTGRES_PASSWORD", "")
	dbName := GetEnv("POSTGRES_DB", "ecler_storage")
	dbPort := GetEnv("POSTGRES_PORT", "5432")
	dbSSLMode := GetEnv("DB_SSLMODE", "disable")
	if dbPassword == "" {
		log.Fatal("DB_PASSWORD is not set")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		dbHost, dbUser, dbPassword, dbName, dbPort, dbSSLMode,
	)

	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	var err error
	r.db, err = gorm.Open(postgres.Open(dsn), config)

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
}

func (r *Repository) GetDB() *gorm.DB {
	return r.db
}

func (r *Repository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	u := models.User{
		Name:     user.Name,
		Email:    user.Email,
		Password: user.Password,
	}

	res := r.db.WithContext(ctx).Create(&u)
	if res.Error != nil {
		if ctx.Err() != nil {
			return domain.User{}, ctx.Err()
		}
		log.Print("CreateUser: failed to create a user")
		return domain.User{}, res.Error
	}

	return domain.User{
		ID:       u.ID,
		Name:     u.Name,
		Email:    u.Email,
		Password: "",
	}, nil
}

func (r *Repository) GetUser(ctx context.Context, email string) (domain.User, error) {
	var m models.User
	res := r.db.Where("Email = ?", email).First(&m)
	if res.Error != nil {
		log.Printf("User with email = %v not found: %v", email, res.Error)
		return domain.User{}, res.Error
	}

	groups, err := r.getUserGroups(ctx, m.ID)
	if err != nil {
		log.Printf("Groups not found for user with email = %v:  %v", email, err)
		return domain.User{}, err
	}
	rootGroup, err := r.getUserRootGroup(ctx, m.ID)
	if err != nil {
		log.Printf("Root group not found for user with email = %v:  %v", email, err)
		return domain.User{}, err
	}

	user := domain.User{
		ID:        m.ID,
		Name:      m.Name,
		Password:  m.Password,
		Email:     m.Email,
		RootGroup: rootGroup,
		Groups:    groups,
	}
	return user, nil
}

func (r *Repository) getUserGroups(ctx context.Context, userId uint) ([]domain.Group, error) {
	var userGroupMembers []models.GroupMember
	res := r.db.Where(&models.GroupMember{UserID: userId}).Find(&userGroupMembers)
	if res.Error != nil {
		log.Printf("Error while trying to get groups for user with id = %v : %v", userId, res.Error)
		return nil, res.Error
	}

	var gs []domain.Group
	for _, ugm := range userGroupMembers {
		g, err := r.GetGroupById(ctx, ugm.GroupID)
		if err != nil {
			continue
		}
		gs = append(gs, g)
	}
	return gs, nil
}

func (r *Repository) getUserRootGroup(ctx context.Context, userId uint) (domain.Group, error) {
	var rootGroupModel models.GroupMember
	res := r.db.Where(&models.GroupMember{UserID: userId, IsOwner: true}).First(&rootGroupModel)
	if res.Error != nil {
		log.Printf("Root group not found for user with id = %v : %v", userId, res.Error)
		return domain.Group{}, res.Error
	}

	g, err := r.GetGroupById(ctx, rootGroupModel.GroupID)

	if err != nil {
		log.Printf("Root group with id = %v for user with id = %v not found: %v", rootGroupModel.ID, userId, res.Error)
		return domain.Group{}, err
	}

	return g, nil
}

func (r *Repository) CreateRootSession(ctx context.Context) (domain.Session, error) {
	m := models.RootSession{}
	res := r.db.WithContext(ctx).Create(&m)
	if res.Error != nil {
		return domain.Session{}, res.Error
	}

	return domain.Session{ID: m.ID}, nil
}

func (r *Repository) CreateGroup(ctx context.Context, g domain.Group) (domain.Group, error) {
	m := models.Group{
		Name:        g.Name,
		Description: g.Description,
		SessionID:   g.RootSession.ID,
	}
	res := r.db.WithContext(ctx).Create(&m)
	if res.Error != nil {
		return domain.Group{}, res.Error
	}
	return domain.Group{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		RootSession: domain.Session{ID: m.SessionID},
	}, nil
}

func (r *Repository) MakeUserRoot(
	ctx context.Context,
	g domain.Group,
	u domain.User,
) error {
	m := models.GroupMember{
		UserID:  u.ID,
		GroupID: g.ID,
		IsOwner: true,
	}
	res := r.db.WithContext(ctx).Create(&m)
	if res.Error != nil {
		return res.Error
	}
	return nil
}

// 	GetGroupById(context.Context, uint) (domain.Group, error)
// 	CreateChat(context.Context, domain.Chat) (domain.Chat, error)
// }

func (r *Repository) GetSessionById(ctx context.Context, sessionID uint) (domain.Session, error) {
	var m models.RootSession
	res := r.db.First(&m, sessionID)
	if res.Error != nil {
		return domain.Session{}, res.Error
	}
	return domain.Session{
		ID: m.ID,
	}, nil
}

func (r *Repository) GetGroupById(ctx context.Context, groupId uint) (domain.Group, error) {
	var m models.Group
	res := r.db.First(&m, groupId)
	if res.Error != nil {
		return domain.Group{}, res.Error
	}

	s, err := r.GetSessionById(ctx, m.SessionID)
	if err != nil {
		return domain.Group{}, fmt.Errorf("root session not found:%w", err)
	}
	g := domain.Group{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		RootSession: s,
	}
	return g, nil
}

func (r *Repository) GetGroupBySessionId(ctx context.Context, sessionID uint) (domain.Group, error) {
	rs, err := r.GetSessionById(ctx, sessionID)

	if err != nil {
		return domain.Group{}, fmt.Errorf("invalid sessionID: %w", err)
	}

	var m models.Group
	res := r.db.Where("SessionID = ?", sessionID).Find(&m)
	if res.Error != nil {
		return domain.Group{}, res.Error
	}

	return domain.Group{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		RootSession: rs,
	}, nil
}

func (r *Repository) ChatMessages(ctx context.Context, chatID uint) []domain.Message {
	var m []models.Message

	res := r.db.Where("ChatID = ?", chatID).Find(&m)

	if res.Error != nil {
		return []domain.Message{}
	}

	var messages []domain.Message

	for _, modelMessage := range m {
		domainMessage := domain.Message{
			ID:      modelMessage.ID,
			ChatID:  modelMessage.ChatID,
			UserID:  *modelMessage.UserID,
			Content: domain.MessageContent(modelMessage.Content),
			Mode:    domain.MessageMode(modelMessage.Mode),
		}
		messages = append(messages, domainMessage)
	}
	return messages
}

func (r *Repository) CreateChat(ctx context.Context, c domain.Chat) (domain.Chat, error) {
	o := c.Owner
	sessionId := o.RootSession.ID

	m := models.Chat{
		SessionID: sessionId,
	}
	res := r.db.Create(&m)
	if res.Error != nil {
		return domain.Chat{}, res.Error
	}

	newChat := domain.Chat{
		ID:       m.ID,
		Owner:    o,
		Messages: c.Messages,
	}
	return newChat, nil
}

func (r *Repository) Chats(ctx context.Context) ([]domain.Chat, error) {
	var m []models.Chat

	res := r.db.Find(&m)
	if res.Error != nil {
		return nil, res.Error
	}

	var chats []domain.Chat
	for _, modelChat := range m {
		ownerGroup, err := r.GetGroupBySessionId(ctx, modelChat.SessionID)

		if err != nil {
			log.Printf("not found group for session %v with error: %v", modelChat.SessionID, err)
		}

		domainChat := domain.Chat{
			ID:       modelChat.ID,
			Owner:    ownerGroup,
			Messages: r.ChatMessages(ctx, modelChat.ID),
		}
		chats = append(chats, domainChat)
	}

	return chats, nil
}

func (r *Repository) Chat(ctx context.Context, id uint) (domain.Chat, error) {
	var m models.Chat
	res := r.db.First(&m, id)
	if res.Error != nil {
		log.Printf("not found chat with id=%v: %v", id, res.Error)
		return domain.Chat{}, res.Error
	}

	ownerGroup, err := r.GetGroupBySessionId(ctx, m.SessionID)

	if err != nil {
		log.Printf("not found group for session %v with error: %v", m.SessionID, err)
	}

	msgs := r.ChatMessages(ctx, m.ID)
	chat := domain.Chat{
		ID:       m.ID,
		Owner:    ownerGroup,
		Messages: msgs,
	}
	return chat, nil
}

func (r *Repository) DeleteChat(ctx context.Context, id uint) error {
	var m models.Chat
	res := r.db.First(&m, id)

	if res.Error != nil {
		return nil
	}
	res = r.db.Delete(&m)
	if res != nil {
		log.Printf("cant delete chat with id =%v. Error: %v", id, res.Error)
		return res.Error
	}
	return nil
}

func (r *Repository) GetGroups(ctx context.Context) ([]domain.Group, error) {
	var ms []models.Group
	res := r.db.Find(&ms)

	if res.Error != nil {
		return nil, res.Error
	}
	var groups []domain.Group

	for _, m := range ms {
		group := r.convertGroup(ctx, &m)
		groups = append(groups, group)
	}
	return groups, nil
}

func (r *Repository) GetGroup(ctx context.Context, groupId uint) (domain.Group, error) {
	var m models.Group
	res := r.db.First(&m, groupId)

	if res.Error != nil {
		log.Printf("group with id =%v not found. Error: %v", groupId, res.Error)
		return domain.Group{}, res.Error
	}

	return r.convertGroup(ctx, &m), nil
}

func (r *Repository) convertGroup(ctx context.Context, m *models.Group) domain.Group {
	sess, _ := r.GetSessionById(ctx, m.SessionID)
	group := domain.Group{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		RootSession: sess,
	}
	return group
}

func (r *Repository) DeleteGroup(ctx context.Context, groupId uint) error {
	var m *models.Group
	res := r.db.First(&m, groupId)
	if res.Error != nil {
		log.Printf("Extract from db group with id = %v: %v", groupId, res.Error)
		return res.Error
	}
	res = r.db.Select(clause.Associations).Delete(&m)
	if res.Error != nil {
		log.Printf("Delete from db group with id = %v: %v", groupId, res.Error)
		return res.Error
	}
	return nil
}

func (r *Repository) convertUsers(ctx context.Context, m *models.User) domain.User {
	// TODO: silent error skip
	groups, _ := r.getUserGroups(ctx, m.ID)
	rootGroup, _ := r.getUserRootGroup(ctx, m.ID)

	return domain.User{
		ID:        m.ID,
		Name:      m.Name,
		Password:  m.Password,
		Email:     m.Email,
		RootGroup: rootGroup,
		Groups:    groups,
	}
}

func (r *Repository) GetGroupMembers(ctx context.Context, groupId uint) ([]domain.User, error) {
	var um []models.User

	err := r.db.Model(&models.User{}).
		Joins("INNER JOIN group_members ON users.id = group_members.user_id").
		Where("group_members.group_id = ?", groupId).
		Scan(&um).Error

	if err != nil {
		log.Printf("Get group_members from group with id = %v: %v", groupId, err)
		return nil, err
	}

	var ud []domain.User
	for _, m := range um {
		ud = append(ud, r.convertUsers(ctx, &m))
	}

	return ud, nil
}

func (r *Repository) convertMessage(ctx context.Context, m *models.Message) domain.Message {
	msg := domain.Message{
		ID:      m.ID,
		ChatID:  m.ChatID,
		UserID:  *m.UserID,
		Content: domain.MessageContent(m.Content),
		Mode:    domain.MessageMode(m.Mode),
	}
	return msg
}

func (r *Repository) GetChatHistory(ctx context.Context, chatId uint) ([]domain.Message, error) {
	var ms []models.Message

	err := r.db.Where(&models.Message{ChatID: chatId}).Find(&ms).Error
	// err := r.db.Find(&m).Error

	if err != nil {
		log.Printf("Get messages from chat with id = %v: %v", chatId, err)
		return nil, err
	}

	var msgs []domain.Message

	for _, m := range ms {
		msgs = append(msgs, r.convertMessage(ctx, &m))
	}

	return msgs, nil
}

func (r *Repository) SendMsg(ctx context.Context, msg domain.Message) error {
	msgModel := models.Message{
		ChatID:  msg.ChatID,
		UserID:  &msg.UserID,
		Content: string(msg.Content),
		Mode:    models.MessageMode(msg.Mode),
	}

	err := r.db.Create(&msgModel).Error

	if err != nil {
		log.Printf("Send messages from user with id = %v to chat with id = %v: %v", msg.UserID, msg.ChatID, err)
		return err
	}

	return nil
}
