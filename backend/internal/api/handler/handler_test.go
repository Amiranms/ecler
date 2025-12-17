package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"ecler.com/m/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type mockService struct{}

var test_secret = "test_secret"

func (m *mockService) CreateUser(ctx context.Context, user domain.User) error {
	return nil
}

func (m *mockService) GetUser(ctx context.Context, email string) (domain.User, error) {
	if email == "test@test.com" {
		return domain.User{ID: 1, Email: "test@test.com", Name: "Test"}, nil
	}
	return domain.User{}, nil
}

func (m *mockService) GetUserByID(ctx context.Context, id uint) (domain.User, error) {
	return domain.User{ID: id, Email: "test@test.com", Name: "Test"}, nil
}

func (m *mockService) CreateChat(ctx context.Context, groupId uint) (domain.Chat, error) {
	return domain.Chat{ID: 1}, nil
}

func (m *mockService) CreateUserChat(ctx context.Context, userID uint) (domain.Chat, error) {
	return domain.Chat{ID: 1}, nil
}

func (m *mockService) GetChats(ctx context.Context) ([]domain.Chat, error) {
	return []domain.Chat{{ID: 1}}, nil
}

func (m *mockService) GetUserChats(ctx context.Context, email string) ([]domain.Chat, error) {
	return []domain.Chat{{ID: 1}}, nil
}

func (m *mockService) GetChat(ctx context.Context, id uint) (domain.Chat, error) {
	return domain.Chat{ID: id}, nil
}

func (m *mockService) DeleteChat(ctx context.Context, id uint) error {
	return nil
}

func (m *mockService) GetChatHistory(ctx context.Context, chatId uint) ([]domain.Message, error) {
	return []domain.Message{}, nil
}

func (m *mockService) SendMsg(ctx context.Context, msg domain.Message) error {
	return nil
}

func (m *mockService) GetGroups(ctx context.Context) ([]domain.Group, error) {
	return []domain.Group{{ID: 1}}, nil
}

func (m *mockService) GetUserGroups(ctx context.Context, email string) ([]domain.Group, error) {
	return []domain.Group{{ID: 1}}, nil
}

func (m *mockService) CreateGroup(ctx context.Context, email string) (domain.Group, error) {
	return domain.Group{ID: 1}, nil
}

func (m *mockService) GetGroup(ctx context.Context, id uint) (domain.Group, error) {
	return domain.Group{ID: id}, nil
}

func (m *mockService) DeleteGroup(ctx context.Context, id uint) error {
	return nil
}

func (m *mockService) GetGroupMembers(ctx context.Context, groupId uint) ([]domain.User, error) {
	return []domain.User{}, nil
}

func (m *mockService) Login(ctx context.Context, email, password string) (domain.User, error) {
	return domain.User{ID: 1, Email: email, Name: "Test User"}, nil
}

func (m *mockService) CreateAuthSession(ctx context.Context, ss domain.AuthSession) (domain.AuthSession, error) {
	return ss, nil
}

func (m *mockService) UpdateAuthSessionRefreshToken(ctx context.Context, old, new string) (domain.AuthSession, error) {
	return domain.AuthSession{}, nil
}

func (m *mockService) RevokeSession(ctx context.Context, ss domain.AuthSession) error {
	return nil
}

func (m *mockService) InviteUser(ctx context.Context, gi domain.GroupInvitation) error {
	return nil
}

func (m *mockService) UpdateUserName(ctx context.Context, id uint, name string) (domain.User, error) {
	return domain.User{ID: id, Name: name, Email: "test@test.com"}, nil
}

func (m *mockService) DeleteUser(ctx context.Context, id uint) error {
	return nil
}

func (m *mockService) GetUserRootChat(ctx context.Context, userID uint) (domain.Chat, error) {
	return domain.Chat{ID: 1}, nil
}

func generateTestToken(userID uint, secret string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   "test@test.com",
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func TestCreateUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockSvc := &mockService{}

	h := NewHandler(test_secret, "3000", mockSvc)
	h.Init()

	body := map[string]string{
		"name":     "Test User",
		"email":    "test@test.com",
		"password": "password123",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/api/v1/auth/signup", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["status"] != "ok" {
		t.Errorf("expected status ok, got %v", resp["status"])
	}
}

func TestGetUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	os.Setenv("JWT_SECRET", test_secret)
	defer os.Unsetenv("JWT_SECRET")

	mockSvc := &mockService{}
	h := NewHandler(test_secret, "3000", mockSvc)
	h.Init()

	token, err := generateTestToken(1, test_secret)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	req := httptest.NewRequest("GET", "/api/v1/users?email=test@test.com", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestGetGroups(t *testing.T) {
	gin.SetMode(gin.TestMode)
	os.Setenv("JWT_SECRET", test_secret)
	defer os.Unsetenv("JWT_SECRET")

	mockSvc := &mockService{}
	h := NewHandler(test_secret, "3000", mockSvc)
	h.Init()

	token, err := generateTestToken(1, test_secret)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	req := httptest.NewRequest("GET", "/api/v1/groups", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}
