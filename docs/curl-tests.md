# Curl Test Komutları (Access Token ile)

## Değişkenler

Bu dosyada gerçek token/secret commit etmeyin. Token’ı login/register response’undan alıp aşağıdaki değişkene yapıştırın.

### Windows PowerShell

```powershell
$BASE="http://localhost:8080"
$ACCESS_TOKEN="<ACCESS_TOKEN_BURAYA_YAPISTIR>"
```

### Bash (Linux/macOS/Git Bash)

```bash
BASE="http://localhost:8080"
ACCESS_TOKEN="<ACCESS_TOKEN_BURAYA_YAPISTIR>"
```

## Sağlık kontrolü

### Windows PowerShell

```powershell
curl.exe -sS "$BASE/healthz"
```

### Bash

```bash
curl -sS "$BASE/healthz"
```

## `GET /v1/me` (Bearer Access Token)

### Windows PowerShell

```powershell
curl.exe -sS -H "Authorization: Bearer $ACCESS_TOKEN" "$BASE/v1/me"
```

Header’ları da görmek istersen:

```powershell
curl.exe -i -H "Authorization: Bearer $ACCESS_TOKEN" "$BASE/v1/me"
```

### Bash

```bash
curl -sS -H "Authorization: Bearer $ACCESS_TOKEN" "$BASE/v1/me"
```

Header’ları da görmek istersen:

```bash
curl -i -H "Authorization: Bearer $ACCESS_TOKEN" "$BASE/v1/me"
```

## Rate Limit testi (çoklu istek)

Rate limit middleware tüm isteklerde aktif. Varsayılan ayarlarla limit aşılınca `429` ve rate limit header’ları döner.

### Windows PowerShell (header’lı, 120 istek)

```powershell
for ($i=0; $i -lt 120; $i++) { curl.exe -i "$BASE/healthz" }
```

Sadece status code görmek istersen:

```powershell
for ($i=0; $i -lt 120; $i++) { curl.exe -sS -o NUL -w "%{http_code}`n" "$BASE/healthz" }
```

### Bash (header’lı, 120 istek)

```bash
for i in $(seq 1 120); do curl -i "$BASE/healthz"; done
```

Sadece status code görmek istersen:

```bash
for i in $(seq 1 120); do curl -sS -o /dev/null -w "%{http_code}\n" "$BASE/healthz"; done
```

## Rate limit header’larını doğrulama

```bash
curl -i "$BASE/healthz"
```

Beklenen header’lar:

- `X-RateLimit-Limit`
- `X-RateLimit-Remaining`
- `X-RateLimit-Reset`
- Limit aşılınca ayrıca `Retry-After`

