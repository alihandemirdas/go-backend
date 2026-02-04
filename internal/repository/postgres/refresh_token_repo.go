package postgres

import (
	"context"
	"time"

	"go-backend/internal/domain"
)

type RefreshTokenRepo struct {
	q Queryer
}

func NewRefreshTokenRepo(q Queryer) *RefreshTokenRepo {
	return &RefreshTokenRepo{q: q}
}

func (r *RefreshTokenRepo) Create(ctx context.Context, userID string, tokenHash string, expiresAt time.Time, now time.Time) (domain.RefreshToken, error) {
	row := r.q.QueryRow(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, token_hash, expires_at, revoked_at, created_at
	`, userID, tokenHash, expiresAt, now)

	var t domain.RefreshToken
	if err := row.Scan(&t.ID, &t.UserID, &t.TokenHash, &t.ExpiresAt, &t.RevokedAt, &t.CreatedAt); err != nil {
		return domain.RefreshToken{}, mapErr(err)
	}
	return t, nil
}

func (r *RefreshTokenRepo) FindActiveByHash(ctx context.Context, tokenHash string, now time.Time) (domain.RefreshToken, error) {
	row := r.q.QueryRow(ctx, `
		SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`, tokenHash)

	var t domain.RefreshToken
	if err := row.Scan(&t.ID, &t.UserID, &t.TokenHash, &t.ExpiresAt, &t.RevokedAt, &t.CreatedAt); err != nil {
		return domain.RefreshToken{}, mapErr(err)
	}

	if t.RevokedAt != nil {
		return domain.RefreshToken{}, domain.ErrTokenRevoked
	}
	if !t.ExpiresAt.After(now) {
		return domain.RefreshToken{}, domain.ErrTokenExpired
	}
	return t, nil
}

func (r *RefreshTokenRepo) RevokeByID(ctx context.Context, id string, revokedAt time.Time) error {
	ct, err := r.q.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = $1
		WHERE id = $2 AND revoked_at IS NULL
	`, revokedAt, id)
	if err != nil {
		return mapErr(err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *RefreshTokenRepo) RevokeAllForUser(ctx context.Context, userID string, revokedAt time.Time) error {
	_, err := r.q.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = $1
		WHERE user_id = $2 AND revoked_at IS NULL
	`, revokedAt, userID)
	return mapErr(err)
}

