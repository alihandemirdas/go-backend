package middleware

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go-backend/internal/domain"
	"go-backend/internal/handler/httpx"
	"go-backend/internal/service"
)

type AuthMiddleware struct {
	tm  *service.TokenManager
	now func() time.Time
}

func NewAuthMiddleware(tm *service.TokenManager, now func() time.Time) *AuthMiddleware {
	if now == nil {
		now = time.Now
	}
	return &AuthMiddleware{tm: tm, now: now}
}

func (a *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		token := bearerToken(auth)
		if token == "" {
			httpx.WriteError(w, domain.ErrUnauthorized)
			return
		}

		userID, err := a.tm.ParseAndValidateAccess(token, a.now().UTC())
		if err != nil {
			if errors.Is(err, domain.ErrTokenExpired) || errors.Is(err, domain.ErrTokenInvalid) {
				httpx.WriteError(w, domain.ErrUnauthorized)
				return
			}
			httpx.WriteError(w, err)
			return
		}

		ctx := WithUserID(r.Context(), userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func bearerToken(authHeader string) string {
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 {
		return ""
	}
	if !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

