# Lab 04: Agentic Payment Guardrail (KYA + Deterministik Politika Motoru)

Bu laboratuvar, olasılıksal bir AI ajanının ürettiği ödeme talimatlarını çekirdek bankacılık defterine (Core Ledger) ulaşmadan önce **deterministik kurallarla** denetleyen Post-AI güvenlik katmanını uygular.

## Güvenlik ve Politika Katmanları
1. **KYA (Know Your Agent) Vekâlet Doğrulama:** Ajan kimliği, vekâlet aktifliği, son kullanma tarihi ve anlık iptal (**Kill Switch**).
2. **Kriptografik İmza ve Replay Koruması:** Kanonik ödeme niyeti üzerinde HMAC-SHA256 doğrulama, `Nonce` tekillik kontrolü ve 60 saniyelik zaman penceresi.
3. **Dolaylı Prompt Enjeksiyonu Filtresi:** Fatura açıklaması (`Memo`) ve ajan gerekçesinde (`AgentReasoning`) kural atlatma desenlerini tespit eder.
4. **Deterministik Politika Kararı:**
   * `ALLOW`: İzinli alıcı + tek işlem ve günlük bütçe limiti dahilinde otonom onay.
   * `REQUIRE_HUMAN_APPROVAL`: Yeni alıcı IBAN veya otonom eşik üstü tutarlar için müşteri biyometrik onayı (Step-Up).
   * `DENY`: Limit aşımı, imza/replay hatası, iptal edilmiş vekâlet veya enjeksiyon şüphesi.
5. **Değiştirilemez SHA-256 Hash-Zincirli Denetim İzi:** Her karar kriptografik zincirle kaydedilir; içeriden müdahale (`insider tampering`) `VerifyAuditChain()` ile anında yakalanır.

## Çalıştırma

```bash
go test -v -count=1 ./...
```
