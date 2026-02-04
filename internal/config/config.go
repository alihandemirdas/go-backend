package config

import (
	"crypto/subtle"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env string

	HTTP HTTPConfig
	Postgres PostgresConfig
	Redis RedisConfig
	Auth AuthConfig
	RateLimit RateLimitConfig
}

type HTTPConfig struct {
	Addr string

	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration

	MaxRequestBodyBytes int64
}

type PostgresConfig struct {
	DSN string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type AuthConfig struct {
	Issuer string

	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	AccessTokenSecret  string
	RefreshTokenSecret string

	BcryptCost int
}

type RateLimitConfig struct {
	Enabled bool

	Requests int64
	Window   time.Duration
}

func LoadFromEnv() (Config, error) {
	var c Config

	c.Env = getEnv("APP_ENV", "dev")

	c.HTTP = HTTPConfig{
		Addr:               getEnv("HTTP_ADDR", ":8080"),
		ReadTimeout:        getDuration("HTTP_READ_TIMEOUT", 10*time.Second),
		ReadHeaderTimeout:  getDuration("HTTP_READ_HEADER_TIMEOUT", 5*time.Second),
		WriteTimeout:       getDuration("HTTP_WRITE_TIMEOUT", 15*time.Second),
		IdleTimeout:        getDuration("HTTP_IDLE_TIMEOUT", 60*time.Second),
		MaxRequestBodyBytes: getInt64("HTTP_MAX_BODY_BYTES", 1<<20),
	}

	c.Postgres = PostgresConfig{
		DSN: mustGetEnv("POSTGRES_DSN"),
	}

	c.Redis = RedisConfig{
		Addr:     getEnv("REDIS_ADDR", "redis:6379"),
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       int(getInt64("REDIS_DB", 0)),
	}

	c.Auth = AuthConfig{
		Issuer:             getEnv("AUTH_ISSUER", "go-backend"),
		AccessTokenTTL:     getDuration("AUTH_ACCESS_TTL", 15*time.Minute),
		RefreshTokenTTL:    getDuration("AUTH_REFRESH_TTL", 7*24*time.Hour),
		AccessTokenSecret:  mustGetEnv("AUTH_ACCESS_SECRET"),
		RefreshTokenSecret: mustGetEnv("AUTH_REFRESH_SECRET"),
		BcryptCost:         int(getInt64("AUTH_BCRYPT_COST", 12)),
	}

	c.RateLimit = RateLimitConfig{
		Enabled:  strings.EqualFold(getEnv("RATE_LIMIT_ENABLED", "true"), "true"),
		Requests: getInt64("RATE_LIMIT_REQUESTS", 60),
		Window:   getDuration("RATE_LIMIT_WINDOW", time.Minute),
	}

	if err := validate(c); err != nil {
		return Config{}, err
	}

	return c, nil
}

func validate(c Config) error {
	if strings.TrimSpace(c.Postgres.DSN) == "" {
		return errors.New("POSTGRES_DSN is required")
	}
	if strings.TrimSpace(c.Auth.AccessTokenSecret) == "" || strings.TrimSpace(c.Auth.RefreshTokenSecret) == "" {
		return errors.New("AUTH_ACCESS_SECRET and AUTH_REFRESH_SECRET are required")
	}
	if subtle.ConstantTimeCompare([]byte(c.Auth.AccessTokenSecret), []byte(c.Auth.RefreshTokenSecret)) == 1 {
		return errors.New("AUTH_ACCESS_SECRET and AUTH_REFRESH_SECRET must be different")
	}
	if c.Auth.BcryptCost < 10 || c.Auth.BcryptCost > 15 {
		return errors.New("AUTH_BCRYPT_COST must be between 10 and 15")
	}
	if c.RateLimit.Requests <= 0 {
		return errors.New("RATE_LIMIT_REQUESTS must be > 0")
	}
	if c.RateLimit.Window < time.Second {
		return errors.New("RATE_LIMIT_WINDOW must be >= 1s")
	}
	if c.HTTP.MaxRequestBodyBytes <= 0 {
		return errors.New("HTTP_MAX_BODY_BYTES must be > 0")
	}
	return nil
}

func getEnv(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}

func mustGetEnv(key string) string {
	v := strings.TrimSpace(os.Getenv(key))
	return v
}

func getInt64(key string, def int64) int64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return def
	}
	return n
}

func getDuration(key string, def time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}

