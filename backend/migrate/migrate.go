package main

import (
	"ecler.com/m/initializers"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConenctToDB()
}

func main() {

}
