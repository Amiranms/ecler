package main

import (
	"log"

	"ecler.com/m/internal/api/handler"
	"ecler.com/m/internal/initializers"
	"ecler.com/m/internal/repository"
	"ecler.com/m/internal/service"
)

func main() {
	ge := initializers.GetEnv
	secret := ge("SECRET", "default_secret")
	initializers.LoadEnvVariables()
	db, err := initializers.ConnectToDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	r := repository.NewRepository(db)
	s := service.NewService(r)
	port := initializers.GetEnv("BACKEND_PORT", "3001")
	c := handler.NewHandler(secret, port, s)
	c.Init()
	c.ServeAndListen()
}
