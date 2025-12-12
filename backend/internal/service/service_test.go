package service

import (
	"context"
	"testing"

	"ecler.com/m/internal/domain"
)

func setupTestRepo(t *testing.T) *FileRepository {
	return NewFileRepositoryWithoutPersistence()
}

func TestService_CreateUser(t *testing.T) {
	repo := setupTestRepo(t)
	service := NewService(repo)
	ctx := context.Background()

	user := domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}

	err := service.CreateUser(ctx, user)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	createdUser, err := repo.GetUser(ctx, "test@example.com")
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}

	if createdUser.Name != "Test User" {
		t.Errorf("Expected name 'Test User', got '%s'", createdUser.Name)
	}

	if createdUser.Email != "test@example.com" {
		t.Errorf("Expected email 'test@example.com', got '%s'", createdUser.Email)
	}

	if createdUser.RootGroup.ID == 0 {
		t.Error("Expected root group to be created, but it wasn't")
	}

	if createdUser.RootGroup.Name != "Test User-root-group" {
		t.Errorf("Expected root group name 'Test User-root-group', got '%s'", createdUser.RootGroup.Name)
	}
}

func TestService_CreateGroup(t *testing.T) {
	repo := setupTestRepo(t)
	service := NewService(repo)
	ctx := context.Background()

	user := domain.User{
		Name:     "Owner",
		Email:    "owner@example.com",
		Password: "password123",
	}
	err := service.CreateUser(ctx, user)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	group, err := service.CreateGroup(ctx, "owner@example.com")
	if err != nil {
		t.Fatalf("CreateGroup failed: %v", err)
	}

	if group.ID == 0 {
		t.Error("Expected group to have ID, but got 0")
	}

	if group.Name != "Owner-root-group" {
		t.Errorf("Expected group name 'Owner-root-group', got '%s'", group.Name)
	}
}

func TestService_GetGroup(t *testing.T) {
	repo := setupTestRepo(t)
	service := NewService(repo)
	ctx := context.Background()

	user := domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := service.CreateUser(ctx, user)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	createdUser, err := repo.GetUser(ctx, "test@example.com")
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}

	groupID := createdUser.RootGroup.ID

	group, err := service.GetGroup(ctx, groupID)
	if err != nil {
		t.Fatalf("GetGroup failed: %v", err)
	}

	if group.ID != groupID {
		t.Errorf("Expected group ID %d, got %d", groupID, group.ID)
	}
}

func TestService_GetGroup_NotFound(t *testing.T) {
	repo := setupTestRepo(t)
	service := NewService(repo)
	ctx := context.Background()

	_, err := service.GetGroup(ctx, 999)
	if err == nil {
		t.Error("Expected error when getting non-existent group, got nil")
	}
}

func TestService_DeleteGroup(t *testing.T) {
	repo := setupTestRepo(t)
	service := NewService(repo)
	ctx := context.Background()

	user := domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := service.CreateUser(ctx, user)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	createdUser, err := repo.GetUser(ctx, "test@example.com")
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}

	groupID := createdUser.RootGroup.ID

	err = service.DeleteGroup(ctx, groupID)
	if err != nil {
		t.Fatalf("DeleteGroup failed: %v", err)
	}

	_, err = service.GetGroup(ctx, groupID)
	if err == nil {
		t.Error("Expected error when getting deleted group, got nil")
	}
}

func TestService_CreateChat(t *testing.T) {
	repo := setupTestRepo(t)
	service := NewService(repo)
	ctx := context.Background()

	user := domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := service.CreateUser(ctx, user)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	createdUser, err := repo.GetUser(ctx, "test@example.com")
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}

	groupID := createdUser.RootGroup.ID

	chat, err := service.CreateChat(ctx, groupID)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}

	if chat.ID == 0 {
		t.Error("Expected chat to have ID, but got 0")
	}

	if chat.Owner.ID != groupID {
		t.Errorf("Expected chat owner ID %d, got %d", groupID, chat.Owner.ID)
	}
}

func TestService_SendMsg(t *testing.T) {
	repo := setupTestRepo(t)
	service := NewService(repo)
	ctx := context.Background()

	user := domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := service.CreateUser(ctx, user)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	createdUser, err := repo.GetUser(ctx, "test@example.com")
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}

	groupID := createdUser.RootGroup.ID

	chat, err := service.CreateChat(ctx, groupID)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}

	msg := domain.Message{
		ChatID:  chat.ID,
		UserID:  createdUser.ID,
		Content: "Hello, world!",
		Mode:    "chat",
	}

	err = service.SendMsg(ctx, msg)
	if err != nil {
		t.Fatalf("SendMsg failed: %v", err)
	}

	history, err := service.GetChatHistory(ctx, chat.ID)
	if err != nil {
		t.Fatalf("GetChatHistory failed: %v", err)
	}

	if len(history) != 1 {
		t.Errorf("Expected 1 message, got %d", len(history))
	}

	if history[0].Content != "Hello, world!" {
		t.Errorf("Expected message content 'Hello, world!', got '%s'", history[0].Content)
	}
}

func TestService_GetChatHistory(t *testing.T) {
	repo := setupTestRepo(t)
	service := NewService(repo)
	ctx := context.Background()

	user := domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := service.CreateUser(ctx, user)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	createdUser, err := repo.GetUser(ctx, "test@example.com")
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}

	groupID := createdUser.RootGroup.ID

	chat, err := service.CreateChat(ctx, groupID)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}

	messages := []domain.Message{
		{ChatID: chat.ID, UserID: createdUser.ID, Content: "Message 1", Mode: "chat"},
		{ChatID: chat.ID, UserID: createdUser.ID, Content: "Message 2", Mode: "chat"},
		{ChatID: chat.ID, UserID: createdUser.ID, Content: "Message 3", Mode: "chat"},
	}

	for _, msg := range messages {
		err = service.SendMsg(ctx, msg)
		if err != nil {
			t.Fatalf("SendMsg failed: %v", err)
		}
	}

	history, err := service.GetChatHistory(ctx, chat.ID)
	if err != nil {
		t.Fatalf("GetChatHistory failed: %v", err)
	}

	if len(history) != 3 {
		t.Errorf("Expected 3 messages, got %d", len(history))
	}
}

func TestService_GetGroupMembers(t *testing.T) {
	repo := setupTestRepo(t)
	service := NewService(repo)
	ctx := context.Background()

	user := domain.User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	err := service.CreateUser(ctx, user)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	createdUser, err := repo.GetUser(ctx, "test@example.com")
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}

	groupID := createdUser.RootGroup.ID

	members, err := service.GetGroupMembers(ctx, groupID)
	if err != nil {
		t.Fatalf("GetGroupMembers failed: %v", err)
	}

	if len(members) == 0 {
		t.Error("Expected at least one member (the owner), got 0")
	}

	found := false
	for _, member := range members {
		if member.ID == createdUser.ID {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find the owner in group members")
	}
}
