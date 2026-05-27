package model

import "time"

type UserRole string

const (
    RoleEmployee UserRole = "employee"
    RoleHRBP     UserRole = "hrbp"
    RoleAdmin    UserRole = "admin"
)

type User struct {
    ID        int       `json:"id" db:"id"`
    Username  string    `json:"username" db:"username"`
    Password  string    `json:"-" db:"password"`
    RealName  string    `json:"real_name" db:"real_name"`
    Email     string    `json:"email" db:"email"`
    Team      string    `json:"team" db:"team"`
    Role      UserRole  `json:"role" db:"role"`
    Status    int       `json:"status" db:"status"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type LoginRequest struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

type LoginResponse struct {
    Token string `json:"token"`
    User  *User  `json:"user"`
}