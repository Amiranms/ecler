package main

import (
	"log"

	"ecler.com/m/internal/initializers"
	"ecler.com/m/internal/models"
	"ecler.com/m/internal/repository"
)

func init() {
	initializers.LoadEnvVariables()
}

func main() {
	r := repository.NewRepository()
	r.ConenctToDB()
	db := r.GetDB()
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
	)

	if err != nil {
		log.Fatalf("Migrations failed: %v", err)
	}

	log.Println("Migrations successfuly done")

}
