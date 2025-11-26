package initializers

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConenctToDB() {
	dbHost := GetEnv("DB_HOST", "localhost")
	dbUser := GetEnv("POSTGRES_USER", "postgres")
	dbPassword := GetEnv("POSTGRES_PASSWORD", "")
	dbName := GetEnv("POSTGRES_DB", "ecler_storage")
	dbPort := GetEnv("POSTGRES_PORT", "5432")
	dbSSLMode := GetEnv("DB_SSLMODE", "disable")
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

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), config)

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
}
