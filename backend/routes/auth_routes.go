package routes

import (
	"coe-hall-ticket/handlers"

	"github.com/gin-gonic/gin"
)

func SetupAuthRoutes(router *gin.Engine) {
	auth := router.Group("/api/auth")

	auth.POST("/login", handlers.Login)
}
