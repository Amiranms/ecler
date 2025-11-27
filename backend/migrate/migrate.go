package main

import (
	"log"

	"ecler.com/m/initializers"
	"ecler.com/m/models"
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
		log.Fatalf("Migrations failed: %v", err)
	}

	log.Println("Migrations successfuly done")

}
