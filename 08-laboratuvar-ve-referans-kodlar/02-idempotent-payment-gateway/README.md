# Lab 02: Idempotent Payment Gateway + Transactional Outbox

Bu laboratuvar, ağ kopmaları ve tekrarlı istekler altında **sıfır çift çekim** ve **sıfır kayıp olay** garantisi veren ödeme geçidi mimarisini Go ile uygular:

* **Idempotency Durum Makinesi:** `IN_PROGRESS` (409 Conflict), `COMPLETED` (önbellekten aynı yanıt), `FAILED` (kalıcı iş kuralı hatası) ve çökme kurtarma için `leaseTimeout`.
* **Payload Fingerprinting (SHA-256):** Aynı `Idempotency-Key` ile farklı tutar veya IBAN gönderilirse `422 Unprocessable Entity` ile reddeder.
* **Transactional Outbox & Relay:** Bakiye düşümü ve `PaymentCompleted` olayı tek atomik işlemde yazılır; Kafka/broker kesintisinde olay kaybolmaz, broker ayağa kalktığında Relay tarafından teslim edilir.

## Çalıştırma

```bash
go test -v -count=1 ./...
```
