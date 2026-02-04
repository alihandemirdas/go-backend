package postgres

import (
	"context"
	"time"

	"go-backend/internal/domain"
)

type PasswordResetRepo struct {
	q Queryer
}

func NewPasswordResetRepo(q Queryer) *PasswordResetRepo {
	return &PasswordResetRepo{q: q}
}

func (r *PasswordResetRepo) Create(ctx context.Context, userID string, tokenHash string, expiresAt time.Time, now time.Time) (domain.PasswordResetToken, error) {
	row := r.q.QueryRow(ctx, `
		INSERT INTO password_reset_tokens (user_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, token_hash, expires_at, used_at, created_at
	`, userID, tokenHash, expiresAt, now)

	var t domain.PasswordResetToken
	if err := row.Scan(&t.ID, &t.UserID, &t.TokenHash, &t.ExpiresAt, &t.UsedAt, &t.CreatedAt); err != nil {
		return domain.PasswordResetToken{}, mapErr(err)
	}
	return t, nil
}

func (r *PasswordResetRepo) FindByHash(ctx context.Context, tokenHash string) (domain.PasswordResetToken, error) {
	row := r.q.QueryRow(ctx, `
		SELECT id, user_id, token_hash, expires_at, used_at, created_at
		FROM password_reset_tokens
		WHERE token_hash = $1
	`, tokenHash)

	var t domain.PasswordResetToken
	if err := row.Scan(&t.ID, &t.UserID, &t.TokenHash, &t.ExpiresAt, &t.UsedAt, &t.CreatedAt); err != nil {
		return domain.PasswordResetToken{}, mapErr(err)
	}
	return t, nil
}

func (r *PasswordResetRepo) MarkUsed(ctx context.Context, id string, usedAt time.Time) error {
	ct, err := r.q.Exec(ctx, `
		UPDATE password_reset_tokens
		SET used_at = $1
		WHERE id = $2 AND used_at IS NULL
	`, usedAt, id)
	if err != nil {
		return mapErr(err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

