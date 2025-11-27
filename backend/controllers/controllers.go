package controllers

import (
	"log"
	"net/http"

	"ecler.com/m/repository"
	"github.com/gin-gonic/gin"
)

type Service interface {
}

type Controllers struct {
	port    string
	service Service
	r       *gin.Engine
}

func NewControllers(port string, service Service) *Controllers {

	return &Controllers{
		port:    port,
		service: service,
		r:       gin.Default(),
	}
}

func (c Controllers) Init() {

	// Define a simple GET endpoint
	c.r.GET("/ping", func(c *gin.Context) {
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	c.r.POST("/create", CreateUser)
	c.r.GET("/users", ReadUsers)
	c.r.GET("/users/:id", ShowUser)
	c.r.PUT("/users/:id", UpdateUser)
	c.r.DELETE("/users/:id", DeleteUser)

}

func (c Controllers) Serve() {
	if err := c.r.Run(":" + c.port); err != nil {
		log.Println("failed to run server: %v", err)
	}
}

func CreateUser(c *gin.Context) {
	// Parse body
	var body struct {
		Name string
		Text string
		Body string
	}
	c.Bind(&body)

	// Create user
	rep := repository.NewRepository()
	rep.ConenctToDB()
	u, err := rep.CreateUser(body.Name)

	if err != nil {
		log.Println("CreateUser: user creation failed")
		return
	}
	// Return JSON response
	c.JSON(http.StatusOK, gin.H{
		"message": "create",
		"user":    u,
		"body":    body.Body,
		"text":    body.Text,
	})
}

func ReadUsers(c *gin.Context) {
	// Parse body

	// Create user
	rep := repository.NewRepository()
	rep.ConenctToDB()
	us, err := rep.ReadUsers()
	if err != nil {
		log.Println("ReadUsers: reading users failed")
		return
	}

	// Return JSON response
	c.JSON(http.StatusOK, gin.H{
		"message": "ReadUsers",
		"users":   &us,
	})
}

func ShowUser(c *gin.Context) {
	// get id or ur
	id := c.Param("id")

	// find user

	rep := repository.NewRepository()
	rep.ConenctToDB()
	u, err := rep.ShowUser(id)
	if err != nil {
		log.Println("ShowUser: reading user failed")
		c.Status(404)
		c.JSON(http.StatusNotFound,
			gin.H{
				"status":  "failed",
				"message": "user not found",
			})
		return
	}

	// return respons
	c.JSON(http.StatusOK,
		gin.H{
			"user": u,
		},
	)
}

func UpdateUser(c *gin.Context) {
	// get id from the URL
	id := c.Param("id")

	// get data from body req

	var UpdateBody struct {
		Name string
	}

	c.Bind(&UpdateBody)
	// find user

	rep := repository.NewRepository()
	rep.ConenctToDB()
	u, err := rep.UpdateUser(id, UpdateBody.Name)
	if err != nil {
		log.Println("UpdateUser: updating user failed")
		c.Status(409)
		c.JSON(http.StatusNotFound,
			gin.H{
				"status": "failed",
			})
		return
	}
	// response with it
	c.JSON(http.StatusOK,
		gin.H{
			"user": u,
		},
	)
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	rep := repository.NewRepository()
	rep.ConenctToDB()
	err := rep.DeleteUser(id)

	if err != nil {
		c.Status(http.StatusNoContent)
		return
	}

	c.Status(http.StatusOK)
}
