
package main

import (
	"net/http"

	"coe-hall-ticket/config"
	"coe-hall-ticket/middleware"
	"coe-hall-ticket/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()
	config.LoadJWTSecret()

	router := gin.Default()

	// CORS configuration
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
		},
		AllowCredentials: true,
	}))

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
