# Kilitleme Stratejileri: Pessimistic vs. Optimistic Locking

> *"Yanlış kilitleme stratejisi iki şeyden birine yol açar: ya veriniz bozulur ya da veritabanınız deadlock fırtınasında kilitlenir."*

---

## 1. Kötümser Kilitleme (Pessimistic Locking — `SELECT ... FOR UPDATE`)

Çakışma ihtimalinin yüksek olduğu (örneğin popüler bir hesap veya kart provizyonu) senaryolarda satır okunduğu anda veritabanı seviyesinde kilitlenir; diğer işlemler o satır serbest kalana kadar bekler.

```sql
BEGIN;
SELECT balance_minor FROM accounts WHERE id = $1 FOR UPDATE;
-- Bakiye kontrolü ve ledger_entries yazımı
UPDATE accounts SET balance_minor = balance_minor - $2 WHERE id = $1;
COMMIT;
```

### Deadlock (Kilitlenme) Tuzakları ve Kanonik Sıralama Çözümü
* **İşlem 1:** Hesap A'dan Hesap B'ye transfer → Önce `A`'yı kilitler, sonra `B`'yi ister.
* **İşlem 2:** Hesap B'den Hesap A'ya transfer → Önce `B`'yi kilitler, sonra `A`'yı ister.
* **Sonuç:** **DEADLOCK!** İki işlem sonsuza dek birbirini bekler, veritabanı birini öldürür (`40P01`).

**Altın Kural (Canonical Lock Ordering):** Birden fazla hesap kilitlenecekse hesaplar **her zaman deterministik bir sırayla** (ör. `account_id ASC`) kilitlenir:

```sql
-- A ve B hesaplarını her zaman ID sırasına göre tek sorguda kilitle
SELECT id, balance_minor
FROM accounts
WHERE id IN ($1, $2)
ORDER BY id ASC
FOR UPDATE;
```

Bu basit kural döngüsel bekleme (circular wait) koşulunu matematiksel olarak ortadan kaldırır ve **deadlock olasılığını sıfırlar**.

---

## 2. İyimser Kilitleme (Optimistic Locking — Version / CAS)

Çakışma ihtimalinin düşük olduğu (ör. bireysel müşteri profili veya nadiren güncellenen kredi dosyası) yerlerde veritabanı kilidi tutulmaz; satıra bir `version` kolonu eklenir (**Compare-And-Swap**).

```sql
-- 1. Oku
SELECT balance_minor, version FROM accounts WHERE id = $1;
-- Okunan: balance=100000, version=42

-- 2. Koşullu Güncelle
UPDATE accounts
SET balance_minor = balance_minor - $2,
    version = version + 1
WHERE id = $1
  AND version = 42
  AND balance_minor >= $2;
```

* Eğer `ROWS AFFECTED == 0` dönerse araya başka bir işlem girmiştir; işlem yeniden okunur ve tekrar denenir (retry).
* **Tehlike:** Yüksek çekişmeli (high-contention) bir hesapta Optimistic Locking, saniyede binlerce boşa dönen retry (**livelock / CPU yanması**) üretir.

---

## 3. Kuyruk İşleme İçin `FOR UPDATE SKIP LOCKED`

Transactional Outbox veya toplu ödeme işleyicilerinde birden fazla worker aynı satırları çekip birbirini bloklamamalıdır. PostgreSQL'in `SKIP LOCKED` özelliği bu iş için tasarlanmıştır:

```sql
SELECT id, payload
FROM outbox_events
WHERE status = 'PENDING'
ORDER BY id ASC
LIMIT 50
FOR UPDATE SKIP LOCKED;
```

Her worker kilitlenmemiş 50 olayı hiç beklemeden alır ve işler.

---

## 4. Ne Zaman Hangisi?

| Kriter | Pessimistic (`FOR UPDATE`) | Optimistic (`version`) |
| :--- | :--- | :--- |
| **Çakışma Oranı** | Yüksek (Havuz hesap, maaş, kart) | Düşük (Bireysel hesap, düşük TPS) |
| **Kilit Bekleme** | Veritabanı kuyruğunda bekler | Beklemez, uygulama katmanında retry |
| **Deadlock Riski** | Var (Kanonik sıralamayla sıfırlanır) | Yok |
| **Veritabanı Bağlantısı** | Kilit boyunca açık tutulur (kısa tut!) | Sorgular arası bağlantı boşta kalabilir |

> **Kural:** Kilit (`FOR UPDATE`) açıkken **ASLA** dış HTTP çağrısı (FAST, SMS, Fraud API) yapmayın! Dış servis 3 saniye gecikirse veritabanı bağlantı havuzu (connection pool) saniyeler içinde tükenir ve tüm banka kilitlenir.
