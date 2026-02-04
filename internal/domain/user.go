package domain

import "time"

type User struct {
	ID               string
	Email            string
	PasswordHash     []byte
	PasswordChangedAt time.Time
	CreatedAt        time.Time
}

