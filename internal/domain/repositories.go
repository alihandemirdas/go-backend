package domain

import (
	"context"
	"time"
)

type UserRepository interface {
	Create(ctx context.Context, email string, passwordHash []byte, now time.Time) (User, error)
	FindByEmail(ctx context.Context, email string) (User, error)
	FindByID(ctx context.Context, id string) (User, error)
	UpdatePassword(ctx context.Context, userID string, passwordHash []byte, changedAt time.Time) error
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, userID string, tokenHash string, expiresAt time.Time, now time.Time) (RefreshToken, error)
	FindActiveByHash(ctx context.Context, tokenHash string, now time.Time) (RefreshToken, error)
	RevokeByID(ctx context.Context, id string, revokedAt time.Time) error
	RevokeAllForUser(ctx context.Context, userID string, revokedAt time.Time) error
}

type PasswordResetRepository interface {
	Create(ctx context.Context, userID string, tokenHash string, expiresAt time.Time, now time.Time) (PasswordResetToken, error)
	FindByHash(ctx context.Context, tokenHash string) (PasswordResetToken, error)
	MarkUsed(ctx context.Context, id string, usedAt time.Time) error
}

