package handler

import (
	"net/http"

	"go-backend/internal/handler/httpx"
)

func Healthz(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

