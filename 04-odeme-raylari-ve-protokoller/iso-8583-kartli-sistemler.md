# ISO 8583: Kartlı Ödeme Sistemlerinin Ortak Dili

> *"Bir kafede kartınızı POS cihazına okuttuğunuzda 400 milisaniye içinde 4 kurumdan geçip bankanızın çekirdeğine ulaşan paket, JSON değil; 1987'den beri yaşayan bit-düzeyinde sıkıştırılmış bir ISO 8583 TCP mesajıdır."*

---

## 1. Dört Taraflı Kart Şeması (Four-Party Model)

```mermaid
sequenceDiagram
    participant POS as POS / Üye İşyeri
    participant Acq as Acquirer (POS Bankası)
    participant Net as Kart Ağı (BKM / Visa / MC)
    participant Iss as Issuer (Kart Sahibi Bankası)

    POS->>Acq: 0100 Provizyon İsteği (TCP / ISO 8583)
    Acq->>Net: 0100 Yönlendirme (BIN Tablosu ile)
    Net->>Iss: 0100 Yetkilendirme Talebi
    Iss->>Iss: PIN/HSM + Bakiye + Fraud Kontrolü + Bloke
    Iss-->>Net: 0110 Onay (DE39 = "00", DE38 = AuthCode)
    Net-->>Acq: 0110 Yanıt
    Acq-->>POS: 0110 Onaylandı (Slip Basılır)
```

---

## 2. Ham ISO 8583 Paket Anatomisi

Bir ISO 8583 TCP mesajı şu 4 bölümden oluşur:

```text
+-------------------+--------+--------------------+------------------------------+
| Length Header (2B)| MTI(4B)| Primary Bitmap(8B) | Data Elements (DE2..DE64)    |
+-------------------+--------+--------------------+------------------------------+
```

### A. MTI (Message Type Indicator — 4 Haneli Kod)
Her hanenin belirli bir anlamı vardır:
* **1. Hane (Versiyon):** `0` = ISO 8583:1987, `1` = 1993, `2` = 2003
* **2. Hane (Mesaj Sınıfı):** `1` = Authorization (Provizyon), `2` = Financial (Finansal), `4` = Reversal (İptal), `8` = Network Management (Echo/Sign-on)
* **3. Hane (Fonksiyon):** `0` = Request, `1` = Request Response, `2` = Advice, `3` = Advice Response
* **4. Hane (Kaynak):** `0` = Acquirer, `1` = Acquirer Repeat, `2` = Issuer

| MTI | Anlamı |
| :---: | :--- |
| **`0100`** | Provizyon İsteği (Authorization Request) |
| **`0110`** | Provizyon Yanıtı (Authorization Response) |
| **`0200`** | Finansal İşlem İsteği (ATM Nakit Çekim) |
| **`0400` / `0420`** | Ters İşlem / İptal (Reversal — zaman aşımında otomatik gönderilir) |
| **`0800` / `0810`** | Ağ Yönetimi (Heartbeat / Echo Test / Key Exchange) |

### B. Bitmap (Bit Haritası — 64 Bit = 8 Byte veya 16 Hex Karakter)
Bitmap, mesajda hangi veri alanlarının (**Data Elements — DE**) bulunduğunu belirtir.
* **Bit 1 = `1`** ise ikincil bitmap (Secondary Bitmap — DE65..DE128) mevcuttur.
* **Bit 2 = `1`** ise `DE2` (PAN — Kart Numarası) pakette vardır.
* **Bit 4 = `1`** ise `DE4` (İşlem Tutarı — 12 haneli sabit, kuruş cinsinden, ör. `000000015000` = 150,00 TL) pakette vardır.

### C. Kritik Data Elements (DE)

| Alan | Format | Açıklama | Örnek |
| :---: | :--- | :--- | :--- |
| **DE2** | `LLVAR` | PAN (Kart Numarası — ilk 2 hane uzunluk) | `16` + `454360...` |
| **DE3** | `N6` | Processing Code (`000000` = Alışveriş) | `000000` |
| **DE4** | `N12` | Tutar (En küçük birim — kuruş) | `000000025000` (250 TL) |
| **DE7** | `N10` | İletim Tarih/Saati (`MMDDhhmmss`) | `1215153000` |
| **DE11** | `N6` | STAN (System Trace Audit Number — benzersiz takip no) | `000142` |
| **DE38** | `AN6` | Approval Code (Onay Kodu) | `A12345` |
| **DE39** | `AN2` | Response Code (`00`=Onay, `51`=Yetersiz Bakiye, `05`=Red, `14`=Geçersiz Kart) | `00` |
| **DE41** | `ANS8` | Terminal ID (POS/ATM Kimliği) | `POS00001` |
| **DE49** | `N3` | Para Birimi (ISO 4217 sayısal — `949` = TRY, `840` = USD) | `949` |

---

## 3. Provizyon vs. Takas (Authorization vs. Clearing & Settlement)

Kartlı sistemlerde para POS'ta **anında karşı bankaya geçmez**:
1. **Provizyon (Online — `0100`/`0110`):** Kart sahibinin limitine/bakiyesine yalnızca **bloke (hold)** konur.
2. **Takas (Clearing — Batch / IPM / EP747):** Gün sonunda POS bankası gerçekleşen satışları toplu dosya olarak BKM/Visa/Mastercard'a iletir; bloke kesin borca dönüşür.
3. **Mutabakat (Settlement):** Bankalar arası net borç/alacak bakiyesi TCMB üzerinden nakit olarak kapatılır.

### Zaman Aşımı ve Otomatik Reversal (`0400`/`0420`)
Issuer `0110` yanıtını 5 saniye içinde dönemezse Acquirer/Switch işlemi reddeder ve **"Stand-in / Timeout Reversal (`0420`)"** gönderir. Eğer Issuer aslında onayı verip blokeyi koymuşsa, bu `0420` mesajı blokeyi kaldırır (çift çekimi önler).

---

## 4. Uygulamalı Laboratuvar
2-byte uzunluk önekli ham ISO 8583 TCP sunucu ve istemci simülatörü için bkz: [`03-iso8583-tcp-simulator`](../08-laboratuvar-ve-referans-kodlar/03-iso8583-tcp-simulator/).
