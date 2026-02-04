package service

import (
	"context"
	"errors"
	"time"

	"go-backend/internal/domain"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	uow domain.UnitOfWork
	tm  *TokenManager
	ph  *PasswordHasher

	resetTTL time.Duration
	now      func() time.Time
}

func NewAuthService(uow domain.UnitOfWork, tm *TokenManager, ph *PasswordHasher, resetTTL time.Duration, now func() time.Time) (*AuthService, error) {
	if uow == nil || tm == nil || ph == nil {
		return nil, domain.ErrInvalidArgument
	}
	if resetTTL <= 0 {
		return nil, domain.ErrInvalidArgument
	}
	if now == nil {
		now = time.Now
	}
	return &AuthService{
		uow:      uow,
		tm:       tm,
		ph:       ph,
		resetTTL: resetTTL,
		now:      now,
	}, nil
}

type AuthTokens struct {
	AccessToken  string
	AccessExp    time.Time
	RefreshToken string
	RefreshExp   time.Time
}

type RegisterResult struct {
	User   domain.User
	Tokens AuthTokens
}

func (s *AuthService) Register(ctx context.Context, email, password string) (RegisterResult, error) {
	e, err := NormalizeEmail(email)
	if err != nil {
		return RegisterResult{}, domain.ErrInvalidArgument
	}
	if err := ValidatePassword(password); err != nil {
		return RegisterResult{}, domain.ErrInvalidArgument
	}

	now := s.now().UTC()
	hash, err := s.ph.Hash(password)
	if err != nil {
		return RegisterResult{}, err
	}

	var out RegisterResult
	err = s.uow.WithinTx(ctx, func(ctx context.Context, tx domain.TxRepositories) error {
		u, err := tx.Users().Create(ctx, e, hash, now)
		if err != nil {
			return err
		}

		at, aexp, err := s.tm.NewAccessToken(u.ID, now)
		if err != nil {
			return err
		}
		rt, rexp, err := s.tm.NewRefreshToken(u.ID, now)
		if err != nil {
			return err
		}

		if _, err := tx.RefreshTokens().Create(ctx, u.ID, HashToken(rt), rexp, now); err != nil {
			return err
		}

		out = RegisterResult{
			User: u,
			Tokens: AuthTokens{
				AccessToken:  at,
				AccessExp:    aexp,
				RefreshToken: rt,
				RefreshExp:   rexp,
			},
		}
		return nil
	})
	if err != nil {
		return RegisterResult{}, err
	}
	return out, nil
}

type LoginResult struct {
	User   domain.User
	Tokens AuthTokens
}

func (s *AuthService) Login(ctx context.Context, email, password string) (LoginResult, error) {
	e, err := NormalizeEmail(email)
	if err != nil {
		return LoginResult{}, domain.ErrInvalidArgument
	}

	now := s.now().UTC()

	var out LoginResult
	err = s.uow.WithinTx(ctx, func(ctx context.Context, tx domain.TxRepositories) error {
		u, err := tx.Users().FindByEmail(ctx, e)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.ErrUnauthorized
			}
			return err
		}

		if err := s.ph.Compare(u.PasswordHash, password); err != nil {
			if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
				return domain.ErrUnauthorized
			}
			return err
		}

		at, aexp, err := s.tm.NewAccessToken(u.ID, now)
		if err != nil {
			return err
		}
		rt, rexp, err := s.tm.NewRefreshToken(u.ID, now)
		if err != nil {
			return err
		}

		if _, err := tx.RefreshTokens().Create(ctx, u.ID, HashToken(rt), rexp, now); err != nil {
			return err
		}

		out = LoginResult{
			User: u,
			Tokens: AuthTokens{
				AccessToken:  at,
				AccessExp:    aexp,
				RefreshToken: rt,
				RefreshExp:   rexp,
			},
		}
		return nil
	})
	if err != nil {
		return LoginResult{}, err
	}
	return out, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (AuthTokens, error) {
	now := s.now().UTC()

	userID, err := s.tm.ParseAndValidateRefresh(refreshToken, now)
	if err != nil {
		return AuthTokens{}, err
	}

	oldHash := HashToken(refreshToken)

	var out AuthTokens
	err = s.uow.WithinTx(ctx, func(ctx context.Context, tx domain.TxRepositories) error {
		existing, err := tx.RefreshTokens().FindActiveByHash(ctx, oldHash, now)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.ErrUnauthorized
			}
			return err
		}
		if existing.UserID != userID {
			return domain.ErrUnauthorized
		}

		if err := tx.RefreshTokens().RevokeByID(ctx, existing.ID, now); err != nil {
			return err
		}

		at, aexp, err := s.tm.NewAccessToken(userID, now)
		if err != nil {
			return err
		}
		rt, rexp, err := s.tm.NewRefreshToken(userID, now)
		if err != nil {
			return err
		}

		if _, err := tx.RefreshTokens().Create(ctx, userID, HashToken(rt), rexp, now); err != nil {
			return err
		}

		out = AuthTokens{
			AccessToken:  at,
			AccessExp:    aexp,
			RefreshToken: rt,
			RefreshExp:   rexp,
		}
		return nil
	})
	if err != nil {
		return AuthTokens{}, err
	}
	return out, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	now := s.now().UTC()

	userID, err := s.tm.ParseAndValidateRefresh(refreshToken, now)
	if err != nil {
		return err
	}

	_ = userID
	h := HashToken(refreshToken)

	return s.uow.WithinTx(ctx, func(ctx context.Context, tx domain.TxRepositories) error {
		tok, err := tx.RefreshTokens().FindActiveByHash(ctx, h, now)
		if err != nil {
			return nil
		}
		return tx.RefreshTokens().RevokeByID(ctx, tok.ID, now)
	})
}

