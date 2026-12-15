# Event Sourcing ve CQRS

> *"Bir banka hesabının bakiyesi bir durum (state) değildir; başlangıçtan bugüne kadar gerçekleşen tüm olayların (events) toplamından türetilen bir projeksiyondur."*

---

## 1. Event Sourcing: Bankacılığın Doğal Veri Modeli

Aslında muhasebeciler Event Sourcing'i yazılım mühendislerinden 500 yıl önce icat etti:
* **Event Store (Olay Deposu):** Değiştirilemez `ledger_entries` (yevmiye defteri).
* **Current State (Mevcut Durum):** Hesabın anlık bakiyesi (mizan).

Event Sourcing'de yalnızca son bakiyeyi (`balance = 1450 TL`) saklamak yerine, o bakiyeyi oluşturan tüm olaylar sırayla saklanır:
1. `AccountOpened (0 TL)`
2. `FundsDeposited (+2000 TL)`
3. `CardAuthorized (-400 TL)`
4. `FastTransferSent (-150 TL)`

**Avantajları:**
* **Zaman Yolculuğu (Temporal Queries):** *"Geçen yıl 31 Aralık 23:59:59 itibarıyla bakiye neydi?"* sorusu olayları o ana kadar toplayarak kesin cevaplanır.
* **Doğal Denetim İzi:** Olayların kendisi kanıttır; ayrı bir loglama mekanizmasına ihtiyaç duymadan tam izlenebilirlik sağlar.

### Snapshot (Anlık Görüntü) Optimizasyonu
10 yıllık bir kurumsal hesabın 50 milyon hareketi varsa her bakiye sorgusunda 50 milyon olayı baştan toplamak imkânsızdır. Bu yüzden her $N$ olayda bir (veya her ay sonunda) **Snapshot** (ör. `2026-11-30 kapanış bakiyesi = 4.210.500 TL`) kaydedilir; güncel bakiye yalnızca son snapshot sonrası olaylar eklenerek hesaplanır.

---

## 2. CQRS (Command Query Responsibility Segregation)

Mobil bankacılıkta okuma trafiği (bakiye bakma, son 10 hareket, harcama grafiği) yazma trafiğinin (havale, kart çekimi) **100 katıdır**.

CQRS bu iki yolu fiziksel olarak ayırır:

```mermaid
flowchart LR
    subgraph Yazma ["Command Side (Güçlü Tutarlılık)"]
        CMD["Transfer / Provizyon Komutu"] --> WDB[("Core Ledger DB\n(PostgreSQL ACID)")]
    end

    WDB -- "Outbox / Kafka" --> PROJ["Projeksiyon İşçileri"]

    subgraph Okuma ["Query Side (Yüksek Hız / Ölçeklenebilir)"]
        PROJ --> R1[("Redis\nAnlık Bakiye Önbelleği")]
        PROJ --> R2[("Elasticsearch / OpenSearch\nİşlem Arama & Ekstre")]
        PROJ --> R3[("ClickHouse / OLAP\nHarcama Analitiği")]
    end
```

### CQRS'te Kritik Tuzak: Read-Your-Own-Writes (Kendi Yazdığını Okuma)
Müşteri 1.000 TL FAST gönderir ve 50 milisaniye sonra ana ekrana döner. Eğer okuma tarafı (Redis/Replica) henüz Kafka'dan olayı tüketmediyse, müşteri eski bakiyeyi görür ve panikleyip **tekrar para gönderir**!

**Çözümler:**
* Komut yanıtında yeni bakiye (`new_balance_minor`) ve olay versiyonu (`version: 105`) doğrudan istemciye dönülür.
* İstemci bir sonraki okuma isteğinde `X-Min-Version: 105` gönderir; okuma servisi projeksiyon henüz `105`'e ulaşmadıysa kısa süre bekler veya doğrudan Write DB'den okur.
