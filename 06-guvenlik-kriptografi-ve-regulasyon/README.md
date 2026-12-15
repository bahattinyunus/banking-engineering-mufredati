# Modül 06: Güvenlik, Kriptografi, HSM ve Regülasyon Mimarisi (PACB-601)

> **Hafta:** 11 – 12 · **Tahmini Süre:** 10–12 Saat · **Ön Koşul:** Modül 04–05

---

## 🎯 Öğrenme Kazanımları
Bu modülü tamamlayan öğrenci:
1. Ödeme **HSM** anahtar hiyerarşisini (`LMK`, `ZMK`, `ZPK`, `PVK`, `CVK`) ve PIN bloğunun uçtan uca açık metne düşmeden nasıl doğrulandığını açıklar.
2. **PCI-DSS v4.0** kapsamında hangi kart verilerinin asla saklanamayacağını (`CVV2`, `PIN`, Track) bilir ve **Card Vault / Tokenization** ile CDE kapsamını daraltır.
3. **BDDK (BSEBY)**, **TCMB**, **MASAK** ve **KVKK** kurallarını sistem mimarisine dönüştürür (Veri Yerliliği, SoD, RPO=0/RTO<15dk, PII AI Privacy Gateway).
4. **Harvest Now, Decrypt Later** tehdidine karşı NIST PQC standartlarını (**ML-KEM / FIPS 203**, **ML-DSA / FIPS 204**), hibrit TLS geçişini ve **Kripto-Çeviklik (Crypto-Agility)** tasarımını uygular.

---

## 📚 Ders Akışı
1. [HSM ve PCI-DSS Güvenlik Mimarisi](./hsm-ve-pci-dss.md)
2. [Regülasyon Mimarisi: BDDK, TCMB, MASAK ve KVKK](./regulasyon-mimarisi.md)
3. [Kuantum Sonrası Kriptografi (PQC)](./kuantum-sonrasi-kriptografi-pqc.md)

---

## 🔬 Gerçek Dünya Vaka Analizi: Loglara Sızan PAN ve CVV2 İhlali
Bir ödeme geçidi hata yakalama (exception handler) katmanında ham HTTP JSON gövdesini doğrudan Elasticsearch/ELK loglarına yazar. Denetimde milyonlarca açık kart numarası (PAN) ve CVV2'nin log kümesinde bulunduğu ortaya çıkar; banka ağır PCI-DSS ve KVKK cezası alır.
* **Kural:** Uygulama loglarında otomatik PAN/TCKN/IBAN maskeleme (structured redaction) ve CI/CD'de secret/PII taraması zorunludur.

---

## 🛠️ Modül Ödevi (Uyum & Kriptografi Tasarımı)
1. **BDDK + AI Veri Yerliliği Tasarımı:** Müşterinin harcama analizini yapan bir yapay zeka asistanının KVKK ve BDDK veri yerliliği kurallarını ihlal etmeden nasıl çalışacağını gösteren bir mimari diyagram (On-Premise LLM veya PII Tokenization Gateway) hazırlayın.
2. **CBOM (Cryptographic Bill of Materials):** Bir dijital bankanın tüm dış ve iç arayüzleri için (Mobil ↔ API GW, API GW ↔ Core, Banka ↔ BKM/FAST, DB TDE, Audit Hash) mevcut algoritmaları ve PQC hedef algoritmalarını tablo haline getirin.

---

## ❓ Kendini Sına & Mülakat Soruları
1. `CVV2` değerini AES-256 ile şifreleyip veritabanında saklamak PCI-DSS'e uygun mudur? Neden?
2. BDDK yönetmeliğindeki **Görevler Ayrılığı (SoD)** ilkesi bir yazılım geliştiricinin CI/CD ve canlı veritabanı erişimini nasıl sınırlar?
3. ML-DSA (Dilithium) imzalarının ECDSA'ya göre ~40 kat daha büyük olması bankacılık API'lerinde (JWT, mTLS, ISO mesajları) hangi mühendislik sorunlarını doğurur?