type PasswordResetRequestResult struct {
	ResetToken string
	ExpiresAt  time.Time
}

func (s *AuthService) RequestPasswordReset(ctx context.Context, email string) (PasswordResetRequestResult, error) {
	e, err := NormalizeEmail(email)
	if err != nil {
		return PasswordResetRequestResult{}, domain.ErrInvalidArgument
	}

	now := s.now().UTC()
	expiresAt := now.Add(s.resetTTL)

	resetToken, err := randomBase64URL(32)
	if err != nil {
		return PasswordResetRequestResult{}, err
	}
	resetHash := HashToken(resetToken)

	var out PasswordResetRequestResult
	err = s.uow.WithinTx(ctx, func(ctx context.Context, tx domain.TxRepositories) error {
		u, err := tx.Users().FindByEmail(ctx, e)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				out = PasswordResetRequestResult{}
				return nil
			}
			return err
		}

		if _, err := tx.PasswordResets().Create(ctx, u.ID, resetHash, expiresAt, now); err != nil {
			return err
		}

		out = PasswordResetRequestResult{
			ResetToken: resetToken,
			ExpiresAt:  expiresAt,
		}
		return nil
	})
	if err != nil {
		return PasswordResetRequestResult{}, err
	}
	return out, nil
}

func (s *AuthService) ResetPassword(ctx context.Context, resetToken, newPassword string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return domain.ErrInvalidArgument
	}
	if resetToken == "" {
		return domain.ErrInvalidArgument
	}

	now := s.now().UTC()
	resetHash := HashToken(resetToken)

	newHash, err := s.ph.Hash(newPassword)
	if err != nil {
		return err
	}

	return s.uow.WithinTx(ctx, func(ctx context.Context, tx domain.TxRepositories) error {
		pr, err := tx.PasswordResets().FindByHash(ctx, resetHash)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.ErrPasswordResetInvalid
			}
			return err
		}

		if pr.UsedAt != nil {
			return domain.ErrPasswordResetUsed
		}
		if !pr.ExpiresAt.After(now) {
			return domain.ErrTokenExpired
		}

		if err := tx.Users().UpdatePassword(ctx, pr.UserID, newHash, now); err != nil {
			return err
		}
		if err := tx.PasswordResets().MarkUsed(ctx, pr.ID, now); err != nil {
			return err
		}

		_ = tx.RefreshTokens().RevokeAllForUser(ctx, pr.UserID, now)
		return nil
	})
}

func (s *AuthService) VerifyAccessToken(ctx context.Context, accessToken string) (string, error) {
	now := s.now().UTC()
	return s.tm.ParseAndValidateAccess(accessToken, now)
}

