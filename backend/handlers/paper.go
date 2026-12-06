package handlers

import (
	"net/http"
	"time"

	"coe-hall-ticket/config"

	"github.com/gin-gonic/gin"
)

type AddPaperRequest struct {
	CourseCode string `json:"course_code" binding:"required"`
	ExamDate   string `json:"exam_date" binding:"required"`
	TimeSlot   string `json:"time_slot" binding:"required"`
	HallHint   string `json:"hall_hint"`
}

func AddPaper(c *gin.Context) {
	sessionID := c.Param("id")

	var exists int
	err := config.DB.QueryRow(`
        SELECT COUNT(*) FROM exam_sessions
        WHERE id = ? AND status = '1'
        AND session_status = 'draft'
    `, sessionID).Scan(&exists)

	if err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Active draft session not found"})
		return
	}

	var req AddPaperRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid paper details"})
		return
	}

	examDate, err := time.Parse("2006-01-02", req.ExamDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid exam date"})
		return
	}

	var examFrom, examTo time.Time

	err = config.DB.QueryRow(`
        SELECT exam_from, exam_to
        FROM exam_sessions WHERE id = ?
    `, sessionID).Scan(&examFrom, &examTo)

	if err != nil || examDate.Before(examFrom) || examDate.After(examTo) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Paper date must be within the session dates"})
		return
	}

	result, err := config.DB.Exec(`
        INSERT INTO exam_session_papers
        (session_id, course_code, exam_date, time_slot, hall_hint)
        VALUES (?, ?, ?, ?, ?)
    `, sessionID, req.CourseCode, req.ExamDate, req.TimeSlot, req.HallHint)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not add paper"})
		return
	}

	paperID, _ := result.LastInsertId()

	c.JSON(http.StatusCreated, gin.H{
		"message": "Exam paper added successfully",
		"paper": gin.H{
			"id":          paperID,
			"session_id":  sessionID,
			"course_code": req.CourseCode,
			"exam_date":   req.ExamDate,
			"time_slot":   req.TimeSlot,
			"hall_hint":   req.HallHint,
		},
	})
}
