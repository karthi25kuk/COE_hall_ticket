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

func GetSessions(c *gin.Context) {
	rows, err := config.DB.Query(`
		SELECT
			id,
			title,
			exam_from,
			exam_to,
			attendance_threshold,
			session_status
		FROM exam_sessions
		WHERE status = '1'
		ORDER BY id DESC
	`)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not fetch exam sessions",
		})
		return
	}
	defer rows.Close()

	sessions := []gin.H{}

	for rows.Next() {
		var id int
		var title, sessionStatus string
		var examFrom, examTo time.Time
		var threshold float64

		if err := rows.Scan(
			&id,
			&title,
			&examFrom,
			&examTo,
			&threshold,
			&sessionStatus,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not read exam sessions",
			})
			return
		}

		sessions = append(sessions, gin.H{
			"id":                   id,
			"title":                title,
			"exam_from":            examFrom.Format("2006-01-02"),
			"exam_to":              examTo.Format("2006-01-02"),
			"attendance_threshold": threshold,
			"session_status":       sessionStatus,
		})
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not read exam sessions",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"sessions": sessions,
	})
}

func GetAvailableSubjects(c *gin.Context) {
	rows, err := config.DB.Query(`
		SELECT
			s.id,
			s.subject_code,
			s.subject_name,
			s.semester,
			s.subject_type,
			d.department_code,
			d.department_name
		FROM subjects s
		JOIN departments d ON d.id = s.department_id
		WHERE s.status = '1'
		  AND d.status = '1'
		ORDER BY d.department_code, s.semester, s.subject_code
	`)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not fetch subjects",
		})
		return
	}
	defer rows.Close()

	subjects := []gin.H{}

	for rows.Next() {
		var subject gin.H = gin.H{}
		var id int
		var code, name, subjectType string
		var semester int
		var departmentCode, departmentName string

		if err := rows.Scan(
			&id,
			&code,
			&name,
			&semester,
			&subjectType,
			&departmentCode,
			&departmentName,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not read subject details",
			})
			return
		}

		subject["id"] = id
		subject["course_code"] = code
		subject["subject_name"] = name
		subject["semester"] = semester
		subject["subject_type"] = subjectType
		subject["department_code"] = departmentCode
		subject["department_name"] = departmentName

		subjects = append(subjects, subject)
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Error while fetching subjects",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"subjects": subjects,
	})
}
