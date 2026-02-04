package handler

import (
	"net/http"
	"time"

	"go-backend/internal/domain"
	"go-backend/internal/handler/httpx"
	"go-backend/internal/service"
	"go-backend/pkg/middleware"
)

type AuthHandler struct {
	Env            string
	MaxBodyBytes   int64

	Auth  *service.AuthService
	Users *service.UserService
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.DecodeJSON(w, r, h.MaxBodyBytes, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}

	res, err := h.Auth.Register(r.Context(), req.Email, req.Password)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, map[string]any{
		"user": map[string]any{
			"id":    res.User.ID,
			"email": res.User.Email,
		},
		"tokens": tokensJSON(res.Tokens),
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.DecodeJSON(w, r, h.MaxBodyBytes, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}

	res, err := h.Auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"user": map[string]any{
			"id":    res.User.ID,
			"email": res.User.Email,
		},
		"tokens": tokensJSON(res.Tokens),
	})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := httpx.DecodeJSON(w, r, h.MaxBodyBytes, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}

	toks, err := h.Auth.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"tokens": tokensJSON(toks),
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := httpx.DecodeJSON(w, r, h.MaxBodyBytes, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.Auth.Logout(r.Context(), req.RefreshToken); err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := httpx.DecodeJSON(w, r, h.MaxBodyBytes, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}

	res, err := h.Auth.RequestPasswordReset(r.Context(), req.Email)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	if h.Env == "dev" && res.ResetToken != "" {
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"reset_token": res.ResetToken,
			"expires_at":  res.ExpiresAt.Format(time.RFC3339),
		})
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ResetToken  string `json:"reset_token"`
		NewPassword string `json:"new_password"`
	}
	if err := httpx.DecodeJSON(w, r, h.MaxBodyBytes, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}

	if err := h.Auth.ResetPassword(r.Context(), req.ResetToken, req.NewPassword); err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, domain.ErrUnauthorized)
		return
	}

	u, err := h.Users.GetByID(r.Context(), userID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"user": map[string]any{
			"id":    u.ID,
			"email": u.Email,
		},
	})
}

func tokensJSON(t service.AuthTokens) map[string]any {
	return map[string]any{
		"access_token":   t.AccessToken,
		"access_expires": t.AccessExp.Format(time.RFC3339),
		"refresh_token":  t.RefreshToken,
		"refresh_expires": t.RefreshExp.Format(time.RFC3339),
	}
}

