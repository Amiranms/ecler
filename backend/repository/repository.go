package repository

import (
	"context"
	"fmt"
	"log"

	"ecler.com/m/domain"
	"ecler.com/m/initializers"
	"ecler.com/m/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) ConenctToDB() {
	GetEnv := initializers.GetEnv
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
	r.db, err = gorm.Open(postgres.Open(dsn), config)

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
}

func (r *Repository) GetDB() *gorm.DB {
	return r.db
}

func (r *Repository) CreateUser(ctx context.Context, user domain.User) error {
	u := models.User{
		Name:     user.Name,
		Email:    user.Email,
		Password: user.Password,
	}

	res := r.db.WithContext(ctx).Create(&u)
	if res.Error != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		log.Print("CreateUser: failed to create a user")
		return res.Error
	}
	return nil
}

// func (r *Repository) ReadUsers() ([]models.TestUser, error) {
// 	var us []models.TestUser
// 	res := r.db.Find(&us)
// 	if res.Error != nil {
// 		log.Println("Users not found in DB")
// 		return nil, res.Error
// 	}
// 	return us, nil
// }

// func (r *Repository) ShowUser(id string) (models.TestUser, error) {
// 	var u models.TestUser
// 	res := r.db.First(&u, id)
// 	if res.Error != nil {
// 		log.Println("ShowUser failed")
// 		return models.TestUser{}, res.Error
// 	}
// 	return u, nil
// }

// func (r *Repository) UpdateUser(id string, name string) (models.TestUser, error) {
// 	var u models.TestUser

// 	res := r.db.Model(&models.TestUser{}).Where("id = ?", id).Updates(models.TestUser{Name: name})
// 	if res.Error != nil {
// 		log.Println("Error while updating in db")
// 		return models.TestUser{}, res.Error
// 	}

// 	if res.RowsAffected == 0 {
// 		log.Println("User not found in db")
// 		return models.TestUser{}, fmt.Errorf("user not found")
// 	}

// 	r.db.First(&u, id)

// 	return u, nil
// }

// func (r *Repository) DeleteUser(id string) error {
// 	ctx := context.Background()
// 	_, err := gorm.G[models.TestUser](r.db).Where("id = ?", id).Delete(ctx)
// 	return err
// }
