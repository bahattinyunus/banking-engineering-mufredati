# Mutabakat (Reconciliation), Ters Kayıt ve Denetim İzi

> *"Finansal bir veritabanında `DELETE` yetkisi verilen uygulama kullanıcısı, saatli bombadır."*

---

## 1. Değiştirilemez Defter (Immutable Ledger) ve Ters Kayıt (Reversal)

Gerçek bir muhasebe defterinde yanlış yapılan bir işlem asla silinmez ve üzerine yazılmaz (`UPDATE`/`DELETE` yasaktır). Bunun yerine orijinal işareti tersine çeviren yeni bir **Ters Kayıt (Reversal)** eklenir.

### Örnek: Hatalı 500 TL Çekimin İptali
1. **TX-1001 (Orijinal İşlem):**
   * `Müşteri Hesabı`: `-500,00 TL`
   * `Üye İşyeri Havuzu`: `+500,00 TL`
2. **TX-1002 (Ters Kayıt — `reversed_tx_id = TX-1001`):**
   * `Müşteri Hesabı`: `+500,00 TL`
   * `Üye İşyeri Havuzu`: `-500,00 TL`

**Neden bu zorunludur?**
* Müşteri ekstresinde hem çekim hem iade şeffafça görünür.
* İhtilaf (Chargeback) veya adli incelemede geçmişteki durum birebir yeniden üretilebilir.
* Veritabanı seviyesinde `REVOKE UPDATE, DELETE ON ledger_entries FROM app_user;` ile fiziksel koruma sağlanır.

---

## 2. Üç Katmanlı Mutabakat (3-Way Reconciliation)

Bir bankanın iç defteri tek başına yeterli değildir; paranın dış dünyayla (TCMB FAST, BKM, Visa/Mastercard, muhabir bankalar) örtüşmesi gerekir.

```mermaid
flowchart LR
    A["1. İç Çekirdek Defter\n(Core Ledger)"] <--> R["Mutabakat Motoru\n(Reconciliation Engine)"]
    B["2. Ödeme Geçidi / Switch\n(Gateway / ISO 8583 Log)"] <--> R
    C["3. Dış Takas Dosyası\n(TCMB / BKM / Visa EP747)"] <--> R
    R --> OK["Eşleşen Kayıtlar\n(Matched)"]
    R --> BRK["Uyumsuzluklar\n(Breaks -> Suspense Account)"]
```

### Uyumsuzluk (Break) Tipleri ve Otomatik Çözüm
* **Timing Break (Zamanlama Farkı):** Saat 23:59:59'da geçen işlem banka defterinde Bugün, BKM dosyasında Yarın görünür. T+1 penceresinde otomatik kapanır.
* **Missing-in-Internal (Bizde Yok, Dışarıda Var):** Ağ kopması nedeniyle switch'ten onay çıkmış ama çekirdek defter geri dönmüş. Otomatik telafi veya **Şüpheli İşlem Hesabı (Suspense Account)** kaydı açılır.
* **Amount Mismatch (Tutar Farkı):** Kur veya komisyon sapması; anında yüksek öncelikli alarm üretir.

---

## 3. Kriptografik Denetim İzi (Tamper-Evident Audit Trail)

Regülasyonlar (BDDK, SOX, PCI-DSS) yalnızca *"ne değişti?"* sorusunu değil, **"kayıtların sonradan içeriden bir yönetici (insider threat) tarafından değiştirilmediğini kanıtla"** şartını da arar.

Bunun en güçlü mühendislik çözümü **Hash-Zincirli Denetim İzi (Hash-Chained Audit Log)** veya **Merkle Tree** kullanımıdır:

$$H_n = \text{SHA256}\big(H_{n-1} \parallel \text{timestamp}_n \parallel \text{actor}_n \parallel \text{payload}_n\big)$$

* Geçmişteki tek bir satırın 1 byte'ı bile değiştirilirse, o satırdan sonraki tüm hash zinciri bozulur ve doğrulama (verification) anında ihlali tespit eder.
* Ek olarak günlük son hash değeri (root hash) harici bir WORM (Write-Once-Read-Many) depolamaya veya HSM ile imzalanmış zaman damgasına (RFC 3161) yazılır.

### Her Denetim Kaydında Bulunması Gereken Minimum Alanlar
1. `event_id` (UUIDv7 — zaman sıralı)
2. `timestamp_utc` (mikrosaniye hassasiyetli)
3. `actor_id` ve `actor_type` (`HUMAN`, `SERVICE`, `AI_AGENT`)
4. `correlation_id` / `trace_id` (OpenTelemetry)
5. `action`, `resource_id`, `before_hash`, `after_hash`
6. `prev_hash` ve `entry_hash` (bütünlük zinciri)
7. `signature` (opsiyonel HMAC/Ed25519/PQC imza)
