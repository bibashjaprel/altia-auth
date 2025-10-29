package main

import (
	"fmt"
	"go-api/config"
	"go-api/routes"
	"log"
)

func main() {
	config.LoadConfig()

	fmt.Printf("Starting %s on port %s\n", config.AppName, config.Port)

	router := routes.SetupRouter()

	if err := router.Run(":" + config.Port); err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}
