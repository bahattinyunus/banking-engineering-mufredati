# Modül 08: Uygulamalı Laboratuvarlar ve Ödev Föyleri (PACB-801)

> **Hafta:** 6 – 16 · **Dil:** Go 1.22+ (Sıfır Harici Bağımlılık) · **CI Doğrulama:** `go vet` + `go test -race`

Bu klasör, müfredattaki teorik ilkeleri gerçek çalışan koda ve stres testlerine dönüştüren **4 uygulamalı laboratuvar** içerir. Her laboratuvar kendi başına derlenebilir, test edilebilir ve Bitirme Projesi'nde ([`MUFREDAT.md`](../MUFREDAT.md)) tek bir mini çekirdek bankada birleştirilebilir.

---

## 🧪 Laboratuvar Listesi ve İlgili Modüller

| Lab | İlgili Modül | Temel Mühendislik Hedefi | Zorunlu Test Kanıtı |
| :--- | :---: | :--- | :--- |
| **[01-high-concurrency-ledger](./01-high-concurrency-ledger/)** | Modül 02 & 03 | `int64` çift taraflı muhasebe, kanonik kilit sıralaması, ters kayıt | 5.000 eşzamanlı çekim, 2.000 çift yönlü transfer, `VerifyInvariants() == nil` |
| **[02-idempotent-payment-gateway](./02-idempotent-payment-gateway/)** | Modül 05 | Idempotency durum makinesi, SHA-256 payload kontrolü, Transactional Outbox | 50 eşzamanlı retry → tek çekim, 422 payload uyuşmazlığı, flaky broker relay |
| **[03-iso8583-tcp-simulator](./03-iso8583-tcp-simulator/)** | Modül 04 | Ham TCP 2-byte framing, 64-bit binary Bitmap, `0100/0110/0400/0800` | Canlı TCP üzerinden Echo, Onay (`00`), Yetersiz Bakiye (`51`), İptal (`0400`) |
| **[04-agentic-payment-guardrail](./04-agentic-payment-guardrail/)** | Modül 06 & 07 | KYA vekâlet, HMAC-SHA256, replay/injection savunması, hash-zincirli audit | Otonom onay, Step-Up, günlük limit, enjeksiyon/sahte imza/replay/tamper testi |

---

## 🚀 Geliştirme Bonus Görevleri (Senior Seviye Alıştırmalar)

Her laboratuvarı kendi başınıza şu ek görevlerle genişletmeniz önerilir:

1. **Lab 01 Bonus:** `GL_FAST_FEE` hesabı için 16-shard Hot Account desteği ekleyin ve tek hesap vs. 16-shard throughput farkını Go benchmark (`go test -bench=.`) ile ölçün.
2. **Lab 02 Bonus:** `Gateway` içine bir `IdempotentConsumer` ekleyin ve aynı `OutboxEvent` 5 kez teslim edilse bile yan etkinin tam 1 kez oluştuğunu kanıtlayın.
3. **Lab 03 Bonus:** İkincil Bitmap (Secondary Bitmap — Bit 1 = `1`, DE65–DE128) ve `DE52` (PIN Block hex) alanını ekleyin.
4. **Lab 04 Bonus:** 3 ardışık `DENY` sonrası ajanı otomatik karantinaya alan devre kesici (Circuit Breaker / Auto-Revoke) ve OpenTelemetry uyumlu `trace_id` alanı ekleyin.
