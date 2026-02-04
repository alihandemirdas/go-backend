package postgres

import (
	"context"
	"strings"
	"time"

	"go-backend/internal/domain"
)

type UserRepo struct {
	q Queryer
}

func NewUserRepo(q Queryer) *UserRepo {
	return &UserRepo{q: q}
}

func (r *UserRepo) Create(ctx context.Context, email string, passwordHash []byte, now time.Time) (domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	row := r.q.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, password_changed_at, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, email, password_hash, password_changed_at, created_at
	`, email, passwordHash, now, now)

	var u domain.User
	if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.PasswordChangedAt, &u.CreatedAt); err != nil {
		return domain.User{}, mapErr(err)
	}
	return u, nil
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	row := r.q.QueryRow(ctx, `
		SELECT id, email, password_hash, password_changed_at, created_at
		FROM users
		WHERE email = $1
	`, email)

	var u domain.User
	if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.PasswordChangedAt, &u.CreatedAt); err != nil {
		return domain.User{}, mapErr(err)
	}
	return u, nil
}

func (r *UserRepo) FindByID(ctx context.Context, id string) (domain.User, error) {
	row := r.q.QueryRow(ctx, `
		SELECT id, email, password_hash, password_changed_at, created_at
		FROM users
		WHERE id = $1
	`, id)

	var u domain.User
	if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.PasswordChangedAt, &u.CreatedAt); err != nil {
		return domain.User{}, mapErr(err)
	}
	return u, nil
}

func (r *UserRepo) UpdatePassword(ctx context.Context, userID string, passwordHash []byte, changedAt time.Time) error {
	ct, err := r.q.Exec(ctx, `
		UPDATE users
		SET password_hash = $1, password_changed_at = $2
		WHERE id = $3
	`, passwordHash, changedAt, userID)
	if err != nil {
		return mapErr(err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

