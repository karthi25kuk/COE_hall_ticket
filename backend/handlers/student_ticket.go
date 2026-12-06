package handlers

import (
	"coe-hall-ticket/config"
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Subject struct {
	SubjectCode string `json:"subject_code"`
	SubjectName string `json:"subject_name"`
	SubjectType string `json:"subject_type"`
	ExamDate    string `json:"exam_date"`
	TimeSlot    string `json:"time_slot"`
	Hall        string `json:"hall"`
}

type Ticket struct {
	ID               int       `json:"id"`
	TicketNo         string    `json:"ticket_no"`
	EligibilityOK    bool      `json:"eligibility_ok"`
	IneligibleReason string    `json:"ineligible_reason"`
	TicketStatus     string    `json:"ticket_status"`
	SessionID        int       `json:"session_id"`
	SessionTitle     string    `json:"session_title"`
	ExamFrom         string    `json:"exam_from"`
	ExamTo           string    `json:"exam_to"`
	Subjects         []Subject `json:"subjects"`
}

func GetMyTickets(c *gin.Context) {

	// Get student identity from JWT
	studentID := c.GetInt("user_id")

	// Fetch only this student's active tickets
	rows, err := config.DB.Query(`
		SELECT
			h.id,
			h.ticket_no,
			h.eligibility_ok,
			h.ineligible_reason,
			h.ticket_status,
			es.id,
			es.title,
			es.exam_from,
			es.exam_to
		FROM hall_tickets h
		JOIN exam_sessions es ON es.id = h.session_id
		WHERE h.user_id = ?
		  AND h.status = '1'
		  AND es.status = '1'
		ORDER BY h.generated_at DESC
	`, studentID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not fetch hall tickets",
		})
		return
	}

	tickets := []Ticket{}

	for rows.Next() {
		var t Ticket
		var examFrom, examTo sql.NullTime
		var reason sql.NullString

		err := rows.Scan(
			&t.ID,
			&t.TicketNo,
			&t.EligibilityOK,
			&reason,
			&t.TicketStatus,
			&t.SessionID,
			&t.SessionTitle,
			&examFrom,
			&examTo,
		)

		if err != nil {
			rows.Close()
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not read ticket data",
			})
			return
		}

		if reason.Valid {
			t.IneligibleReason = reason.String
		}

		if examFrom.Valid {
			t.ExamFrom = examFrom.Time.Format("2006-01-02")
		}

		if examTo.Valid {
			t.ExamTo = examTo.Time.Format("2006-01-02")
		}

		tickets = append(tickets, t)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Ticket query failed",
		})
		return
	}

	rows.Close()

	// Fetch subjects for each ticket
	for i := range tickets {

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
		`, tickets[i].ID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not fetch ticket subjects",
			})
			return
		}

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
				subjectRows.Close()
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Could not read subject data",
				})
				return
			}

			s.ExamDate = examDate.Format("2006-01-02")
			subjects = append(subjects, s)
		}

		if err := subjectRows.Err(); err != nil {
			subjectRows.Close()
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Subject query failed",
			})
			return
		}

		subjectRows.Close()

		tickets[i].Subjects = subjects
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Student hall tickets fetched successfully",
		"tickets": tickets,
	})
}
