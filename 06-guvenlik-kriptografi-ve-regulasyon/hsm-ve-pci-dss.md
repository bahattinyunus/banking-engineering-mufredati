# HSM (Hardware Security Module) ve PCI-DSS Güvenlik Mimarisi

> *"Bir bankanın ana şifreleme anahtarı (Master Key) asla RAM'de, diskte veya bir `.env` dosyasında düz metin olarak bulunmaz; yalnızca fiziksel müdahalede kendini imha eden bir HSM cihazının içinde yaşar."*

---

## 1. HSM (Donanımsal Güvenlik Modülü) Nedir?

Bankacılıkta **FIPS 140-3 Level 3+** sertifikalı ödeme HSM'leri (Thales payShield, Utimaco, Futurex) kriptografik işlemlerin fiziksel kalesidir:
* **Tamper-Responsive (Fiziksel Müdahale Koruması):** Cihazın kasası açılmaya, delinmeye veya voltajla manipüle edilmeye çalışıldığı anda içindeki tüm anahtarlar milisaniyeler içinde sıfırlanır (zeroization).
* **Anahtarlar Dışarı Çıkmaz:** Uygulama sunucusu HSM'e *"şifrelenmiş PIN bloğunu doğrula"* veya *"CVV hesapla"* komutunu gönderir; HSM işlemi kendi donanım işlemcisinde yapıp yalnızca `OK / FAIL` döner.

### Anahtar Hiyerarşisi (Key Hierarchy)
* **LMK (Local Master Key):** HSM'in içinde yaşar, asla dışarı çıkmaz.
* **ZMK (Zone Master Key):** İki kurum (ör. Banka ↔ BKM) arasında anahtar paylaşımı için kullanılır.
* **ZPK / PVK / CVK:** Çalışma anahtarları (PIN şifreleme, PIN doğrulama, CVV üretme). Veritabanında yalnızca LMK ile şifrelenmiş (encrypted under LMK) halde saklanır.

---

## 2. PIN Blokları ve Uçtan Uca Şifreleme (P2PE)

ATM veya POS'ta girilen 4 haneli PIN kodu banka sunucularının belleğinde **asla açık metin (clear-text)** olarak görülmez:
1. PIN, POS/ATM içindeki güvenli PED (PIN Entry Device) donanımında **ISO 9564 Format 0 / Format 4 (AES)** standardıyla kart numarasıyla (PAN) XOR'lanarak **PIN Block** haline getirilir.
2. Acquirer (POS bankası) bu PIN bloğunu **açmadan**, kendi HSM'i içinde Acquirer anahtarından BKM/Visa anahtarına çevirir (**PIN Translation**).
3. Issuer (Kart bankası) HSM'i PIN bloğunu doğrudan kartın PVV (PIN Verification Value) değeriyle karşılaştırıp doğrular.

---

## 3. PCI-DSS v4.0 (Payment Card Industry Data Security Standard)

Kart verisi işleyen, saklayan veya ileten her sistem **PCI-DSS v4.0** kurallarına tabidir:

| Veri Türü | Saklanabilir mi? | Şartlar |
| :--- | :---: | :--- |
| **PAN (Kart Numarası)** | Evet (Gerekliyse) | Güçlü şifreleme (AES-256) veya Tokenization; loglarda/ekranda maskeli (`4543 60** **** 1234`) |
| **CVV2 / CVC2 (Güvenlik Kodu)** | **ASLA!** | Provizyon sonrası bellekte dahi tutulamaz; şifreli olsa bile diskte saklanması kesin yasaktır! |
| **PIN / PIN Block** | **ASLA!** | Provizyon sonrası saklanamaz |
| **Manyetik Şerit / Track Verisi** | **ASLA!** | Provizyon sonrası saklanamaz |

### Tokenization ve CDE (Cardholder Data Environment) Daraltma
Modern bankalar ve fintech'ler tüm mikroservislerini PCI-DSS denetimine sokmak yerine **Card Vault (Kart Kasası)** mimarisi kurar:
* Gerçek PAN yalnızca sıkı izole edilmiş, ağ segmentasyonlu küçük bir **CDE / Vault** servisinde tutulur.
* Diğer tüm servisler (sipariş, bildirim, analitik, AI ajanları) yalnızca anlamsız bir **`card_token`** (`tok_live_9f8a2c...`) ile çalışır.
