package main

import (
	"ecler.com/m/internal/api/handler"
	"ecler.com/m/internal/initializers"
	"ecler.com/m/internal/repository"
	"ecler.com/m/internal/service"
)

func init() {
	initializers.LoadEnvVariables()
}

func main() {
	r := repository.NewRepository()
	r.ConenctToDB()

	s := service.NewService(r)

	port := initializers.GetEnv("BACKEND_PORT", "3001")
	c := handler.NewHandler(port, s)

	c.Init()
	c.ServeAndListen()
}
