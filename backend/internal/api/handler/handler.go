package handler

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"ecler.com/m/internal/api/dto"
	"ecler.com/m/internal/domain"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// TODO: error string have to be replaced with variables

type Service interface {
	CreateUser(context.Context, domain.User) error
	GetUser(context.Context, string) (domain.User, error)
	GetUserByID(context.Context, uint) (domain.User, error)
	UpdateUserName(context.Context, uint, string) (domain.User, error)
	Login(context.Context, string, string) (domain.User, error)
	CreateAuthSession(context.Context, domain.AuthSession) (domain.AuthSession, error)
	UpdateAuthSessionRefreshToken(context.Context, string, string) (domain.AuthSession, error)
	RevokeSession(context.Context, domain.AuthSession) error

	GetUserRootChat(context.Context, uint) (domain.Chat, error)
	CreateChat(context.Context, uint) (domain.Chat, error)
	CreateUserChat(context.Context, uint) (domain.Chat, error)
	GetChats(context.Context) ([]domain.Chat, error)
	GetUserChats(context.Context, string) ([]domain.Chat, error)
	GetChat(context.Context, uint) (domain.Chat, error)
	DeleteChat(context.Context, uint) error

	GetChatHistory(context.Context, uint) ([]domain.Message, error)
	SendMsg(context.Context, domain.Message) error

	GetGroups(context.Context) ([]domain.Group, error)
	GetUserGroups(context.Context, string) ([]domain.Group, error)
	CreateGroup(context.Context, string) (domain.Group, error)
	GetGroup(context.Context, uint) (domain.Group, error)
	DeleteGroup(context.Context, uint) error
	GetGroupMembers(context.Context, uint) ([]domain.User, error)
	InviteUser(context.Context, domain.GroupInvitation) error
	DeleteUser(context.Context, uint) error
}

type Handler struct {
	port string
	s    Service
	r    *gin.Engine
	tm   tokenManager
}

func NewHandler(secret, port string, service Service) *Handler {
	tm := NewtokenManager(secret)
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	return &Handler{
		port: port,
		s:    service,
		r:    r,
		tm:   tm,
	}
}

func (h Handler) Init() {
	h.r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	group := h.r.Group("api/v1")
	{
		authGroup := group.Group("/auth")
		{
			authGroup.POST("/signin", h.login)
			authGroup.POST("/signup", h.signUp)
			authGroup.POST("/refresh", h.refresh)
			authGroup.POST("/logout", h.logout)
		}
		protected := group.Group("")
		protected.Use(h.authMiddleware())
		{
			userGroup := protected.Group("/users")
			{
				userGroup.GET("", h.getUser)
				userGroup.PATCH("", h.updateCurrentUser)
				userGroup.DELETE("", h.deleteCurrentUser)
				userGroup.GET("/chats", h.getUserChats)
				userGroup.GET("/groups", h.getUserGroups)
			}
			chatGroup := protected.Group("/chats")
			{
				chatGroup.POST("", h.createChat)
				chatGroup.GET("", h.getChats)
				chatGroup.GET("/root", h.getUserRootChat)
				chatGroup.GET("/:id", h.getChat)
				chatGroup.DELETE("/:id", h.deleteChat)
				chatById := chatGroup.Group("/:id")
				messagesGroup := chatById.Group("/messages")
				{
					messagesGroup.GET("", h.getChatHistory)
					messagesGroup.POST("", h.sendMsg)
				}
			}
			groupGroup := protected.Group("/groups")
			{
				groupGroup.GET("", h.getGroups)
				groupGroup.POST("", h.createGroup)
				groupGroup.GET("/:id", h.getGroup)
				groupGroup.DELETE("/:id", h.deleteGroup)
				groupById := groupGroup.Group("/:id")
				{
					groupById.POST("/invite", h.inviteUser)
				}
				membersGroup := groupById.Group("/members")
				{
					membersGroup.GET("", h.getGroupMembers)
				}
			}
		}
	}
}

func (c Handler) ServeAndListen() {
	if err := c.r.Run(":" + c.port); err != nil {
		log.Printf("failed to run server: %v", err)
	}
}

func (h Handler) signUp(c *gin.Context) {
	var body dto.SignUpRequest
	c.Bind(&body)

	hashedPassword, err := h.tm.HashPassword(body.Password)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
	}

	u := domain.User{
		Name:     body.Name,
		Email:    body.Email,
		Password: hashedPassword,
	}

	err = h.s.CreateUser(c.Request.Context(), u)
	if err != nil {
		log.Println("CreateUser: user creation failed")
		c.JSON(http.StatusConflict, gin.H{
			"error": fmt.Errorf("user creation failed:%w", err).Error(),
		},
		)
		return
	}

	res := &dto.CreatedUserResponse{
		Status: "ok",
		Name:   u.Name,
		Email:  u.Email,
	}
	c.JSON(http.StatusOK, res)
}

