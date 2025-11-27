package main

import (
	"ecler.com/m/controllers"
	"ecler.com/m/initializers"
	"ecler.com/m/service"
)

func main() {
	s := service.Service{}
	port := initializers.GetEnv("BACKEND_PORT", "3000")
	c := controllers.NewControllers(port, s)

	c.Init()
	c.Serve()
}
