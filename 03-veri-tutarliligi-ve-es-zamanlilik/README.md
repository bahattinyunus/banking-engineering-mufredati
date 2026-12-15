# Modül 03: Veri Tutarlılığı, ACID ve Eşzamanlılık Mühendisliği (PACB-301)

> **Hafta:** 5 – 6 · **Tahmini Süre:** 12–14 Saat · **Ön Koşul:** Modül 02 · **İlgili Lab:** [Lab 01 — High-Concurrency Ledger](../08-laboratuvar-ve-referans-kodlar/01-high-concurrency-ledger/)

---

## 🎯 Öğrenme Kazanımları
Bu modülü tamamlayan öğrenci:
1. **Lost Update**, **Non-Repeatable Read**, **Phantom Read** ve **Write Skew** anomalilerini eşzamanlı SQL senaryolarıyla üretir ve önler.
2. PostgreSQL `READ COMMITTED`, `REPEATABLE READ` (MVCC) ve `SERIALIZABLE` (SSI + `40001` retry) arasındaki mühendislik ödünleşimlerini analiz eder.
3. **Kanonik Kilit Sıralaması (Canonical Lock Ordering)** ile karşılıklı transferlerde deadlock olasılığını matematiksel olarak sıfırlar.
4. Maaş günü veya dev üye işyeri tahsilatlarında ortaya çıkan **Sıcak Hesap (Hot Account)** darboğazını **Account Sharding** ve **Append-Only Aggregation** ile çözer.

---

## 📚 Ders Akışı
1. [ACID ve Veritabanı İzolasyon Seviyeleri](./acid-ve-izolasyon-seviyeleri.md)
2. [Kilitleme Stratejileri: Pessimistic vs. Optimistic](./kilitleme-stratejileri.md)
3. [Sıcak Hesap Problemi (Hot Account Contention)](./sicak-hesap-problemi.md)

---

## 🔬 Gerçek Dünya Vaka Analizi: ATM Çift Çekim (Race Condition) Açıkları
Birçok genç fintech ve kripto borsasında `SELECT balance` → uygulama katmanında kontrol → `UPDATE balance` şeklindeki kilitsiz akışa aynı milisaniyede paralel 10 istek gönderilerek bakiye 10 katına kadar boşaltılmıştır (Time-of-Check to Time-of-Use — **TOCTOU** açığı).
* **Uygulama:** [Lab 01](../08-laboratuvar-ve-referans-kodlar/01-high-concurrency-ledger/) içindeki `TestConcurrentWithdrawals5000` testi bu saldırıyı 5.000 eşzamanlı goroutine ile simüle eder.

---

## 🛠️ Modül Ödevi (Kod + Tasarım)
1. [Lab 01](../08-laboratuvar-ve-referans-kodlar/01-high-concurrency-ledger/) projesini çalıştırın ve `GL_FAST_FEE` hesabı için **16 alt hesaplı (sharded) Hot Account** uzantısı ekleyin.
2. `SELECT ... FOR UPDATE` kilidi tutulurken dış bir Fraud HTTP API'si çağrılırsa ne olacağını bağlantı havuzu (connection pool) matematiğiyle hesaplayın (ör. havuz = 50 bağlantı, dış API gecikmesi = 2 sn → maksimum TPS nedir?).

---

## ❓ Kendini Sına & Mülakat Soruları
1. `REPEATABLE READ` (Snapshot Isolation) neden **Write Skew** anomalisini engelleyemez? Bankacılıktan somut bir örnek verin.
2. A→B ve B→A transferleri aynı anda geldiğinde Deadlock nasıl oluşur ve tek bir SQL kuralıyla nasıl kesin olarak önlenir?
3. Saniyede 5.000 FAST transferinin hepsi aynı `GL_COMMISSION` hesabına yazıyorsa neden `FOR UPDATE` sistemi kilitler? İki farklı çözüm önerin.
