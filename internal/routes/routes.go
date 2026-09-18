package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/bibashjaprel/altia-auth/config"
	"github.com/bibashjaprel/altia-auth/internal/handler"
	"github.com/bibashjaprel/altia-auth/internal/middleware"
)

// RegisterAuthRoutes wires the auth endpoints onto the given router group.
func RegisterAuthRoutes(rg *gin.RouterGroup, cfg *config.Config, authHandler *handler.AuthHandler) {
	auth := rg.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.Refresh)
		auth.POST("/logout", authHandler.Logout)

		protected := auth.Group("")
		protected.Use(middleware.RequireAuth(cfg.JWTAccessSecret))
		{
			protected.GET("/user", authHandler.Me)
		}
	}
}
