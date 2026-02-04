# Güvenlik Notları

## Şifre saklama

Kullanıcı şifreleri plaintext saklanmaz. `bcrypt` hash kullanılır (`AUTH_BCRYPT_COST`).

## Token stratejisi

- **Access token**: kısa ömürlü, her istek için `Authorization: Bearer` ile gelir.
- **Refresh token**: uzun ömürlü; access token yenilemek için kullanılır.

Refresh token’lar DB’de **hash** olarak saklanır (`sha256`). Token sızsa bile DB’den token’ı aynen almak mümkün olmaz.

## Refresh rotation

`/v1/auth/refresh` çağrısında:

- Eski refresh token DB’de revoke edilir
- Yeni access + refresh token üretilir
- Yeni refresh token hash’i DB’ye yazılır

Bu, “tek refresh token ile sonsuza kadar yenileme” riskini azaltır.

## Password reset

Password reset token’ı da DB’de hash olarak tutulur. Token tek kullanımlı işaretlenir ve şifre değişince tüm refresh token’lar revoke edilir.

## Rate limiting

IP bazlı rate limiting Redis’te atomik olarak yapılır. Cevap header’ları:

- `X-RateLimit-Limit`
- `X-RateLimit-Remaining`
- `X-RateLimit-Reset`
- `Retry-After` (limit aşıldığında)

## Prod ayarları

- `AUTH_ACCESS_SECRET` / `AUTH_REFRESH_SECRET` değerlerini güçlü ve farklı seç.
- TLS kullan (reverse proxy veya doğrudan).
- `APP_ENV=prod` iken “forgot password” akışında reset token’ı response’ta döndürme.

