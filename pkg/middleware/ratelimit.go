package middleware

import (
	"net"
	"net/http"
	"strconv"
	"time"

	"go-backend/internal/domain"
	"go-backend/internal/handler/httpx"
	redisrepo "go-backend/internal/repository/redis"
)

type RateLimitMiddleware struct {
	Enabled  bool
	Requests int64
	Window   time.Duration

	Limiter *redisrepo.RateLimiter
	Now     func() time.Time
}

func (m RateLimitMiddleware) Limit(next http.Handler) http.Handler {
	if !m.Enabled || m.Limiter == nil || m.Requests <= 0 || m.Window <= 0 {
		return next
	}
	nowFn := m.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		now := nowFn().UTC()

		res, err := m.Limiter.AllowIP(r.Context(), ip, m.Requests, m.Window, now)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}

		w.Header().Set("X-RateLimit-Limit", strconv.FormatInt(res.Limit, 10))
		w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(res.Remaining, 10))
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(res.ResetAt.Unix(), 10))

		if !res.Allowed {
			retryAfter := int64(res.ResetAt.Sub(now).Seconds())
			if retryAfter < 0 {
				retryAfter = 0
			}
			w.Header().Set("Retry-After", strconv.FormatInt(retryAfter, 10))
			httpx.WriteError(w, domain.ErrRateLimited)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown"
}

