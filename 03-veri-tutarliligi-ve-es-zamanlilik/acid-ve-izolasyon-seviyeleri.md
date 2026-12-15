# ACID ve Veritabanı İzolasyon Seviyeleri

> *"Bankacılıkta `READ COMMITTED` varsayılanını anlamadan yazılan her bakiye kontrolü, yüksek trafikte çifte harcama (double-spending) açığıdır."*

---

## 1. ACID'in Bankacılıktaki Gerçek Anlamı

* **Atomicity (Atomiklik):** Çift taraflı muhasebede borç ve alacak satırlarının ya hepsi birlikte yazılır ya hiçbiri yazılmaz.
* **Consistency (Tutarlılık):** Veritabanı her `COMMIT` sonunda tüm iş kurallarını (negatif olamayan bakiye, sıfır toplamlı işlem) korur.
* **Isolation (İzolasyon):** Aynı anda çalışan 1.000 işlem birbirinin ara durumlarını görmez ve birbirinin yazmasını ezmez.
* **Durability (Kalıcılık):** `COMMIT` onayı döndükten sonra elektrik kesilse bile WAL (Write-Ahead Log) sayesinde veri asla kaybolmaz.

---

## 2. Eşzamanlılık Anomalileri: Banka Nasıl Para Kaybeder?

### A. Lost Update (Kayıp Güncelleme) — En Yaygın Felaket
Hesapta **1.000 TL** var. Aynı milisaniyede iki ayrı ATM'den **800 TL** çekme isteği geliyor:

1. **T1:** `SELECT balance FROM accounts WHERE id = 1;` → `1000` okur.
2. **T2:** `SELECT balance FROM accounts WHERE id = 1;` → `1000` okur.
3. **T1:** `1000 >= 800` doğru → `UPDATE accounts SET balance = 200 WHERE id = 1;` → `COMMIT`
4. **T2:** `1000 >= 800` doğru → `UPDATE accounts SET balance = 200 WHERE id = 1;` → `COMMIT`

**Sonuç:** Müşteri **1.600 TL** nakit aldı ama hesabında hâlâ **200 TL** görünüyor! Banka 800 TL kaybetti.

### B. Write Skew (Yazma Çarpıklığı) — `REPEATABLE READ` Bile Yetmez!
Bir müşterinin iki hesabı var: Hesap A (`600 TL`) ve Hesap B (`600 TL`). Banka kuralı: *"İki hesabın toplam bakiyesi en az 500 TL kalmalıdır."*
* **T1:** Toplam = `1200 TL` okur, Hesap A'dan `700 TL` çeker (farklı satır: A).
* **T2:** Aynı snapshot'tan Toplam = `1200 TL` okur, Hesap B'den `700 TL` çeker (farklı satır: B).
* İki işlem farklı satırları güncellediği için PostgreSQL `REPEATABLE READ` (Snapshot Isolation) ikisini de onaylar! Yeni toplam: `-200 TL`.

---

## 3. SQL İzolasyon Seviyeleri Karşılaştırması

| İzolasyon Seviyesi | Dirty Read | Non-Repeatable Read | Phantom Read | Lost Update | Write Skew | Bankacılık Kullanımı |
| :--- | :---: | :---: | :---: | :---: | :---: | :--- |
| `READ UNCOMMITTED` | Olabilir | Olabilir | Olabilir | Olabilir | Olabilir | **ASLA KULLANILMAZ** |
| `READ COMMITTED` | Engelli | Olabilir | Olabilir | **Olabilir** (kilitsiz) | Olabilir | Sadece `FOR UPDATE` veya atomik SQL ile |
| `REPEATABLE READ` (PG) | Engelli | Engelli | Engelli (MVCC) | Engelli (`40001` hata) | **Olabilir** | Raporlama ve tek satır güncellemeleri |
| `SERIALIZABLE` (SSI) | Engelli | Engelli | Engelli | Engelli | **Engelli** | Çok satırlı kural doğrulamaları (retry gerektirir) |

---

## 4. `SERIALIZABLE` ve Retry Döngüsü Gerçeği

PostgreSQL, `SERIALIZABLE` seviyesinde **SSI (Serializable Snapshot Isolation)** kullanır. Çakışma tespit ettiğinde işlemi kilitleyip bekletmek yerine birini `SQLSTATE 40001` (`serialization_failure`) hatasıyla iptal eder.

Bu yüzden `SERIALIZABLE` veya `REPEATABLE READ` kullanan her bankacılık servisi **uygulama katmanında üstel geri çekilmeli (exponential backoff + jitter) retry döngüsü** yazmak zorundadır:

```go
for attempt := 0; attempt < maxRetries; attempt++ {
    err := runInSerializableTx(ctx, db, fn)
    if err == nil {
        return nil
    }
    if !isSerializationFailure(err) { // SQLSTATE 40001 veya 40P01 (deadlock)
        return err
    }
    time.Sleep(backoffWithJitter(attempt))
}
```
