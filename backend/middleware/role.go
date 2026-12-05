
package middleware

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {

        userRole, exists := c.Get("role")

        if !exists {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "User role not found",
            })
            c.Abort()
            return
        }

        role, ok := userRole.(string)

        if !ok {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid user role",
            })
            c.Abort()
            return
        }

        for _, allowedRole := range allowedRoles {
            if role == allowedRole {
                c.Next()
                return
            }
        }

        c.JSON(http.StatusForbidden, gin.H{
            "error": "You do not have permission to access this resource",
        })
        c.Abort()
    }
}
