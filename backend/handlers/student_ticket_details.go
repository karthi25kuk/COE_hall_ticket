package handlers

import (
	"coe-hall-ticket/config"
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetMyTicketDetails(c *gin.Context) {

	// 1. Validate ticket ID
	ticketID, err := strconv.Atoi(c.Param("id"))

	if err != nil || ticketID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid ticket ID",
		})
		return
	}

	// 2. Get logged-in student identity from JWT
	studentID := c.GetInt("user_id")

	// 3. Fetch ticket and session details
	var (
		ownerID          int
		ticketNo         string
		eligibilityOK    bool
		ineligibleReason sql.NullString
		ticketStatus     string
		sessionID        int
		sessionTitle     string
		examFrom         time.Time
		examTo           time.Time
		sessionStatus    string
	)

	err = config.DB.QueryRow(`
		SELECT
			h.user_id,
			h.ticket_no,
			h.eligibility_ok,
			h.ineligible_reason,
			h.ticket_status,
			es.id,
			es.title,
			es.exam_from,
			es.exam_to,
			es.session_status
		FROM hall_tickets h
		JOIN exam_sessions es ON es.id = h.session_id
		WHERE h.id = ?
		  AND h.status = '1'
		  AND es.status = '1'
	`, ticketID).Scan(
		&ownerID,
		&ticketNo,
		&eligibilityOK,
		&ineligibleReason,
		&ticketStatus,
		&sessionID,
		&sessionTitle,
		&examFrom,
		&examTo,
		&sessionStatus,
	)

	// 4. Ticket not found or deleted
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Hall ticket not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not fetch hall ticket",
		})
		return
	}

	// 5. Verify ticket ownership (IDOR protection)
	if ownerID != studentID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "You are not allowed to access this hall ticket",
		})
		return
	}

	// 6. Check eligibility
	if !eligibilityOK {
		reason := ""
		if ineligibleReason.Valid {
			reason = ineligibleReason.String
		}

		c.JSON(http.StatusForbidden, gin.H{
			"error":  "You are not eligible to download this hall ticket",
			"reason": reason,
		})
		return
	}

	// 7. Check ticket and session release status
	if ticketStatus != "released" || sessionStatus != "tickets_released" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Hall ticket has not been released",
		})
		return
	}

	// 8. Fetch subjects assigned to this ticket
	subjectRows, err := config.DB.Query(`
		SELECT
			s.subject_code,
			s.subject_name,
			s.subject_type,
			p.exam_date,
			p.time_slot,
			p.hall_hint
		FROM hall_ticket_subjects hts
		JOIN exam_session_papers p
			ON p.id = hts.session_paper_id
		JOIN subjects s
			ON s.subject_code = p.course_code
		WHERE hts.ticket_id = ?
		  AND p.status = '1'
		  AND s.status = '1'
		ORDER BY p.exam_date
	`, ticketID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not fetch ticket subjects",
		})
		return
	}
	defer subjectRows.Close()

	subjects := []Subject{}

	for subjectRows.Next() {
		var s Subject
		var examDate time.Time

		err := subjectRows.Scan(
			&s.SubjectCode,
			&s.SubjectName,
			&s.SubjectType,
			&examDate,
			&s.TimeSlot,
			&s.Hall,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not read subject data",
			})
			return
		}

		s.ExamDate = examDate.Format("2006-01-02")
		subjects = append(subjects, s)
	}

	if err := subjectRows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Subject query failed",
		})
		return
	}

	// 9. Return authorized ticket details
	c.JSON(http.StatusOK, gin.H{
		"message": "Hall ticket details fetched successfully",
		"ticket": gin.H{
			"id":             ticketID,
			"ticket_no":      ticketNo,
			"eligibility_ok": eligibilityOK,
			"ticket_status":  ticketStatus,
			"session_id":     sessionID,
			"session_title":  sessionTitle,
			"exam_from":      examFrom.Format("2006-01-02"),
			"exam_to":        examTo.Format("2006-01-02"),
			"subjects":       subjects,
		},
	})
}
