package postgres

import (
	"context"

	"go-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UnitOfWork struct {
	pool *pgxpool.Pool
}

func NewUnitOfWork(pool *pgxpool.Pool) *UnitOfWork {
	return &UnitOfWork{pool: pool}
}

func (u *UnitOfWork) WithinTx(ctx context.Context, fn func(ctx context.Context, tx domain.TxRepositories) error) error {
	if u == nil || u.pool == nil {
		return ErrClosed
	}

	tx, err := u.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}

	repos := &txRepos{tx: tx}

	if err := fn(ctx, repos); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	return tx.Commit(ctx)
}

type txRepos struct {
	tx pgx.Tx

	users         *UserRepo
	refreshTokens *RefreshTokenRepo
	passwordResets *PasswordResetRepo
}

func (r *txRepos) Users() domain.UserRepository {
	if r.users == nil {
		r.users = &UserRepo{q: r.tx}
	}
	return r.users
}

func (r *txRepos) RefreshTokens() domain.RefreshTokenRepository {
	if r.refreshTokens == nil {
		r.refreshTokens = &RefreshTokenRepo{q: r.tx}
	}
	return r.refreshTokens
}

func (r *txRepos) PasswordResets() domain.PasswordResetRepository {
	if r.passwordResets == nil {
		r.passwordResets = &PasswordResetRepo{q: r.tx}
	}
	return r.passwordResets
}

