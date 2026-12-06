package handlers

import (
	"database/sql"
	"fmt"
	"net/http"

	"coe-hall-ticket/config"

	"github.com/gin-gonic/gin"
)

func GenerateTickets(c *gin.Context) {
	sessionID := c.Param("id")
	adminID := c.GetInt("user_id")

	tx, err := config.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Transaction failed"})
		return
	}
	defer tx.Rollback()

	var threshold float64
	var sessionStatus string

	err = tx.QueryRow(`
        SELECT attendance_threshold, session_status
        FROM exam_sessions
        WHERE id = ? AND status = '1'
        FOR UPDATE
    `, sessionID).Scan(&threshold, &sessionStatus)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Session not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch session"})
		return
	}

	if sessionStatus != "draft" {
		c.JSON(http.StatusConflict, gin.H{"error": "Tickets can only be generated for draft sessions"})
		return
	}

	var existingCount int
	err = tx.QueryRow(`
        SELECT COUNT(*) FROM hall_tickets
        WHERE session_id = ? AND status = '1'
    `, sessionID).Scan(&existingCount)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not check existing tickets"})
		return
	}

	if existingCount > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Tickets already generated"})
		return
	}

	rows, err := tx.Query(`
        SELECT e.user_id, e.attendance_percent, e.has_dues
        FROM student_eligibility e
        JOIN users u ON u.id = e.user_id
        WHERE e.session_id = ?
          AND e.status = '1'
          AND u.role = 'student'
          AND u.status = '1'
    `, sessionID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch student eligibility"})
		return
	}

	type Student struct {
		UserID     int
		Attendance float64
		HasDues    bool
	}

	students := []Student{}

	for rows.Next() {
		var s Student

		if err := rows.Scan(&s.UserID, &s.Attendance, &s.HasDues); err != nil {
			rows.Close()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not read student data"})
			return
		}

		students = append(students, s)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Student query failed"})
		return
	}
	rows.Close()

	if len(students) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No student eligibility records found"})
		return
	}

	generated := 0
	eligible := 0
	ineligible := 0

	for _, student := range students {
		isEligible := student.Attendance >= threshold && !student.HasDues

		reason := ""
		if student.Attendance < threshold && student.HasDues {
			reason = "Attendance below threshold and dues pending"
		} else if student.Attendance < threshold {
			reason = "Attendance below required threshold"
		} else if student.HasDues {
			reason = "Dues pending"
		}

		ticketNo := fmt.Sprintf("HT-%s-%06d", sessionID, student.UserID)

		result, err := tx.Exec(`
            INSERT INTO hall_tickets
            (session_id, user_id, ticket_no, eligibility_ok,
             ineligible_reason, ticket_status)
            VALUES (?, ?, ?, ?, ?, 'generated')
        `,
			sessionID,
			student.UserID,
			ticketNo,
			isEligible,
			reason,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ticket generation failed"})
			return
		}

		ticketID, err := result.LastInsertId()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not retrieve ticket ID"})
			return
		}
		// Map the student's enrolled subjects to scheduled exam papers
		subjectResult, err := tx.Exec(`
    INSERT INTO hall_ticket_subjects (ticket_id, session_paper_id)
    SELECT ?, p.id
    FROM exam_session_papers p
    JOIN subjects s
        ON s.subject_code = p.course_code
    JOIN student_subjects ss
        ON ss.subject_id = s.id
    WHERE p.session_id = ?
      AND p.status = '1'
      AND s.status = '1'
      AND ss.status = '1'
      AND ss.student_id = ?
`,
			ticketID,
			sessionID,
			student.UserID,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not map student subjects to hall ticket",
			})
			return
		}

		mappedSubjects, err := subjectResult.RowsAffected()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not verify mapped subjects",
			})
			return
		}

		if mappedSubjects == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":      "No enrolled subjects scheduled for student",
				"student_id": student.UserID,
			})
			return
		}

		_, err = tx.Exec(`
            INSERT INTO hall_ticket_audits
            (ticket_id, action, actor_user_id, note)
            VALUES (?, 'generate', ?, ?)
        `, ticketID, adminID, "Initial ticket generation")

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Audit recording failed"})
			return
		}

		generated++

		if isEligible {
			eligible++
		} else {
			ineligible++
		}
	}

	_, err = tx.Exec(`
        UPDATE exam_sessions
        SET session_status = 'tickets_generated'
        WHERE id = ?
    `, sessionID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Session status update failed"})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not complete ticket generation"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":         "Hall tickets generated successfully",
		"total_generated": generated,
		"eligible":        eligible,
		"ineligible":      ineligible,
		"session_status":  "tickets_generated",
	})
}

func ReleaseTickets(c *gin.Context) {
	sessionID := c.Param("id")
	adminID := c.GetInt("user_id")

	tx, err := config.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Transaction failed"})
		return
	}
	defer tx.Rollback()

	var sessionStatus string

	err = tx.QueryRow(`
        SELECT session_status
        FROM exam_sessions
        WHERE id = ? AND status = '1'
        FOR UPDATE
    `, sessionID).Scan(&sessionStatus)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Session not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch session"})
		return
	}

	if sessionStatus != "tickets_generated" {
		c.JSON(http.StatusConflict, gin.H{"error": "Tickets must be generated before release"})
		return
	}

	var ticketCount int

	err = tx.QueryRow(`
        SELECT COUNT(*) FROM hall_tickets
        WHERE session_id = ?
          AND status = '1'
          AND ticket_status = 'generated'
    `, sessionID).Scan(&ticketCount)

	if err != nil || ticketCount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No generated tickets available"})
		return
	}

	_, err = tx.Exec(`
        UPDATE hall_tickets
        SET ticket_status = 'released'
        WHERE session_id = ?
          AND status = '1'
          AND ticket_status = 'generated'
    `, sessionID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ticket release failed"})
		return
	}

	_, err = tx.Exec(`
        INSERT INTO hall_ticket_audits
        (ticket_id, action, actor_user_id, note)
        SELECT id, 'release', ?, 'Tickets released by CoE admin'
        FROM hall_tickets
        WHERE session_id = ?
          AND status = '1'
          AND ticket_status = 'released'
    `, adminID, sessionID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Audit recording failed"})
		return
	}

	_, err = tx.Exec(`
        UPDATE exam_sessions
        SET session_status = 'tickets_released'
        WHERE id = ?
    `, sessionID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Session update failed"})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Release transaction failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "Hall tickets released successfully",
		"released_count": ticketCount,
		"session_status": "tickets_released",
	})
}
