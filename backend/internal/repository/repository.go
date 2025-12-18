package repository

import (
	"context"
	"fmt"
	"log"
	"time"

	"ecler.com/m/internal/domain"
	"ecler.com/m/internal/models"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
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
	err := r.db.WithContext(ctx).Create(&u).Error
	if err != nil {
		if ctx.Err() != nil {
			return domain.User{}, ctx.Err()
		}
		log.Print("CreateUser: failed to create a user")
		return domain.User{}, err
	}
	return domain.User{
		ID:       u.ID,
		Name:     u.Name,
		Email:    u.Email,
		Password: "",
	}, nil
}

func (r *Repository) GetUser(ctx context.Context, email string) (domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		user, err = r.getUserInTx(ctx, tx, email)
		return err
	})
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (r *Repository) GetUserByID(ctx context.Context, id uint) (domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m models.User
		var err error

		err = tx.First(&m, id).Error
		if err != nil {
			return err
		}
		// TODO: create simple convertion method here
		// instead of using ohter BD request
		user, err = r.getUserInTx(ctx, tx, m.Email)
		return err
	})
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (r *Repository) UpdateUser(ctx context.Context, user domain.User) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m models.User
		if err := tx.Where("email = ?", user.Email).First(&m).Error; err != nil {
			log.Printf("UpdateUser: user with email = %v not found: %v", user.Email, err)
			return err
		}

		m.Name = user.Name

		if err := tx.Save(&m).Error; err != nil {
			log.Printf("UpdateUser: failed to save user with email = %v: %v", user.Email, err)
			return err
		}
		return nil
	})
}

func (r *Repository) DeleteUser(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Unscoped().Delete(&models.User{}, id)
	if res.Error != nil {
		log.Printf("DeleteUser: failed to delete user with id = %v: %v", id, res.Error)
		return res.Error
	}
	return nil
}

func (r *Repository) getUserInTx(ctx context.Context, tx *gorm.DB, email string) (domain.User, error) {
	var m models.User
	err := tx.Where("Email = ?", email).First(&m).Error
	if err != nil {
		log.Printf("User with email = %v not found: %v", email, err)
		return domain.User{}, err
	}
	groups, err := r.getUserGroupsInTx(ctx, tx, m.ID)
	if err != nil {
		log.Printf("Groups not found for user with email = %v: %v", email, err)
		return domain.User{}, err
	}
	rootGroup, err := r.getUserRootGroupInTx(ctx, tx, m.ID)
	if err != nil {
		log.Printf("Root group not found for user with email = %v: %v", email, err)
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

func (r *Repository) GetSessionById(ctx context.Context, sessionID uint) (domain.Session, error) {
	return r.getSessionByIdInTx(ctx, r.db, sessionID)
}

func (r *Repository) GetGroupById(ctx context.Context, groupId uint) (domain.Group, error) {
	var group domain.Group
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		group, err = r.getGroupByIdInTx(ctx, tx, groupId)
		return err
	})
	return group, err
}

func (r *Repository) GetGroupBySessionId(ctx context.Context, sessionID uint) (domain.Group, error) {
	return r.getGroupBySessionIdInTx(ctx, r.db, sessionID)
}

func (r *Repository) ChatMessages(ctx context.Context, chatID uint) []domain.Message {
	return r.chatMessagesInTx(ctx, r.db, chatID)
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
	// TODO: limit for msg
	var m []models.Chat
	res := r.db.Preload("Session").Find(&m)
	if res.Error != nil {
		return nil, res.Error
	}
	if len(m) == 0 {
		return []domain.Chat{}, nil
	}
	groupBySessionID, err := r.getGroupBySessionIdMap(m)
	if err != nil {
		log.Print("error while getting chats owner groups")
		return []domain.Chat{}, err
	}
	messagesByChatID, err := r.getMessagesByChatIdMap(m)
	if err != nil {
		log.Print("error while getting chats history")
		return []domain.Chat{}, err
	}
	var chats []domain.Chat
	for _, modelChat := range m {
		ownerGroup, exists := groupBySessionID[modelChat.SessionID]
		if !exists {
			log.Printf("not found group for session %v", modelChat.SessionID)
			continue
		}
		domainChat := domain.Chat{
			ID:       modelChat.ID,
			Owner:    ownerGroup,
			Messages: messagesByChatID[modelChat.ID],
		}
		chats = append(chats, domainChat)
	}
	return chats, nil
}