func (h Handler) getUser(c *gin.Context) {
	email := c.Query("email")

	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid query param. User email expected",
		})
		return
	}
	u, err := h.s.GetUser(c.Request.Context(), email)

	if err != nil {
		c.JSON(http.StatusConflict, err)
		return
	}
	u.Password = ""
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"user":   u,
	})
}

func (h Handler) updateCurrentUser(c *gin.Context) {
	user, err := h.getUserFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var body dto.UpdateUserRequest
	if err := c.Bind(&body); err != nil || body.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	updated, err := h.s.UpdateUserName(c.Request.Context(), user.ID, body.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update user"})
		return
	}

	updated.Password = ""
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"user":   updated,
	})
}

func (h Handler) createChat(c *gin.Context) {
	user, err := h.getUserFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	chat, err := h.s.CreateUserChat(c.Request.Context(), user.ID)

	if err != nil {
		c.JSON(http.StatusConflict, err)
		return
	}

	res := dto.CreatedChatResponse{
		Status: "ok",
		ChatId: chat.ID,
	}

	c.JSON(http.StatusOK, res)
}

func (h Handler) getUserRootChat(c *gin.Context) {
	user, err := h.getUserFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	chat, err := h.s.GetUserRootChat(c.Request.Context(), user.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	res := dto.ChatResponse{
		Status: "ok",
		Chat:   chat,
	}

	c.JSON(http.StatusOK, res)
}

func (h Handler) getUserChats(c *gin.Context) {
	email := c.Query("email")

	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid query param. User email expected",
		})
		return
	}

	chats, err := h.s.GetUserChats(c.Request.Context(), email)
	if err != nil {
		c.JSON(http.StatusConflict, err)
		return
	}

	res := dto.ChatsResponse{
		Status: "ok",
		Chats:  chats,
	}

	c.JSON(http.StatusOK, res)
}

func (h Handler) getChats(c *gin.Context) {
	chats, err := h.s.GetChats(c.Request.Context())

	if err != nil {
		c.JSON(http.StatusConflict, err)
		return
	}

	res := dto.ChatsResponse{
		Status: "ok",
		Chats:  chats,
	}

	c.JSON(http.StatusOK, res)
}

func (h Handler) getChat(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid query param. Chat `id` expected",
		})
		return
	}

	chat, err := h.s.GetChat(c.Request.Context(), uint(id))

	if err != nil {
		c.JSON(http.StatusNotFound, err)
		return
	}

	res := dto.ChatResponse{
		Status: "ok",
		Chat:   chat,
	}

	c.JSON(http.StatusOK, res)
}

func (h Handler) deleteChat(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid query param. Chat `id` expected",
		})
		return
	}

	err = h.s.DeleteChat(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusConflict, err)
		return
	}

	c.JSON(http.StatusOK, struct{}{})
}

func (h Handler) getGroups(c *gin.Context) {
	groups, err := h.s.GetGroups(c.Request.Context())
	if err != nil {
		log.Println("GetGroups: failed to get all groups")
		c.JSON(http.StatusConflict, fmt.Errorf("getting groups failed:%w", err))
		return
	}
	res := dto.GroupsResponse{
		Status: "ok",
		Groups: groups,
	}
	c.JSON(http.StatusOK, res)
}

func (h Handler) getUserGroups(c *gin.Context) {
	email := c.Query("email")

	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid query param. User email expected",
		})
		return
	}

	groups, err := h.s.GetUserGroups(c.Request.Context(), email)
	if err != nil {
		log.Println("GetUserGroups: failed to get user groups")
		c.JSON(http.StatusConflict, fmt.Errorf("getting user groups failed:%w", err))
		return
	}

	res := dto.GroupsResponse{
		Status: "ok",
		Groups: groups,
	}
	c.JSON(http.StatusOK, res)
}

