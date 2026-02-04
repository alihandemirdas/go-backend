package httpx

import (
	"errors"
	"net/http"

	"go-backend/internal/domain"
	"go-backend/internal/service"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func WriteError(w http.ResponseWriter, err error) {
	if err == nil {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}

	status := http.StatusInternalServerError
	msg := "internal_error"

	switch {
	case errors.Is(err, ErrBadRequest):
		status = http.StatusBadRequest
		msg = "bad_request"
	case errors.Is(err, service.ErrValidation):
		status = http.StatusBadRequest
		msg = "validation_error"
	case errors.Is(err, domain.ErrInvalidArgument):
		status = http.StatusBadRequest
		msg = "invalid_argument"
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
		msg = "unauthorized"
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
		msg = "forbidden"
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		msg = "not_found"
	case errors.Is(err, domain.ErrConflict):
		status = http.StatusConflict
		msg = "conflict"
	case errors.Is(err, domain.ErrRateLimited):
		status = http.StatusTooManyRequests
		msg = "rate_limited"
	case errors.Is(err, domain.ErrTokenExpired):
		status = http.StatusUnauthorized
		msg = "token_expired"
	case errors.Is(err, domain.ErrTokenInvalid):
		status = http.StatusUnauthorized
		msg = "token_invalid"
	case errors.Is(err, domain.ErrTokenRevoked):
		status = http.StatusUnauthorized
		msg = "token_revoked"
	case errors.Is(err, domain.ErrPasswordResetInvalid):
		status = http.StatusBadRequest
		msg = "password_reset_invalid"
	case errors.Is(err, domain.ErrPasswordResetUsed):
		status = http.StatusBadRequest
		msg = "password_reset_used"
	}

	WriteJSON(w, status, ErrorResponse{Error: msg})
}

