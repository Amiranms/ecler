package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		panic(".env not found")
	}

	dbHost := getEnv("DB_HOST", "localhost")
	dbUser := getEnv("POSTGRES_USER", "postgres")
	dbPassword := getEnv("POSTGRES_PASSWORD", "")
	dbName := getEnv("POSTGRES_DB", "ecler_storage")
	dbPort := getEnv("POSTGRES_PORT", "5432")
	dbSSLMode := getEnv("DB_SSLMODE", "disable")

	if dbPassword == "" {
		log.Fatal("DB_PASSWORD is not set")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		dbHost, dbUser, dbPassword, dbName, dbPort, dbSSLMode,
	)

	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	db, err := gorm.Open(postgres.Open(dsn), config)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to connect to db: %v", err)
	}

	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("Failed to ping: %v", err)
	}

	// migrations

	err = db.AutoMigrate(
		&User{},
		&RootSession{},
		&Group{},
		&GroupMember{},
		&Chat{},
		&Message{},
		&Material{},
	)
	if err != nil {
	}

	log.Println("Migrations successfuly done")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
