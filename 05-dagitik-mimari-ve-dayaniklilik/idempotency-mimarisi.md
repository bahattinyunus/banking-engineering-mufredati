# Idempotency (Eşgüçlülük) Mimarisi

> *"Dağıtık sistemlerde ağ kopması bir istisna değil, normal çalışma halidir. Bir ödeme API'si idempotent değilse, müşterinizden aynı parayı iki kez çekmeniz yalnızca zaman meselesidir."*

---

## 1. İki General Problemi ve Çift Çekim Senaryosu

Müşteri mobil uygulamada **"1.000 TL Gönder"** butonuna basar:
1. İstek sunucuya ulaşır, sunucu 1.000 TL'yi çeker ve veritabanına `COMMIT` eder.
2. Sunucu `200 OK` yanıtını dönerken müşterinin baz istasyonu bağlantısı kopar.
3. İstemci (veya API Gateway) `Timeout` alır ve isteği otomatik olarak **tekrar dener (Retry)**.
4. Sunucu bu ikinci isteği yeni bir işlem sanırsa müşterinin hesabından **2.000 TL** çekilmiş olur!

---

## 2. Idempotency Key Durum Makinesi

İstemci, her yeni ödeme niyeti için benzersiz bir **`Idempotency-Key`** (UUIDv4) üretir ve HTTP başlığında gönderir. Aynı niyetin tüm tekrar denemeleri (retry) **aynı anahtarı** taşır.

```mermaid
stateDiagram-v2
    [*] --> IN_PROGRESS: İlk istek (Key yok -> INSERT UNIQUE)
    IN_PROGRESS --> COMPLETED: İşlem başarılı (Yanıtı kaydet)
    IN_PROGRESS --> FAILED_RETRYABLE: Geçici hata (Key'i serbest bırak / yeniden dene)
    IN_PROGRESS --> FAILED_PERMANENT: Kalıcı iş kuralı hatası (Örn. Yetersiz bakiye -> Yanıtı kaydet)
    COMPLETED --> COMPLETED: Tekrar istek -> Kayıtlı yanıtı dön (Yeniden çalıştırma!)
```

### Kritik Güvenlik Kontrolü: Payload Hash (Request Fingerprinting)
Eğer istemci aynı `Idempotency-Key` ile **farklı bir tutar veya farklı bir alıcı IBAN** gönderirse (istemci bug'ı veya saldırı), sunucu kayıtlı `request_hash` (SHA-256) ile gelen isteğin hash'ini karşılaştırmalı ve uyuşmazlıkta **`422 Unprocessable Entity` / `409 Conflict`** dönmelidir!

---

## 3. Veritabanı + Redis Hibrit Tasarımı

Sadece Redis'te `SETNX` yapmak yeterli değildir; Redis yeniden başlarsa veya bellek dolup anahtar silinirse (eviction) koruma kalkar. Bankacılıkta **tek gerçek kaynak veritabanıdır (PostgreSQL `UNIQUE` kısıtı)**:

```sql
CREATE TABLE idempotency_keys (
    idempotency_key VARCHAR(128) PRIMARY KEY,
    request_hash    CHAR(64) NOT NULL,
    status          VARCHAR(20) NOT NULL CHECK (status IN ('IN_PROGRESS', 'COMPLETED', 'FAILED')),
    http_status     INT,
    response_body   JSONB,
    locked_until    TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### Eşzamanlı Çift İstek (Concurrent Duplicate) Yönetimi
Aynı `Idempotency-Key` ile iki istek **aynı milisaniyede** gelirse:
* 1. istek `INSERT INTO idempotency_keys ...` ile satırı oluşturur ve `IN_PROGRESS` kilidini alır.
* 2. istek `UNIQUE VIOLATION` alır, kaydın `IN_PROGRESS` olduğunu görür ve **`409 Conflict` (`Retry-After: 1`)** döner (asla paralel çalıştırmaz).
* Eğer 1. isteği işleyen pod çökerse, `locked_until` (lease timeout — ör. 30 sn) dolduktan sonra yeni bir deneme devralabilir.

---

## 4. Uygulamalı Laboratuvar
Ağ kopması simülasyonu, payload parmak izi doğrulaması, eşzamanlı çakışma koruması ve Transactional Outbox içeren çalışan Go servisi için bkz: [`02-idempotent-payment-gateway`](../08-laboratuvar-ve-referans-kodlar/02-idempotent-payment-gateway/).
