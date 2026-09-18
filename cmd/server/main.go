package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/bibashjaprel/altia-auth/config"
	"github.com/bibashjaprel/altia-auth/internal/database"
	"github.com/bibashjaprel/altia-auth/internal/handler"
	"github.com/bibashjaprel/altia-auth/internal/repository"
	"github.com/bibashjaprel/altia-auth/internal/routes"
	"github.com/bibashjaprel/altia-auth/internal/service"
)

func main() {
	config.LoadConfig()
	cfg := config.Cfg

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewTokenRepository(db)

	authService := service.NewAuthService(cfg, userRepo, tokenRepo)
	authHandler := handler.NewAuthHandler(authService)

	router := gin.Default()
	routes.RegisterAuthRoutes(&router.RouterGroup, cfg, authHandler)

	log.Printf("%s listening on :%s", cfg.AppName, cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
