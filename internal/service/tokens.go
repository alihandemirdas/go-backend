package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"go-backend/internal/domain"

	"github.com/golang-jwt/jwt/v5"
)

type TokenManager struct {
	issuer string

	accessSecret  []byte
	refreshSecret []byte

	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewTokenManager(issuer, accessSecret, refreshSecret string, accessTTL, refreshTTL time.Duration) (*TokenManager, error) {
	if issuer == "" {
		return nil, domain.ErrInvalidArgument
	}
	if accessSecret == "" || refreshSecret == "" {
		return nil, domain.ErrInvalidArgument
	}
	if accessTTL <= 0 || refreshTTL <= 0 {
		return nil, domain.ErrInvalidArgument
	}
	return &TokenManager{
		issuer:        issuer,
		accessSecret:  []byte(accessSecret),
		refreshSecret: []byte(refreshSecret),
		accessTTL:     accessTTL,
		refreshTTL:    refreshTTL,
	}, nil
}

type AccessClaims struct {
	TokenType string `json:"typ"`
	jwt.RegisteredClaims
}

type RefreshClaims struct {
	TokenType string `json:"typ"`
	jwt.RegisteredClaims
}

func (m *TokenManager) NewAccessToken(userID string, now time.Time) (string, time.Time, error) {
	if m == nil {
		return "", time.Time{}, errors.New("token manager is nil")
	}
	if userID == "" {
		return "", time.Time{}, domain.ErrInvalidArgument
	}

	exp := now.Add(m.accessTTL)
	claims := AccessClaims{
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString(m.accessSecret)
	return s, exp, err
}

func (m *TokenManager) NewRefreshToken(userID string, now time.Time) (string, time.Time, error) {
	if m == nil {
		return "", time.Time{}, errors.New("token manager is nil")
	}
	if userID == "" {
		return "", time.Time{}, domain.ErrInvalidArgument
	}

	jti, err := randomBase64URL(32)
	if err != nil {
		return "", time.Time{}, err
	}

	exp := now.Add(m.refreshTTL)
	claims := RefreshClaims{
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Issuer:    m.issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString(m.refreshSecret)
	return s, exp, err
}

func (m *TokenManager) ParseAndValidateAccess(token string, now time.Time) (string, error) {
	claims := &AccessClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, domain.ErrTokenInvalid
		}
		return m.accessSecret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithLeeway(5*time.Second), jwt.WithTimeFunc(func() time.Time { return now }))
	if err != nil {
		return "", mapJWTError(err)
	}
	if claims.TokenType != "access" {
		return "", domain.ErrTokenInvalid
	}
	if claims.Subject == "" {
		return "", domain.ErrTokenInvalid
	}
	return claims.Subject, nil
}

func (m *TokenManager) ParseAndValidateRefresh(token string, now time.Time) (string, error) {
	claims := &RefreshClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, domain.ErrTokenInvalid
		}
		return m.refreshSecret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithLeeway(5*time.Second), jwt.WithTimeFunc(func() time.Time { return now }))
	if err != nil {
		return "", mapJWTError(err)
	}
	if claims.TokenType != "refresh" {
		return "", domain.ErrTokenInvalid
	}
	if claims.Subject == "" {
		return "", domain.ErrTokenInvalid
	}
	return claims.Subject, nil
}

func HashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func randomBase64URL(n int) (string, error) {
	if n <= 0 {
		return "", domain.ErrInvalidArgument
	}
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func mapJWTError(err error) error {
	if errors.Is(err, jwt.ErrTokenExpired) {
		return domain.ErrTokenExpired
	}
	return domain.ErrTokenInvalid
}

