
package models

type User struct {
    ID           int    `json:"id"`
    Name         string `json:"name"`
    Email        string `json:"email"`
    PasswordHash string `json:"-"`
    Role         string `json:"role"`
    RegisterNo   string `json:"register_no"`
    Status       string `json:"status"`
}
