# Kuantum Sonrası Kriptografi (Post-Quantum Cryptography — PQC)

> *"Kuantum bilgisayarların RSA-2048'i kırmasını beklerseniz çok geç kalmış olursunuz: saldırganlar bugün şifreli banka trafiğinizi kaydedip yarın çözmek için bekliyor (**Harvest Now, Decrypt Later**)."*

---

## 1. Kuantum Tehdidi Neyi Kırar, Neyi Kıramaz?

Büyük ölçekli, hata toleranslı bir kuantum bilgisayar (CRQC) iki temel algoritma sayesinde mevcut kriptografiyi etkiler:

| Mevcut Algoritma | Kullanım Yeri | Kuantum Etkisi | Çözüm |
| :--- | :--- | :--- | :--- |
| **RSA-2048 / 4096** | TLS anahtar değişimi, X.509 sertifikaları, SWIFT imzaları | **KIRILIR** (Shor Algoritması) | **ML-KEM (Kyber)** / **ML-DSA (Dilithium)** |
| **ECC / ECDSA / ECDH** | mTLS, Açık Bankacılık JWS, FAPI, Mobil Bankacılık | **KIRILIR** (Shor Algoritması) | **ML-KEM** / **ML-DSA** |
| **AES-128** | Veritabanı ve ağ şifreleme | Güvenlik yarıya iner (Grover) | **AES-256** (Kuantum dirençli) |
| **SHA-256** | Hash zincirleri, Denetim İzi | Yeterli direnç (veya SHA-384/512) | **SHA-384 / SHA-512 / SHA3** |

---

## 2. NIST PQC Standartları (2024+ Kesinleşmiş Aile)

NIST tarafından standartlaştırılan ve bankacılık altyapılarının geçiş yaptığı temel algoritmalar:

1. **FIPS 203 — ML-KEM (Eski adı: CRYSTALS-Kyber):** Kafes tabanlı (Lattice-based) Anahtar Kapsülleme Mekanizması (TLS 1.3 anahtar değişimi için).
2. **FIPS 204 — ML-DSA (Eski adı: CRYSTALS-Dilithium):** Kafes tabanlı Dijital İmza (X.509 sertifikaları, API imzalama, yazılım imzalama).
3. **FIPS 205 — SLH-DSA (Eski adı: SPHINCS+):** Hash tabanlı durumsuz dijital imza (yedek/uzun ömürlü kök sertifikalar için).

---

## 3. Hibrit Mod (Hybrid PQC) ve Kripto-Çeviklik (Crypto-Agility)

Bankalar mevcut klasik kriptografiyi bir gecede kapatıp yalnızca PQC'ye geçmez; çünkü yeni algoritmalarda beklenmedik matematiksel zafiyetler çıkabilir. Endüstri standardı **Hibrit Mod**dur:

```text
TLS 1.3 Hybrid Key Exchange = X25519 (Klasik) + ML-KEM-768 (PQC)
```

Böylece iki algoritmadan biri kırılsa bile oturum güvende kalır.

### Kripto-Çeviklik (Crypto-Agility) Mühendislik Prensipleri
1. **Algoritmayı Koda Gömme (No Hardcoded Crypto):** İmzalama ve şifreleme çağrıları soyut bir `CryptoProvider` arayüzü ve sürüm etiketi (`alg_id: "ed25519+ml-dsa-65"`) üzerinden yapılmalıdır.
2. **Kriptografik Envanter (CBOM — Cryptographic Bill of Materials):** Bankadaki tüm HSM'ler, mTLS sertifikaları, JWT imzalayıcılar, veritabanı TDE anahtarları ve SWIFT/BKM hatlarının envanteri çıkarılmalıdır.
3. **Boyut Artışına Hazırlık:** ML-DSA imzaları (~2.4 KB) ve ML-KEM açık anahtarları (~1.2 KB), ECDSA'dan (~64 byte) çok daha büyüktür. **TCP/UDP paket parçalanması, HTTP başlık boyut limitleri (JWT/JWS) ve HSM bellek kapasiteleri** şimdiden test edilmelidir.