func (r *Repository) Chat(ctx context.Context, id uint) (domain.Chat, error) {
	var chat domain.Chat
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m models.Chat
		err := tx.First(&m, id).Error
		if err != nil {
			log.Printf("not found chat with id=%v: %v", id, err)
			return err
		}
		ownerGroup, err := r.getGroupBySessionIdInTx(ctx, tx, m.SessionID)
		if err != nil {
			log.Printf("not found group for session %v with error: %v", m.SessionID, err)
			return err
		}
		msgs := r.chatMessagesInTx(ctx, tx, m.ID)
		chat = domain.Chat{
			ID:       m.ID,
			Owner:    ownerGroup,
			Messages: msgs,
		}
		return nil
	})
	return chat, err
}

func (r *Repository) DeleteChat(ctx context.Context, id uint) error {
	res := r.db.Delete(&models.Chat{}, id)
	if res.Error != nil {
		log.Printf("cant delete chat with id =%v. Error: %v", id, res.Error)
		return res.Error
	}
	return nil
}

func (r *Repository) GetGroups(ctx context.Context) ([]domain.Group, error) {
	var ms []models.Group
	res := r.db.Preload("Session").Find(&ms)
	if res.Error != nil {
		return nil, res.Error
	}
	if len(ms) == 0 {
		return []domain.Group{}, nil
	}
	var groups []domain.Group
	for _, m := range ms {
		group := domain.Group{
			ID:          m.ID,
			Name:        m.Name,
			Description: m.Description,
			RootSession: domain.Session{ID: m.Session.ID},
		}
		groups = append(groups, group)
	}
	return groups, nil
}

func (r *Repository) GetGroup(ctx context.Context, groupId uint) (domain.Group, error) {
	var g domain.Group
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m models.Group
		err := tx.Preload("Session").First(&m, groupId).Error
		if err != nil {
			log.Printf("group with id =%v not found. Error: %v", groupId, err)
			return err
		}
		g = r.convertGroupModelToDomain(m)
		return nil
	})
	if err != nil {
		return domain.Group{}, err
	}
	return g, nil
}

func (r *Repository) DeleteGroup(ctx context.Context, groupId uint) error {
	res := r.db.Delete(&models.Group{}, groupId)
	if res.Error != nil {
		log.Printf("Delete from db group with id = %v: %v", groupId, res.Error)
		return res.Error
	}
	return nil
}

func (r *Repository) GetGroupMembers(ctx context.Context, groupId uint) ([]domain.User, error) {
	var users []domain.User
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		um, err := r.getUsersByGroupId(tx, groupId)
		if err != nil {
			return err
		}
		if len(um) == 0 {
			users = []domain.User{}
			return nil
		}
		userIDs := extractUserIDs(um)
		allGroupMembers, err := r.getAllGroupMembersForUsers(tx, userIDs)
		if err != nil {
			return err
		}
		groupIDs := extractUniqueGroupIDs(allGroupMembers)
		allGroups, err := r.getGroupsByIds(tx, groupIDs)
		if err != nil {
			return err
		}
		groupsByID := buildGroupsMap(allGroups)
		userGroupsMap, userRootGroupMap := r.buildUserGroupsMaps(allGroupMembers, groupsByID)
		users = r.buildDomainUsers(um, userGroupsMap, userRootGroupMap)
		return nil
	})
	if err != nil {
		log.Printf("Get group_members from group with id = %v: %v", groupId, err)
		return nil, err
	}
	return users, nil
}

