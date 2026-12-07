package routes

import (
	"coe-hall-ticket/handlers"
	"coe-hall-ticket/middleware"

	"github.com/gin-gonic/gin"
)

func SetupSessionRoutes(router *gin.Engine) {
	coe := router.Group("/api/coe")

	coe.Use(middleware.AuthMiddleware())
	coe.Use(middleware.RequireRole("coe_admin"))

	coe.POST("/sessions", handlers.CreateSession)
	coe.GET("/sessions", handlers.GetSessions)
	coe.GET("/subjects", handlers.GetAvailableSubjects)
	coe.POST("/sessions/:id/papers", handlers.AddPaper)
	coe.GET("/sessions/:id/papers", handlers.GetSessionPapers)
	coe.POST("/sessions/:id/generate-tickets", handlers.GenerateTickets)
	coe.POST("/sessions/:id/release-tickets", handlers.ReleaseTickets)
	coe.GET("/sessions/:id/tickets", handlers.GetSessionTickets)
	coe.POST("/tickets/:id/revoke", handlers.RevokeTicket)
	coe.POST("/tickets/:id/regenerate", handlers.RegenerateTicket)

	student := router.Group("/api/student")

	student.Use(middleware.AuthMiddleware())
	student.Use(middleware.RequireRole("student"))

	student.GET("/tickets/mine", handlers.GetMyTickets)
	student.GET("/tickets/:id", handlers.GetMyTicketDetails)
}
