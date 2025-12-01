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

// TODO: мне не нравится, что какие-то сущности мы идентифицируем по нормальным человекочитаемым вещам,
// а какие-то по id. Но видимо это неизбежно для group
