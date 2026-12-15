# Anlık Ödeme Sistemleri: TCMB FAST, SEPA Instant ve FedNow

> *"EFT mesai saatlerinde çalışan bir trense; TCMB FAST 7/24 saniyeler içinde kesinleşen (finality) bir yüksek hızlı raylı sistemdir."*

---

## 1. Anlık Ödeme Sistemlerinin Ortak Özellikleri

Geleneksel EFT ve ACH sistemleri işlemleri gün içinde toplu paketler (batch) halinde takas ederken, modern anlık ödeme rayları (**TCMB FAST**, **SEPA Instant — TIPS**, **ABD FedNow**, **Hindistan UPI**, **Brezilya Pix**) dört temel garanti verir:

1. **7/24/365 Kesintisiz Çalışma:** Resmi tatil, hafta sonu veya gece yarısı kavramı yoktur.
2. **Saniyeler İçinde Kesinlik (Immediate Finality):** İşlem 5–20 saniye içinde ya geri dönülemez biçimde tamamlanır (`ACCP`) ya da reddedilir (`RJCT`).
3. **ISO 20022 Mesajlaşma:** `pacs.008` (transfer isteği) ve `pacs.002` (durum yanıtı) ikilisi kullanılır.
4. **Anında Kullanılabilir Fon:** Alıcı banka parayı saniyesinde müşterisinin çekilebilir bakiyesine yansıtır.

---

## 2. TCMB FAST Akış Mimarisi (Uçtan Uca)

```mermaid
sequenceDiagram
    participant G as Gönderen Müşteri
    participant BA as Banka A (Gönderen)
    participant FAST as TCMB FAST Merkezi
    participant BB as Banka B (Alıcı)
    participant A as Alıcı Müşteri

    G->>BA: Transfer İsteği (IBAN / KOLAS)
    BA->>BA: Bakiye Bloke + Fraud + Idempotency
    BA->>FAST: pacs.008 (Ödeme İsteği)
    FAST->>FAST: Banka A TCMB Likidite Kontrolü & Rezerve
    FAST->>BB: pacs.008 (Alıcı Bankaya İletim)
    BB->>BB: Hesap/IBAN + İsim + Yaptırım Kontrolü
    BB-->>FAST: pacs.002 (ACCP - Kabul Edildi)
    FAST->>FAST: Merkez Bankası Hesaplarında Kesin Takas
    FAST-->>BA: pacs.002 (ACCP - Kesinleşti)
    FAST-->>BB: pacs.002 (ACCP - Kesinleşti)
    BA->>BA: Bloke -> Kesin Borç Kaydı
    BB->>A: Bakiye Artışı + Anlık Bildirim
```

### KOLAS (Kolay Adresleme Sistemi)
TCMB FAST ile birlikte 26 haneli IBAN yerine telefon numarası, T.C. Kimlik No, e-posta veya pasaport numarası merkezi **BKM KOLAS** dizini üzerinden anlık olarak IBAN'a çözümlenir.

---

## 3. En Zor Mühendislik Problemi: "Belirsiz Sonuç" (Timeout / Indeterminate State)

Banka A `pacs.008` mesajını TCMB FAST'a gönderdikten sonra **ağ kopar** ve 15 saniye içinde `pacs.002` yanıtı gelmezse ne olur?

* **Asla yapılmaması gereken:** Müşterinin blokesini hemen çözüp *"işlem başarısız"* demek! Çünkü FAST aslında işlemi onaylamış ve Banka B parayı alıcıya ödemiş olabilir.
* **Doğru mimari:**
  1. İşlem `PENDING_UNKNOWN` (Sorgulanıyor) durumunda tutulur, bloke korunur.
  2. Banka A, FAST merkezine **`pacs.028` (Payment Status Request)** sorgusu atar.
  3. Yanıt `ACCP` gelirse bloke kesin borca dönüştürülür; `RJCT` gelirse bloke çözülür ve müşteriye iade edilir.

---

## 4. 7/24 Likidite Yönetimi (Pre-Funded Liquidity)

Anlık ödeme sistemlerinde bankalar gece yarısı Merkez Bankası'ndan borç alamaz. Bu yüzden her bankanın TCMB FAST havuzunda **önceden fonlanmış (pre-funded) likiditesi** bulunmalıdır.
* Gelen FAST ödemeleri bankanın likiditesini artırır, gidenler azaltır.
* Modern bankalar, hafta sonu veya maaş günlerinde likidite tıkanması yaşamamak için **gerçek zamanlı likidite tahmin modelleri** ve otomatik eşik alarmları çalıştırır.