func (r *Repository) GetChatHistory(ctx context.Context, chatId uint) ([]domain.Message, error) {
	var ms []models.Message
	err := r.db.Where(&models.Message{ChatID: chatId}).Find(&ms).Error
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

func (r *Repository) CreateAuthSession(ctx context.Context, s domain.AuthSession) (domain.AuthSession, error) {
	var m models.AuthSession

	err := r.db.WithContext(ctx).
		Where(models.AuthSession{
			UserID: s.UserID,
		}).
		Assign(models.AuthSession{
			RefreshHash: s.RefreshHash,
			ExpiresAt:   s.ExpiresAt,
			UserAgent:   s.UserAgent,
			IPAddress:   s.IPAddress,
			RevokedAt:   nil,
		}).
		FirstOrCreate(&m).Error

	if err != nil {
		return domain.AuthSession{}, fmt.Errorf("authSession creation failed: %w", err)
	}

	s.ID = m.ID
	return s, nil
}

func (r *Repository) UpdateAuthSessionRefreshToken(ctx context.Context, old, new string) (domain.AuthSession, error) {
	var m models.AuthSession

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.
			Where("refresh_hash = ? AND revoked_at IS NULL", old).
			First(&m).Error

		if err != nil {
			return err
		}

		if time.Now().After(m.ExpiresAt) {
			return fmt.Errorf("session expired")
		}
		m.RefreshHash = new
		tx.Save(&m)

		return nil
	})

	fmt.Println(err)
	if err != nil {
		return domain.AuthSession{}, err
	}

	return domain.AuthSession{
		ID:          m.ID,
		UserID:      m.UserID,
		RefreshHash: m.RefreshHash,
		ExpiresAt:   m.ExpiresAt,
		UserAgent:   m.UserAgent,
		IPAddress:   m.IPAddress,
	}, nil
}

func (r *Repository) RevokeSession(ctx context.Context, ss domain.AuthSession) error {
	return r.db.WithContext(ctx).
		Model(&models.AuthSession{}).
		Where("refresh_hash = ? AND revoked_at IS NULL", ss.RefreshHash).
		Update("revoked_at", time.Now()).
		Error
}

func (r *Repository) InviteUser(ctx context.Context, inv domain.GroupInvitation) error {
	var m models.GroupInvitation

	err := r.db.WithContext(ctx).
		Where(models.GroupInvitation{
			GroupID:      inv.GroupID,
			InviterID:    inv.InviterID,
			InviteeEmail: inv.InviteeEmail,
		}).
		Assign(models.GroupInvitation{
			GroupID:      inv.GroupID,
			InviterID:    inv.InviterID,
			InviteeEmail: inv.InviteeEmail,
			Status:       models.InvitationStatusPending,
		}).
		FirstOrCreate(&m).Error

	return err
}

func (r *Repository) AcceptInvitation(ctx context.Context, inv domain.GroupInvitation) error {

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		group, err := r.getGroupByIdInTx(ctx, tx, inv.GroupID)
		if err != nil {
			return err
		}

		user, err := r.getUserInTx(ctx, tx, inv.InviteeEmail)
		if err != nil {
			return err
		}

		err = r.chaneInvitationStatusInTx(ctx, tx, inv, models.InvitationStatusAccepted)
		if err != nil {
			return err
		}

		err = r.addUserToGroupInTx(ctx, tx, user, group)
		if err != nil {
			return err
		}

		return nil
	})
}

// -----------------------------------------------------------------------
// --------------------------- internal ----------------------------------

func (r *Repository) addUserToGroupInTx(ctx context.Context, tx *gorm.DB, user domain.User, group domain.Group) error {
	m := models.GroupMember{
		UserID:  user.ID,
		GroupID: group.ID,
		IsOwner: false,
	}
	return tx.WithContext(ctx).Create(m).Error
}

func (r *Repository) chaneInvitationStatusInTx(ctx context.Context, tx *gorm.DB, inv domain.GroupInvitation, status models.InvitationStatus) error {
	res := tx.WithContext(ctx).
		Where(models.GroupInvitation{
			GroupID:      inv.GroupID,
			InviterID:    inv.InviterID,
			InviteeEmail: inv.InviteeEmail,
		}).
		Update("Status", status)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("status wasn't changed")
	}
	return nil
}

