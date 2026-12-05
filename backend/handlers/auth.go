
package handlers

import (
    "net/http"
    "time"

    "coe-hall-ticket/config"
    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

var jwtSecret = []byte("change-this-secret-key")

func Login(c *gin.Context) {
    var req LoginRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid email or password format",
        })
        return
    }

    var userID int
    var name, email, passwordHash, role, registerNo, status string

    query := `SELECT id, name, email, password_hash, role,
                     COALESCE(register_no, ''), status
              FROM users
              WHERE email = ? AND status = '1'`

    err := config.DB.QueryRow(query, req.Email).Scan(
        &userID,
        &name,
        &email,
        &passwordHash,
        &role,
        &registerNo,
        &status,
    )

    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Invalid email or password",
        })
        return
    }

    err = bcrypt.CompareHashAndPassword(
        []byte(passwordHash),
        []byte(req.Password),
    )

    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Invalid email or password",
        })
        return
    }

    claims := jwt.MapClaims{
        "user_id": userID,
        "role":    role,
        "exp":     time.Now().Add(24 * time.Hour).Unix(),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

    tokenString, err := token.SignedString(jwtSecret)

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Token generation failed",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Login successful",
        "token":   tokenString,
        "user": gin.H{
            "id":          userID,
            "name":        name,
            "email":       email,
            "role":        role,
            "register_no": registerNo,
        },
    })
}
