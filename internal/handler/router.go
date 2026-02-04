package handler

import (
	"net/http"

	"go-backend/pkg/middleware"

	"github.com/go-chi/chi/v5"
)

type RouterDeps struct {
	RateLimit middleware.RateLimitMiddleware
	AuthMW    *middleware.AuthMiddleware

	Auth *AuthHandler
}

func NewRouter(d RouterDeps) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Recover)
	r.Use(d.RateLimit.Limit)

	r.Get("/healthz", Healthz)

	r.Route("/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", d.Auth.Register)
			r.Post("/login", d.Auth.Login)
			r.Post("/refresh", d.Auth.Refresh)
			r.Post("/logout", d.Auth.Logout)
			r.Post("/forgot", d.Auth.ForgotPassword)
			r.Post("/reset", d.Auth.ResetPassword)
		})

		r.Group(func(r chi.Router) {
			if d.AuthMW != nil {
				r.Use(d.AuthMW.RequireAuth)
			}
			r.Get("/me", d.Auth.Me)
		})
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	return r
}

