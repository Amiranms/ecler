package main

import (
	"ecler.com/m/handler"
	"ecler.com/m/initializers"
	"ecler.com/m/repository"
	"ecler.com/m/service"
)

func init() {
	initializers.LoadEnvVariables()
}

func main() {
	r := repository.NewRepository()
	r.ConenctToDB()

	s := service.NewService(r)

	port := initializers.GetEnv("BACKEND_PORT", "3000")
	c := handler.NewHandler(port, s)

	c.Init()
	c.ServeAndListen()
}
