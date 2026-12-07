package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"coe-hall-ticket/config"

	"github.com/gin-gonic/gin"
)

type AddPaperRequest struct {
	SubjectID int    `json:"subject_id" binding:"required"`
	ExamDate  string `json:"exam_date" binding:"required"`
	TimeSlot  string `json:"time_slot" binding:"required"`
	HallHint  string `json:"hall_hint"`
}

func AddPaper(c *gin.Context) {
	sessionID := c.Param("id")

	var sessionExists int
	err := config.DB.QueryRow(`
		SELECT COUNT(*) FROM exam_sessions
		WHERE id = ?
		AND status = '1'
		AND session_status = 'draft'
	`, sessionID).Scan(&sessionExists)

	if err != nil || sessionExists == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Active draft session not found",
		})
		return
	}

	var req AddPaperRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error":   "Invalid paper details",
			"details": err.Error(),
		})
		return
	}

	// Fetch subject details from the database.
	var courseCode string
	var subjectName string

	err = config.DB.QueryRow(`
		SELECT subject_code, subject_name
		FROM subjects
		WHERE id = ?
		AND status = '1'
	`, req.SubjectID).Scan(&courseCode, &subjectName)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Active subject not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not fetch subject details",
		})
		return
	}

	examDate, err := time.Parse("2006-01-02", req.ExamDate)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid exam date",
		})
		return
	}

	var examFrom, examTo time.Time

	err = config.DB.QueryRow(`
		SELECT exam_from, exam_to
		FROM exam_sessions
		WHERE id = ?
		AND status = '1'
		AND session_status = 'draft'
	`, sessionID).Scan(&examFrom, &examTo)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Active draft session not found",
		})
		return
	}

	if examDate.Before(examFrom) || examDate.After(examTo) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Paper date must be within the session dates",
		})
		return
	}

	result, err := config.DB.Exec(`
		INSERT INTO exam_session_papers
		(session_id, course_code, exam_date, time_slot, hall_hint)
		VALUES (?, ?, ?, ?, ?)
	`, sessionID, courseCode, req.ExamDate, req.TimeSlot, req.HallHint)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not add paper",
		})
		return
	}

	paperID, err := result.LastInsertId()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not retrieve paper ID",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Exam paper added successfully",
		"paper": gin.H{
			"id":           paperID,
			"session_id":   sessionID,
			"subject_id":   req.SubjectID,
			"course_code":  courseCode,
			"subject_name": subjectName,
			"exam_date":    req.ExamDate,
			"time_slot":    req.TimeSlot,
			"hall_hint":    req.HallHint,
		},
	})
}

func GetSessionPapers(c *gin.Context) {
	sessionID := c.Param("id")

	var exists int

	err := config.DB.QueryRow(`
		SELECT COUNT(*)
		FROM exam_sessions
		WHERE id = ?
		AND status = '1'
	`, sessionID).Scan(&exists)

	if err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Active session not found",
		})
		return
	}

	rows, err := config.DB.Query(`
		SELECT
			esp.id,
			esp.course_code,
			s.subject_name,
			esp.exam_date,
			esp.time_slot,
			esp.hall_hint
		FROM exam_session_papers esp
		JOIN subjects s
			ON s.subject_code = esp.course_code
		WHERE esp.session_id = ?
		AND esp.status = '1'
		ORDER BY esp.exam_date, esp.id
	`, sessionID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not fetch scheduled papers",
		})
		return
	}
	defer rows.Close()

	papers := []gin.H{}

	for rows.Next() {
		var id int
		var courseCode, subjectName, timeSlot, hallHint string
		var examDate time.Time

		err := rows.Scan(
			&id,
			&courseCode,
			&subjectName,
			&examDate,
			&timeSlot,
			&hallHint,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not read scheduled papers",
			})
			return
		}

		papers = append(papers, gin.H{
			"id":           id,
			"course_code":  courseCode,
			"subject_name": subjectName,
			"exam_date":    examDate.Format("2006-01-02"),
			"time_slot":    timeSlot,
			"hall_hint":    hallHint,
		})
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not read scheduled papers",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"papers": papers,
	})
}