func (r *Repository) getUserGroupsInTx(ctx context.Context, tx *gorm.DB, userId uint) ([]domain.Group, error) {
	var userGroupMembers []models.GroupMember
	res := tx.WithContext(ctx).Where(&models.GroupMember{UserID: userId}).Find(&userGroupMembers)
	if res.Error != nil {
		log.Printf("Error while trying to get groups for user with id = %v : %v", userId, res.Error)
		return nil, res.Error
	}
	if len(userGroupMembers) == 0 {
		return []domain.Group{}, nil
	}
	groupIDs := make([]uint, 0, len(userGroupMembers))
	groupIDSet := make(map[uint]bool)
	for _, ugm := range userGroupMembers {
		if !groupIDSet[ugm.GroupID] {
			groupIDs = append(groupIDs, ugm.GroupID)
			groupIDSet[ugm.GroupID] = true
		}
	}
	var groups []models.Group
	res = tx.Where("id IN ?", groupIDs).
		Preload("Session").
		Find(&groups)
	if res.Error != nil {
		return nil, res.Error
	}
	groupsByID := make(map[uint]models.Group)
	for _, g := range groups {
		groupsByID[g.ID] = g
	}
	var gs []domain.Group
	for _, ugm := range userGroupMembers {
		groupModel, exists := groupsByID[ugm.GroupID]
		if !exists {
			continue
		}
		domainGroup := domain.Group{
			ID:          groupModel.ID,
			Name:        groupModel.Name,
			Description: groupModel.Description,
			RootSession: domain.Session{ID: groupModel.Session.ID},
		}
		gs = append(gs, domainGroup)
	}
	return gs, nil
}

func (r *Repository) getGroupByIdInTx(ctx context.Context, tx *gorm.DB, groupId uint) (domain.Group, error) {
	var m models.Group
	res := tx.WithContext(ctx).Preload("Session").First(&m, groupId)
	if res.Error != nil {
		return domain.Group{}, res.Error
	}
	g := domain.Group{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		RootSession: domain.Session{ID: m.Session.ID},
	}
	return g, nil
}

func (r *Repository) getSessionByIdInTx(ctx context.Context, tx *gorm.DB, sessionID uint) (domain.Session, error) {
	var m models.RootSession
	res := tx.First(&m, sessionID)
	if res.Error != nil {
		return domain.Session{}, res.Error
	}
	return domain.Session{
		ID: m.ID,
	}, nil
}

func (r *Repository) getUserRootGroupInTx(ctx context.Context, tx *gorm.DB, userId uint) (domain.Group, error) {
	var rootGroupModel models.GroupMember
	res := tx.WithContext(ctx).Where(&models.GroupMember{UserID: userId, IsOwner: true}).First(&rootGroupModel)
	if res.Error != nil {
		log.Printf("Root group not found for user with id = %v : %v", userId, res.Error)
		return domain.Group{}, res.Error
	}
	g, err := r.getGroupByIdInTx(ctx, tx, rootGroupModel.GroupID)
	if err != nil {
		log.Printf("Root group with id = %v for user with id = %v not found: %v", rootGroupModel.ID, userId, res.Error)
		return domain.Group{}, err
	}
	return g, nil
}

func (r *Repository) getGroupBySessionIdInTx(ctx context.Context, tx *gorm.DB, sessionID uint) (domain.Group, error) {
	var m models.Group
	err := tx.Where("session_id = ?", sessionID).
		Preload("Session").
		First(&m).Error
	if err != nil {
		return domain.Group{}, err
	}
	return domain.Group{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		RootSession: domain.Session{ID: m.Session.ID},
	}, nil
}

