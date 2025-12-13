package handler

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"ecler.com/m/internal/api/dto"
	"ecler.com/m/internal/domain"
	"github.com/gin-gonic/gin"
)

type Service interface {
	CreateUser(context.Context, domain.User) error
	GetUser(context.Context, string) (domain.User, error)
	Login(context.Context, string, string) (string, error)

	CreateChat(context.Context, uint) (domain.Chat, error)
	GetChats(context.Context) ([]domain.Chat, error)
	GetChat(context.Context, uint) (domain.Chat, error)
	DeleteChat(context.Context, uint) error

	GetChatHistory(context.Context, uint) ([]domain.Message, error)
	SendMsg(context.Context, domain.Message) error

	GetGroups(context.Context) ([]domain.Group, error)
	CreateGroup(context.Context, string) (domain.Group, error)
	GetGroup(context.Context, uint) (domain.Group, error)
	DeleteGroup(context.Context, uint) error

	GetGroupMembers(context.Context, uint) ([]domain.User, error)
}

type Handler struct {
	port string
	s    Service
	r    *gin.Engine
}

func NewHandler(port string, service Service) *Handler {
	return &Handler{
		port: port,
		s:    service,
		r:    gin.Default(),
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
			authGroup.POST("/login", h.login)
			authGroup.POST("/register", h.createUser)
		}
		protected := group.Group("")
		protected.Use(h.authMiddleware())
		{
			userGroup := protected.Group("/users")
			{
				userGroup.GET("", h.getUser)
			}
			chatGroup := protected.Group("/chats")
			{
				chatGroup.POST("", h.createChat)
				chatGroup.GET("", h.getChats)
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

func (h Handler) createUser(c *gin.Context) {
	var body dto.CreateUserRequest
	c.Bind(&body)

	u := domain.User{
		Name:     body.Name,
		Email:    body.Email,
		Password: body.Password,
	}

	err := h.s.CreateUser(c.Request.Context(), u)
	if err != nil {
		log.Println("CreateUser: user creation failed")
		c.JSON(http.StatusConflict, fmt.Errorf("user creation failed:%w", err))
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

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"user":   u,
	})
}

func (h Handler) createChat(c *gin.Context) {
	var body dto.CreateChatRequest
	c.Bind(&body)

	chat, err := h.s.CreateChat(c.Request.Context(), body.GroupId)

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
	token, err := h.s.Login(c.Request.Context(), body.Email, body.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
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
	userID, exists := c.Get("user_id")
	if !exists {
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
		UserID:  userID.(uint),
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
