package main

import (
	"net/http"

	"coe-hall-ticket/config"
	"coe-hall-ticket/routes"

	"coe-hall-ticket/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()
	config.LoadJWTSecret()

	router := gin.Default()

	// Authentication routes
	routes.SetupAuthRoutes(router)
	routes.SetupSessionRoutes(router)

	// Test API
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "CoE Hall Ticket Portal API is running!",
		})
	})

	router.GET(
		"/api/test/protected",
		middleware.AuthMiddleware(),
		middleware.RequireRole("coe_admin"),
		func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Admin access granted",
				"user_id": c.GetInt("user_id"),
				"role":    c.GetString("role"),
			})
		},
	)

	router.Run(":8080")
}
