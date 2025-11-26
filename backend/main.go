package main

import (
	"log"
	"net/http"

	"ecler.com/m/controllers"
	"ecler.com/m/initializers"
	"ecler.com/m/models"

	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConenctToDB()
}

func main() {

	db := initializers.DB

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to connect to db: %v", err)
	}

	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("Failed to ping: %v", err)
	}

	// migrations

	err = db.AutoMigrate(
		&models.User{},
		&models.RootSession{},
		&models.Group{},
		&models.GroupMember{},
		&models.Chat{},
		&models.Message{},
		&models.Material{},
		&models.TestUser{},
		&models.TestPost2{},
	)

	if err != nil {
	}

	log.Println("Migrations successfuly done")

	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// Define a simple GET endpoint
	r.GET("/ping", func(c *gin.Context) {
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.POST("/create", controllers.CreateUser)
	r.GET("/users", controllers.ReadUsers)
	r.GET("/users/:id", controllers.ShowUser)
	r.PUT("/users/:id", controllers.UpdateUser)
	r.DELETE("/users/:id", controllers.DeleteUser)

	backendPort := initializers.GetEnv("BACKEND_PORT", "3000")
	if err := r.Run(":" + backendPort); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}

}
