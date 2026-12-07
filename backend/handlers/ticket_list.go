
package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"coe-hall-ticket/config"

	"github.com/gin-gonic/gin"
)

func GetSessionTickets(c *gin.Context) {
	sessionID, err := strconv.Atoi(c.Param("id"))
	if err != nil || sessionID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	var exists int
	err = config.DB.QueryRow(`
		SELECT COUNT(*)
		FROM exam_sessions
		WHERE id = ? AND status = '1'
	`, sessionID).Scan(&exists)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not verify session"})
		return
	}

	if exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Session not found"})
		return
	}

	rows, err := config.DB.Query(`
		SELECT h.id, h.ticket_no, h.user_id,
		       u.name, u.register_no,
		       h.eligibility_ok, h.ineligible_reason,
		       h.ticket_status
		FROM hall_tickets h
		JOIN users u ON u.id = h.user_id
		WHERE h.session_id = ?
		  AND h.status = '1'
		  AND u.status = '1'
		ORDER BY h.id
	`, sessionID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch tickets"})
		return
	}
	defer rows.Close()

	type Ticket struct {
		ID              int    `json:"id"`
		TicketNo        string `json:"ticket_no"`
		StudentID       int    `json:"student_id"`
		StudentName     string `json:"student_name"`
		RegisterNo      string `json:"register_no"`
		Eligible        bool   `json:"eligible"`
		IneligibleReason string `json:"ineligible_reason"`
		TicketStatus    string `json:"ticket_status"`
	}

	tickets := []Ticket{}

	for rows.Next() {
		var t Ticket
		var registerNo sql.NullString
		var reason sql.NullString

		if err := rows.Scan(
			&t.ID,
			&t.TicketNo,
			&t.StudentID,
			&t.StudentName,
			&registerNo,
			&t.Eligible,
			&reason,
			&t.TicketStatus,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not read ticket data"})
			return
		}

		t.RegisterNo = registerNo.String
		t.IneligibleReason = reason.String
		tickets = append(tickets, t)
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ticket query failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tickets": tickets,
		"total":   len(tickets),
	})
}
