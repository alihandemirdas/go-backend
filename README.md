# Go Backend Clean Architecture Şablonu

Bu repo; Clean Architecture katmanlarını (`domain` / `repository` / `service` / `handler`) ve bağımlılık enjeksiyonunu (DI) kullanan, `net/http` tabanlı bir backend başlangıç şablonudur. Açıklamalar `docs/` altındadır.

## Özellikler

- `net/http` + `chi` router
- PostgreSQL (agnostik repository arayüzleri ile)
- Redis tabanlı IP rate limiting (atomic Lua script)
- JWT Access/Refresh token (refresh rotation)
- Register/Login/Refresh/Logout
- Password reset (token üretimi + kullanıldı işaretleme)
- Dockerfile + `docker-compose.yml` (Postgres + Redis + App)

## Klasör Yapısı

- `cmd/api/`: giriş noktası
- `internal/domain/`: entity ve repository interface’leri
- `internal/repository/`: Postgres/Redis implementasyonları
- `internal/service/`: iş mantığı
- `internal/handler/`: HTTP handler’lar + HTTP yardımcıları
- `pkg/middleware/`: auth + rate limit + recover middleware
- `migrations/`: SQL migration’lar
- `docs/`: eğitici notlar ve mimari açıklamalar

## Çalıştırma (Docker)

Docker kuruluysa:

```bash
docker compose up --build
```

`APP_ENV=dev` iken `/v1/auth/forgot` endpoint’i reset token’ını response içinde döner (demo amaçlı).

## Endpoint’ler

- `GET /healthz`
- `POST /v1/auth/register`
- `POST /v1/auth/login`
- `POST /v1/auth/refresh`
- `POST /v1/auth/logout`
- `POST /v1/auth/forgot`
- `POST /v1/auth/reset`
- `GET /v1/me` (Bearer access token)

## Dokümantasyon

- `docs/architecture.md`
- `docs/security.md`
- `docs/go-notes.md`

