
package main

import (
	"net/http"

	"coe-hall-ticket/config"

	"github.com/gin-gonic/gin"
)

func main() {

	// Connect to MySQL
	config.ConnectDatabase()

	// Create Gin router
	router := gin.Default()

	// Health check API
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "CoE Hall Ticket Portal API is running!",
		})
	})

	// Start server
	router.Run(":8080")
}