func (h Handler) deleteCurrentUser(c *gin.Context) {
	user, err := h.getUserFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := h.s.DeleteUser(c.Request.Context(), user.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete user"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h Handler) createGroup(c *gin.Context) {
	var owner dto.CreateGroupRequest
	c.Bind(&owner)

	g, err := h.s.CreateGroup(c.Request.Context(), owner.Email)

	if err != nil {
		log.Println("GetGroups: create group failed")
		errStr := fmt.Errorf("create group failed:%w", err).Error()
		c.JSON(http.StatusConflict, gin.H{"error": errStr})
		return
	}

	res := dto.CreatedGroupResponse{
		Status: "ok",
		Group:  g,
	}

	c.JSON(http.StatusOK, res)
}

func getIdUint(c *gin.Context) (uint, error) {
	groupIdStr := c.Param("id")

	groupId, err := strconv.Atoi(groupIdStr)

	if err != nil && groupId <= 0 {
		return 0, fmt.Errorf("invalid param uint group ID expected")
	}
	return uint(groupId), nil
}

func (h Handler) getGroup(c *gin.Context) {
	groupId, err := getIdUint(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	g, err := h.s.GetGroup(c.Request.Context(), groupId)

	if err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	res := dto.GroupResponse{
		Status: "ok",
		Group:  g,
	}
	c.JSON(http.StatusOK, res)
}

func (h Handler) deleteGroup(c *gin.Context) {
	groupId, err := getIdUint(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	err = h.s.DeleteGroup(c.Request.Context(), groupId)

	if err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func (h Handler) getGroupMembers(c *gin.Context) {
	grouId, err := getIdUint(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	members, err := h.s.GetGroupMembers(c.Request.Context(), grouId)

	if err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	res := dto.GroupMembersResponse{
		Status:  "ok",
		Members: members,
	}

	c.JSON(http.StatusOK, res)
}

func (h Handler) getChatHistory(c *gin.Context) {
	chatId, err := getIdUint(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	msgs, err := h.s.GetChatHistory(c.Request.Context(), chatId)

	if err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	res := dto.ChatHistoryResponse{
		Status:   "ok",
		ChatId:   chatId,
		Messages: msgs,
	}

	c.JSON(http.StatusOK, res)
}

func (h Handler) login(c *gin.Context) {
	var body dto.LoginRequest
	if err := c.Bind(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	user, err := h.s.Login(c.Request.Context(), body.Email, body.Password)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	ok := h.tm.CompareHashAndPassword(user.Password, body.Password)
	if !ok {
		c.JSON(
			http.StatusConflict,
			gin.H{"error": "Invalid credentials"},
		)
		return
	}

	refreshToken, _ := GenerateRefreshToken()
	refreshTokenHashed := HashRefreshToken(refreshToken)

	ss := domain.AuthSession{
		UserID:      user.ID,
		RefreshHash: refreshTokenHashed,
		UserAgent:   c.Request.UserAgent(),
		IPAddress:   c.ClientIP(),
		ExpiresAt:   time.Now().Add(30 * 24 * time.Hour),
	}
	ss, err = h.s.CreateAuthSession(c.Request.Context(), ss)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "AuthSession creation failed",
		})
		return
	}

	token, err := h.tm.GenerateAccessTokenWithClaims(ss, user)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.SetCookie(
		"refresh_token",
		refreshToken,
		30*24*60*60,
		"/",
		"",
		false, // secure
		true,  // httpOnly
	)

	res := dto.LoginResponse{
		Status: "ok",
		Token:  token,
	}

	c.JSON(http.StatusOK, res)
}

func (h Handler) sendMsg(c *gin.Context) {
	chatId, err := getIdUint(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.getUserFromContext(c)
	if err != nil {
		// TODO: parse msg
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	var msg dto.SendMsgRequest
	if err := c.Bind(&msg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	domainMsg := domain.Message{
		ChatID:  chatId,
		UserID:  user.ID,
		Content: domain.MessageContent(msg.Content),
		Mode:    domain.MessageMode("chat"),
	}
	err = h.s.SendMsg(c.Request.Context(), domainMsg)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, struct{}{})
}

func (h Handler) refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Failed to get refresh token from cookie",
		})
		return
	}

	refreshTokenHashed := HashRefreshToken(refreshToken)
	newRefresh, err := GenerateRefreshToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate refresh token",
		})
		return
	}
	newRefreshTokenHashed := HashRefreshToken(newRefresh)

	ss, err := h.s.UpdateAuthSessionRefreshToken(c.Request.Context(), refreshTokenHashed, newRefreshTokenHashed)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid or expired refresh token",
		})
		return
	}

	user, err := h.s.GetUserByID(c.Request.Context(), ss.UserID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "session owner not found",
		})
	}

	accessToken, err := h.tm.GenerateAccessTokenWithClaims(ss, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "generate access token failed",
		})
		return
	}

	c.SetCookie("refresh_token", newRefresh, 30*24*60*60, "/", "", false, true)

	res := dto.RefreshResponse{
		Status: "ok",
		Token:  accessToken,
	}

	c.JSON(http.StatusOK, res)
}

func (h Handler) logout(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Failed to get refresh token from cookie",
		})
		return
	}

	refreshTokenHashed := HashRefreshToken(refreshToken)

	err = h.s.RevokeSession(c.Request.Context(), domain.AuthSession{RefreshHash: refreshTokenHashed})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to revoke session",
		})
		return
	}

	c.JSON(http.StatusOK, "")
}

func (h Handler) inviteUser(c *gin.Context) {

	grouId, err := getIdUint(c)

	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	var body dto.InviteUserToGroupRequest
	if err := c.Bind(&body); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	gi := domain.GroupInvitation{
		GroupID:      grouId,
		InviterID:    body.FromId,
		InviteeEmail: body.ToEmail,
	}

	if err := h.s.InviteUser(c.Request.Context(), gi); err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"status": "ok",
	})
}

func (h Handler) getUserFromContext(c *gin.Context) (domain.User, error) {
	uVal, exists := c.Get("user")
	if !exists {
		return domain.User{}, fmt.Errorf("User not authenticated")
	}

	user, ok := uVal.(domain.User)
	if !ok {
		return domain.User{}, fmt.Errorf("invalid user in context")
	}
	return user, nil
}
