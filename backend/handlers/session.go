package handlers

import (
	"net/http"
	"time"

	"coe-hall-ticket/config"

	"github.com/gin-gonic/gin"
)

type CreateSessionRequest struct {
	Title               string  `json:"title" binding:"required"`
	ExamFrom            string  `json:"exam_from" binding:"required"`
	ExamTo              string  `json:"exam_to" binding:"required"`
	AttendanceThreshold float64 `json:"attendance_threshold" binding:"required"`
}

func CreateSession(c *gin.Context) {
	var req CreateSessionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session details"})
		return
	}

	from, err1 := time.Parse("2006-01-02", req.ExamFrom)
	to, err2 := time.Parse("2006-01-02", req.ExamTo)

	if err1 != nil || err2 != nil || to.Before(from) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid exam dates"})
		return
	}

	if req.AttendanceThreshold < 0 || req.AttendanceThreshold > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Attendance threshold must be between 0 and 100"})
		return
	}

	userID := c.GetInt("user_id")

	result, err := config.DB.Exec(`
        INSERT INTO exam_sessions
        (title, exam_from, exam_to, attendance_threshold, created_by)
        VALUES (?, ?, ?, ?, ?)`,
		req.Title,
		req.ExamFrom,
		req.ExamTo,
		req.AttendanceThreshold,
		userID,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create exam session"})
		return
	}

	sessionID, err := result.LastInsertId()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not retrieve session ID"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Exam session created successfully",
		"session": gin.H{
			"id":                   sessionID,
			"title":                req.Title,
			"exam_from":            req.ExamFrom,
			"exam_to":              req.ExamTo,
			"attendance_threshold": req.AttendanceThreshold,
			"session_status":       "draft",
			"created_by":           userID,
		},
	})
}
