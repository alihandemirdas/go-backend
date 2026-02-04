# Go Notları (Kısa)

## Neden interface?

`domain` içinde repository’leri interface olarak tanımlamak; service/handler katmanlarını “hangi DB kullanılıyor?” detayından ayırır. Bu sayede Mongo/SQLite gibi alternatiflere geçişte iş mantığını değiştirmezsin.

## Hata yönetimi

Go’da hata; kontrol akışının parçasıdır ve çoğunlukla “değer + error” şeklinde döner. Bu projede katmanlar arası hatalar:

- Repository → domain hata tiplerine map edilir (`ErrNotFound`, `ErrConflict`)
- Service → iş kurallarına göre `ErrUnauthorized`, `ErrInvalidArgument` gibi domain hataları döndürür
- Handler → domain hatalarını HTTP status’a çevirir

## Pointer ne zaman?

Genel yaklaşım:

- Büyük struct’lar, paylaşılacak bağımlılıklar ve “nil olabilir” senaryolarında pointer kullanılır.
- Küçük, immutable veri taşıyan tiplerde değer tipi yeterlidir.

Bu şablonda service/middleware gibi dependency taşıyan tipler çoğunlukla pointer’dır.

## Context

`context.Context` istek ömrü (deadline/cancel) ve request-scoped değerleri taşır. Auth middleware, user id bilgisini context içine koyar; handler/service bunu okuyabilir.

