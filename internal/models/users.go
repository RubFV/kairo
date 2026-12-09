package models

import "time"

type User struct {
	ID           int64
	Username     string
	Email        string
	PasswordHash string
	TotalXP      int
	CreatedAt    time.Time
}

type RegisterInput struct {
	Username string
	Email    string
	Password string
}
