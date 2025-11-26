package controllers

import (
	"fmt"
	"log"
	"net/http"

	"ecler.com/m/initializers"
	"ecler.com/m/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateUser(c *gin.Context) {
	// Parse body
	var body struct {
		Text string
		Body string
	}
	c.Bind(&body)

	// Create user
	u := models.TestUser{Name: "Amiran"}
	r := initializers.DB.Create(&u)
	if r.Error != nil {
		log.Fatal("CreateUser: failed to create a user")
	}
	// Return JSON response
	c.JSON(http.StatusOK, gin.H{
		"message": "create",
		"user":    &u,
		"body":    body.Body,
		"text":    body.Text,
	})
}

func ReadUsers(c *gin.Context) {
	// Parse body

	// Create user
	var us []models.TestUser
	initializers.DB.Find(&us)
	// Return JSON response
	c.JSON(http.StatusOK, gin.H{
		"message": "ReadUsers",
		"users":   us,
	})
}

func ShowUser(c *gin.Context) {
	// get id or ur
	id := c.Param("id")

	// find user

	var u models.TestUser

	initializers.DB.First(&u, id)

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
	fmt.Println(UpdateBody)
	// find user
	var u models.TestUser

	initializers.DB.First(&u, id)

	// update user
	initializers.DB.Model(&u).Updates(models.TestUser{Name: UpdateBody.Name})

	// response with it
	c.JSON(http.StatusOK,
		gin.H{
			"user": u,
		},
	)
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	db := initializers.DB
	_, err := gorm.G[models.TestUser](db).Where("id = ?", id).Delete(c)

	if err != nil {
		c.Status(http.StatusNoContent)
		return
	}

	c.Status(http.StatusOK)

}
