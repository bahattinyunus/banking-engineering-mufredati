# Modül 05: Dağıtık Mimari, Idempotency ve Dayanıklılık (PACB-501)

> **Hafta:** 9 – 10 · **Tahmini Süre:** 10–12 Saat · **Ön Koşul:** Modül 03–04 · **İlgili Lab:** [Lab 02 — Idempotent Payment Gateway](../08-laboratuvar-ve-referans-kodlar/02-idempotent-payment-gateway/)

---

## 🎯 Öğrenme Kazanımları
Bu modülü tamamlayan öğrenci:
1. Ağ kopması ve eşzamanlı retry saldırıları altında sıfır çift çekim garantisi veren **Idempotency Durum Makinesi** (ve SHA-256 payload parmak izi) tasarlar.
2. **Dual-Write (İkili Yazma)** problemini **Transactional Outbox** (`FOR UPDATE SKIP LOCKED` veya Debezium CDC) + **Idempotent Consumer** ile çözer.
3. Çok servisli uluslararası transfer ve kredi kullandırım akışlarını **SAGA Orkestrasyonu** ve telafi işlemleriyle (Compensating Transactions) kurgular.
4. **Event Sourcing**, **Snapshot** ve **CQRS** mimarisinde *Read-Your-Own-Writes* tutarlılığını sağlar.

---

## 📚 Ders Akışı
1. [Idempotency (Eşgüçlülük) Mimarisi](./idempotency-mimarisi.md)
2. [SAGA Deseni ve Transactional Outbox](./saga-ve-transactional-outbox.md)
3. [Event Sourcing ve CQRS](./event-sourcing-ve-cqrs.md)

---

## 🔬 Gerçek Dünya Vaka Analizi: Dual-Write Nedeniyle "Hayalet Ödemeler"
Bir ödeme servisi PostgreSQL'e `COMMIT` attıktan sonra Kafka'ya `PaymentCompleted` basarken OOMKill yer. Müşterinin bakiyesi düşmüştür, ancak muhasebe ve alıcı bildirim servisi bu ödemeden hiç haberdar olmaz. Gün sonunda mutabakat kırılır ve operasyon ekibi saatlerce manuel düzeltme yapar.
* **Çözüm:** [Lab 02](../08-laboratuvar-ve-referans-kodlar/02-idempotent-payment-gateway/) içindeki `TestTransactionalOutboxUnderFlakyNetwork` bu senaryoyu broker'ı 2 kez düşürüp 3. denemede olayı kayıpsız teslim ederek kanıtlar.

---

## 🛠️ Modül Ödevi (Kod + Tasarım)
1. [Lab 02](../08-laboratuvar-ve-referans-kodlar/02-idempotent-payment-gateway/) içine bir **Idempotent Consumer** (işlenmiş `event_id` seti tutan bildirim/muhasebe tüketicisi) ekleyip, broker aynı olayı 3 kez teslim etse bile tüketicinin yalnızca 1 kez işlediğini test edin.
2. 4 adımlı bir **Yurt Dışı SWIFT Transfer SAGA'sı** (`ReserveFunds` → `LockFX` → `ScreenAML` → `SendSwift`) için her adımın telafi işlemini ve başarısızlık matrisini çizin.

---

## ❓ Kendini Sına & Mülakat Soruları
1. Sadece Redis `SETNX` ile Idempotency kurmak bankacılıkta neden yetersizdir?
2. İstemci aynı `Idempotency-Key` ile önce `100 TL`, 2 saniye sonra `900 TL` gönderirse sunucu ne yapmalıdır?
3. CQRS kullanan mobil bankacılıkta müşteri havale yaptıktan 50ms sonra eski bakiyeyi görürse nasıl bir iş riski doğar ve bunu teknik olarak nasıl çözersiniz?