func (r *Repository) chatMessagesInTx(ctx context.Context, tx *gorm.DB, chatID uint) []domain.Message {
	var m []models.Message
	res := tx.WithContext(ctx).Where("chat_id = ?", chatID).Find(&m)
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

func (r *Repository) getAllGroupForChats(chats []models.Chat) ([]models.Group, error) {
	sessionIDs := make([]uint, 0, len(chats))
	for _, chat := range chats {
		sessionIDs = append(sessionIDs, chat.SessionID)
	}
	var groups []models.Group
	err := r.db.Where("Session_ID IN ?", sessionIDs).
		Preload("Session").
		Find(&groups).
		Error
	if err != nil {
		return nil, err
	}
	return groups, nil
}

func (r *Repository) getAllMessagesForChats(chats []models.Chat) ([]models.Message, error) {
	chatIDs := make([]uint, 0, len(chats))
	for _, chat := range chats {
		chatIDs = append(chatIDs, chat.ID)
	}
	var messages []models.Message
	err := r.db.Where("Chat_ID IN ?", chatIDs).Find(&messages).Error
	if err != nil {
		return []models.Message{}, err
	}
	return messages, nil
}

func (r *Repository) getGroupBySessionIdMap(chats []models.Chat) (map[uint]domain.Group, error) {
	groups, err := r.getAllGroupForChats(chats)
	if err != nil {
		return nil, err
	}
	groupBySessionID := make(map[uint]domain.Group)
	for _, group := range groups {
		ownerGroup := r.convertGroupModelToDomain(group)
		groupBySessionID[group.SessionID] = ownerGroup
	}
	return groupBySessionID, nil
}

func (r *Repository) getMessagesByChatIdMap(chats []models.Chat) (map[uint][]domain.Message, error) {
	messages, err := r.getAllMessagesForChats(chats)
	if err != nil {
		return nil, err
	}
	messagesByChatID := make(map[uint][]domain.Message)
	for _, msg := range messages {
		domainMsg := r.convertMessage(context.Background(), &msg)
		messagesByChatID[msg.ChatID] = append(messagesByChatID[msg.ChatID], domainMsg)
	}
	return messagesByChatID, nil
}

func (r *Repository) getUsersByGroupId(tx *gorm.DB, groupId uint) ([]models.User, error) {
	var users []models.User
	err := tx.Model(&models.User{}).
		Joins("INNER JOIN group_members ON users.id = group_members.user_id").
		Where("group_members.group_id = ?", groupId).
		Scan(&users).Error
	return users, err
}

func extractUserIDs(users []models.User) []uint {
	userIDs := make([]uint, 0, len(users))
	for _, u := range users {
		userIDs = append(userIDs, u.ID)
	}
	return userIDs
}

func (r *Repository) getAllGroupMembersForUsers(tx *gorm.DB, userIDs []uint) ([]models.GroupMember, error) {
	var groupMembers []models.GroupMember
	err := tx.Where("user_id IN ?", userIDs).Find(&groupMembers).Error
	return groupMembers, err
}

func extractUniqueGroupIDs(groupMembers []models.GroupMember) []uint {
	groupIDSet := make(map[uint]bool)
	for _, gm := range groupMembers {
		groupIDSet[gm.GroupID] = true
	}
	groupIDs := make([]uint, 0, len(groupIDSet))
	for gid := range groupIDSet {
		groupIDs = append(groupIDs, gid)
	}
	return groupIDs
}

func (r *Repository) getGroupsByIds(tx *gorm.DB, groupIDs []uint) ([]models.Group, error) {
	if len(groupIDs) == 0 {
		return []models.Group{}, nil
	}
	var groups []models.Group
	err := tx.Where("id IN ?", groupIDs).
		Preload("Session").
		Find(&groups).Error
	return groups, err
}

func buildGroupsMap(groups []models.Group) map[uint]models.Group {
	groupsByID := make(map[uint]models.Group, len(groups))
	for _, g := range groups {
		groupsByID[g.ID] = g
	}
	return groupsByID
}

func (r *Repository) buildUserGroupsMaps(
	groupMembers []models.GroupMember,
	groupsByID map[uint]models.Group,
) (map[uint][]domain.Group, map[uint]domain.Group) {
	userGroupsMap := make(map[uint][]domain.Group)
	userRootGroupMap := make(map[uint]domain.Group)
	for _, gm := range groupMembers {
		groupModel, exists := groupsByID[gm.GroupID]
		if !exists {
			continue
		}
		domainGroup := r.convertGroupModelToDomain(groupModel)
		userGroupsMap[gm.UserID] = append(userGroupsMap[gm.UserID], domainGroup)
		if gm.IsOwner {
			userRootGroupMap[gm.UserID] = domainGroup
		}
	}
	return userGroupsMap, userRootGroupMap
}

func (r *Repository) convertGroupModelToDomain(g models.Group) domain.Group {
	return domain.Group{
		ID:          g.ID,
		Name:        g.Name,
		Description: g.Description,
		RootSession: domain.Session{ID: g.Session.ID},
	}
}

func (r *Repository) buildDomainUsers(
	users []models.User,
	userGroupsMap map[uint][]domain.Group,
	userRootGroupMap map[uint]domain.Group,
) []domain.User {
	result := make([]domain.User, 0, len(users))
	for _, u := range users {
		result = append(result, domain.User{
			ID:        u.ID,
			Name:      u.Name,
			Password:  u.Password,
			Email:     u.Email,
			RootGroup: userRootGroupMap[u.ID],
			Groups:    userGroupsMap[u.ID],
		})
	}
	return result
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

// --------------------------- internal ----------------------------------
// -----------------------------------------------------------------------
