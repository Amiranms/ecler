package main

import (
	"log"

	"ecler.com/m/internal/initializers"
	"ecler.com/m/internal/models"
)

func main() {
	initializers.LoadEnvVariables()
	db, err := initializers.ConnectToDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to connect to db: %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("Failed to ping: %v", err)
	}
	err = db.AutoMigrate(
		&models.User{},
		&models.RootSession{},
		&models.Group{},
		&models.GroupMember{},
		&models.Chat{},
		&models.Message{},
		&models.Material{},
		&models.AuthSession{},
		&models.GroupInvitation{},
	)
	if err != nil {
		log.Fatalf("Migrations failed: %v", err)
	}
	log.Println("Migrations successfuly done")
}
