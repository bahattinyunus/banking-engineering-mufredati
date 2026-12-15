# Modül 04: Ödeme Rayları ve Finansal İletişim Protokolleri (PACB-401)

> **Hafta:** 7 – 8 · **Tahmini Süre:** 10–12 Saat · **Ön Koşul:** Modül 02–03 · **İlgili Lab:** [Lab 03 — ISO 8583 TCP Simulator](../08-laboratuvar-ve-referans-kodlar/03-iso8583-tcp-simulator/)

---

## 🎯 Öğrenme Kazanımları
Bu modülü tamamlayan öğrenci:
1. Dört taraflı kart şemasında (POS → Acquirer → BKM/Visa/MC → Issuer) **Provizyon (Online)**, **Takas (Clearing)** ve **Mutabakat (Settlement)** aşamalarını ayırt eder.
2. Ham TCP üzerinde **ISO 8583** paketlerinin MTI, 64-bit binary Bitmap, Fixed ve LLVAR Data Element alanlarını bit düzeyinde kodlar ve çözer.
3. SWIFT MT'den **ISO 20022 MX** (`pacs.008`, `pacs.002`, `camt.053`, `UETR`) mimarisine geçişin AML ve STP üzerindeki etkisini analiz eder.
4. **TCMB FAST** 7/24 anlık ödeme akışında zaman aşımı (`PENDING_UNKNOWN` → `pacs.028`) ve önceden fonlanmış (pre-funded) likidite yönetimini tasarlar.

---

## 📚 Ders Akışı
1. [ISO 8583: Kartlı Ödeme Sistemleri](./iso-8583-kartli-sistemler.md)
2. [ISO 20022 ve SWIFT Modernizasyonu](./iso-20022-ve-swift.md)
3. [Anlık Ödeme Sistemleri: TCMB FAST, SEPA Instant ve FedNow](./anlik-odeme-sistemleri-fast.md)

---

## 🔬 Gerçek Dünya Vaka Analizi: Zaman Aşımı Sonrası Çifte Bloke
Bir kart işleminde Issuer bankası `0100` isteğini 6. saniyede onaylayıp müşterinin limitine bloke koyar; ancak Acquirer/BKM 5. saniyede timeout'a düşüp POS'a "İşlem Reddedildi" döner. Müşteri kartı tekrar okutur ve ikinci kez onay alır. Eğer Issuer **Auto-Reversal (`0420`)** mesajını işlemezse müşterinin limiti iki kez eksilir.

---

## 🛠️ Modül Ödevi (Protokol Uygulaması)
1. [Lab 03](../08-laboratuvar-ve-referans-kodlar/03-iso8583-tcp-simulator/) TCP sunucusuna **`0200` (ATM Nakit Çekim)** ve **`DE18` (MCC — Merchant Category Code)** alanlarını ekleyin.
2. TCMB FAST transferi sırasında `pacs.008` gönderildikten sonra yanıt gelmemesi durumunda çalışacak **`PENDING_UNKNOWN` → `pacs.028` → `ACCP`/`RJCT`** durum makinesini çizin.

---

## ❓ Kendini Sına & Mülakat Soruları
1. ISO 8583'te `0100`, `0110`, `0420` ve `0800` MTI kodları ne anlama gelir? Primary Bitmap'teki 1. bit `1` ise bu neyi gösterir?
2. Kartlı alışverişte para POS'ta onay alındığı saniyede neden üye işyerinin hesabına geçmez?
3. TCMB FAST'ta `pacs.008` sonrası ağ koptuğunda müşterinin blokesini hemen çözmek neden büyük bir hatadır?
