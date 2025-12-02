package handler

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"ecler.com/m/domain"
	"ecler.com/m/dto"
	"github.com/gin-gonic/gin"
)

type Service interface {
	CreateUser(context.Context, domain.User) error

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

/// TODO: с маленькой буквы все методы, чтобы можно было экспортировать только сам handler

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
		userGroup := group.Group("/users")
		{
			userGroup.POST("", h.CreateUser)
		}

		// TODO: id -> chat_id
		chatGroup := group.Group("/chats")
		{
			chatGroup.POST("", h.CreateChat)
			chatGroup.GET("", h.GetChats)
			chatGroup.GET("/:id", h.GetChat)
			chatGroup.DELETE("/:id", h.DeleteChat)

			chatById := chatGroup.Group("/:id")

			messagesGroup := chatById.Group("/messages")
			{
				messagesGroup.GET("", h.getChatHistory)
				messagesGroup.POST("", h.SendMsg)
			}

		}
		// TODO: id -> group_id
		groupGroup := group.Group("/groups")
		{
			groupGroup.GET("", h.GetGroups)
			groupGroup.POST("", h.CreateGroup)
			groupGroup.GET("/:id", h.GetGroup)
			groupGroup.DELETE("/:id", h.DeleteGroup)

			groupById := groupGroup.Group("/:id")

			membersGroup := groupById.Group("/members")
			{
				membersGroup.GET("", h.getGroupMembers)
			}

		}

	}

	// h.r.GET("/users", ReadUsers)
	// h.r.GET("/users/:id", ShowUser)
	// h.r.PUT("/users/:id", UpdateUser)
	// h.r.DELETE("/users/:id", DeleteUser)

}

func (c Handler) ServeAndListen() {
	if err := c.r.Run(":" + c.port); err != nil {
		log.Printf("failed to run server: %v", err)
	}
}

func (h Handler) CreateUser(c *gin.Context) {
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

func (h Handler) CreateChat(c *gin.Context) {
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

func (h Handler) GetChats(c *gin.Context) {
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

func (h Handler) GetChat(c *gin.Context) {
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

func (h Handler) DeleteChat(c *gin.Context) {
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

func (h Handler) GetGroups(c *gin.Context) {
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

func (h Handler) CreateGroup(c *gin.Context) {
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

// TODO: rename and use every time we need to extract uint id
func getIdUint(c *gin.Context) (uint, error) {
	groupIdStr := c.Param("id")

	groupId, err := strconv.Atoi(groupIdStr)

	if err != nil && groupId <= 0 {
		return 0, fmt.Errorf("invalid param uint group ID expected")
	}
	return uint(groupId), nil
}

func (h Handler) GetGroup(c *gin.Context) {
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

func (h Handler) DeleteGroup(c *gin.Context) {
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

func (h Handler) SendMsg(c *gin.Context) {
	chatId, err := getIdUint(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	var msg dto.SendMsgRequest

	err = c.Bind(&msg)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	domainMsg := domain.Message{
		ChatID:  chatId,
		UserID:  msg.UserId,
		Content: domain.MessageContent(msg.Content),
		Mode:    domain.MessageMode("chat"),
	}

	err = h.s.SendMsg(c.Request.Context(), domainMsg)

	if err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, struct{}{})
}

// func ReadUsers(c *gin.Context) {
// 	// Parse body

// 	// Create user
// 	rep := repository.NewRepository()
// 	rep.ConenctToDB()
// 	us, err := rep.ReadUsers()
// 	if err != nil {
// 		log.Println("ReadUsers: reading users failed")
// 		return
// 	}

// 	// Return JSON response
// 	c.JSON(http.StatusOK, gin.H{
// 		"message": "ReadUsers",
// 		"users":   &us,
// 	})
// }

// func ShowUser(c *gin.Context) {
// 	// get id or ur
// 	id := c.Param("id")

// 	// find user

// 	rep := repository.NewRepository()
// 	rep.ConenctToDB()
// 	u, err := rep.ShowUser(id)
// 	if err != nil {
// 		log.Println("ShowUser: reading user failed")
// 		c.Status(404)
// 		c.JSON(http.StatusNotFound,
// 			gin.H{
// 				"status":  "failed",
// 				"message": "user not found",
// 			})
// 		return
// 	}

// 	// return respons
// 	c.JSON(http.StatusOK,
// 		gin.H{
// 			"user": u,
// 		},
// 	)
// }

// func UpdateUser(c *gin.Context) {
// 	// get id from the URL
// 	id := c.Param("id")

// 	// get data from body req

// 	var UpdateBody struct {
// 		Name string
// 	}

// 	c.Bind(&UpdateBody)
// 	// find user

// 	rep := repository.NewRepository()
// 	rep.ConenctToDB()
// 	u, err := rep.UpdateUser(id, UpdateBody.Name)
// 	if err != nil {
// 		log.Println("UpdateUser: updating user failed")
// 		c.Status(409)
// 		c.JSON(http.StatusNotFound,
// 			gin.H{
// 				"status": "failed",
// 			})
// 		return
// 	}
// 	// response with it
// 	c.JSON(http.StatusOK,
// 		gin.H{
// 			"user": u,
// 		},
// 	)
// }

// func DeleteUser(c *gin.Context) {
// 	id := c.Param("id")
// 	rep := repository.NewRepository()
// 	rep.ConenctToDB()
// 	err := rep.DeleteUser(id)

// 	if err != nil {
// 		c.Status(http.StatusNoContent)
// 		return
// 	}

// 	c.Status(http.StatusOK)
// }
