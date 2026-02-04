# Mimari

Bu projede “bağımlılıkların içe doğru akması” hedeflenir: üst katmanlar alt katmanların detaylarını bilmez; sadece arayüzleri (interface) bilir.

## Katmanlar

### `internal/domain`

- **Entity**: `User`, `RefreshToken`, `PasswordResetToken`
- **Repository arayüzleri**: `UserRepository`, `RefreshTokenRepository`, `PasswordResetRepository`
- **UoW**: `UnitOfWork` ve transaction içinde kullanılacak `TxRepositories`

Bu katman; uygulamanın en stabil kısmıdır. Veritabanı, HTTP, Redis, JWT gibi detaylar bu katmana girmez.

### `internal/repository`

Somut implementasyonlar:

- `internal/repository/postgres`: Postgres + transaction (`UnitOfWork`)
- `internal/repository/redis`: Redis client + rate limit sayaçları

Service katmanı sadece `domain` arayüzlerini görür. Yarın `UserRepository` için Mongo implementasyonu yazarsan, service/handler kodunu değiştirmeden DI wiring’inde o implementasyonu takabilirsin.

### `internal/service`

İş kuralları burada yaşar.

- Auth akışları (register/login/refresh/logout/reset)
- Token üretme/doğrulama ve hashleme

Service fonksiyonları genellikle:

- Input doğrulama
- Transaction başlatma (`UnitOfWork.WithinTx`)
- Repository çağrıları
- Domain seviyesinde hata döndürme (`domain.ErrUnauthorized` vb.)

### `internal/handler`

HTTP tarafı burada:

- JSON decode/encode
- HTTP status mapping
- Route tanımları

Handler katmanı; “HTTP istek/cevap” detayları ile uğraşır. İş kuralları `service` katmanına delegedir.

### `pkg/middleware`

Çapraz kesen endişeler:

- JWT auth (Authorization: Bearer)
- Redis rate limit
- Panic recover

## Dependency Injection (DI)

DI wiring `cmd/api/main.go` içinde yapılır.

- Config yüklenir
- Postgres/Redis bağlantıları açılır
- `UnitOfWork` oluşturulur
- `TokenManager`, `AuthService`, `UserService` oluşturulur
- Middleware ve router dependency’leri bağlanır

