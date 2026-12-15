# SAGA Deseni ve Transactional Outbox

> *"Mikroservislerde `db.Commit()` yaptıktan hemen sonra `kafka.Publish()` çağırıyorsanız, iki satır arasında pod çöktüğünde bankanızın defteriyle olay akışı sonsuza dek birbirinden kopar."*

---

## 1. İkili Yazma (Dual-Write) Problemi

Bir ödeme servisi hem kendi veritabanına hem Kafka'ya yazmak istediğinde:
1. `db.Commit()` başarılı olur.
2. Tam `kafka.Publish()` çağrılacakken ağ kopar veya pod OOMKill yer.
3. **Sonuç:** Para hesaptan düştü ama bildirim/takas/muhasebe servislerine hiçbir olay gitmedi!

Veritabanı ve mesaj broker'ı arasında dağıtık 2PC (Two-Phase Commit / XA) kullanmak performans ve erişilebilirlik açısından modern mikroservislerde tercih edilmez. Çözüm: **Transactional Outbox**.

---

## 2. Transactional Outbox Mimarisi

İş verisi (`payments`, `ledger_entries`) ile yayınlanacak olay (`outbox_events`), **aynı veritabanı transaction'ı içinde** atomik olarak yazılır.

```mermaid
flowchart LR
    API["Payment Service"] -->|Tek ACID TX| DB[("PostgreSQL\n1. payments\n2. outbox_events")]
    DB -->|Polling SKIP LOCKED\nveya CDC Debezium| Relay["Outbox Relay Worker"]
    Relay -->|At-Least-Once| Kafka["Apache Kafka"]
    Kafka --> Consumer["Tüketici Servisler\n(Idempotent Consumer)"]
```

### Outbox Tablosu
```sql
CREATE TABLE outbox_events (
    id             BIGSERIAL PRIMARY KEY,
    aggregate_type VARCHAR(64) NOT NULL,  -- 'PAYMENT'
    aggregate_id   VARCHAR(64) NOT NULL,
    event_type     VARCHAR(64) NOT NULL,  -- 'PaymentCompleted'
    payload        JSONB NOT NULL,
    status         VARCHAR(16) NOT NULL DEFAULT 'PENDING',
    retry_count    INT NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at   TIMESTAMPTZ
);
CREATE INDEX idx_outbox_pending ON outbox_events (id) WHERE status = 'PENDING';
```

> **Önemli:** Outbox **At-Least-Once (En Az Bir Kez)** teslimat garantisi verir; aynı olay ağ hatası yüzünden Kafka'ya 2 kez basılabilir. Bu yüzden her tüketici servis **Idempotent Consumer** (işlenen `event_id`'leri saklayan) olmak zorundadır.

---

## 3. SAGA Deseni: Dağıtık İşlemlerde Telafi (Compensating Transactions)

Örneğin bir **Yurt Dışı Döviz Transferi** 4 ayrı servisi ilgilendirir:
1. **Ledger Servisi:** Müşteri TRY hesabına bloke koy (`ReserveFunds`).
2. **FX Servisi:** Döviz kurunu kilitle (`LockFXRate`).
3. **Compliance / AML Servisi:** Yaptırım taraması yap (`ScreenSanctions`).
4. **SWIFT Gateway:** `pacs.008` gönder (`DispatchSwift`).

Eğer 3. adımda (AML taraması) işlem reddedilirse, SAGA orkestratörü önceki adımların **telafi işlemlerini (Compensating Transactions)** ters sırayla çalıştırır:
* `ReleaseFXRate` → `ReleaseFundsHold` (Blokeyi çöz).

### Orkestrasyon vs. Koreografi
* **Koreografi (Choreography):** Servisler birbirinin olaylarını dinler. 2–3 adımda basittir ama 5+ adımda "hangi servis neyi tetikledi?" kaosu çıkar.
* **Orkestrasyon (Orchestration — ör. Temporal.io):** Merkezi bir dayanıklı durum makinesi (Workflow Engine) her adımı, zaman aşımını ve telafi akışını deterministik olarak yönetir. Bankacılıkta karmaşık ödeme ve kredi akışları için **Orkestrasyon** standarttır.
