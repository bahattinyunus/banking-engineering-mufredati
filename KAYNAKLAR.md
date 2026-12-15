# 📚 Banka Mühendisliği Müfredatı — Kaynakça ve Standartlar

Bu müfredatı derinleştirmek için birincil mühendislik kitapları, resmi uluslararası standartlar ve Türkiye finans regülasyon belgeleri aşağıda gruplanmıştır.

---

## 1. Temel Sistem ve Dağıtık Mühendislik Kitapları
* **Martin Kleppmann** — *Designing Data-Intensive Applications (DDIA)*: İzolasyon seviyeleri, Write Skew, Event Sourcing, Outbox ve dağıtık tutarlılık için başucu kaynağı.
* **Alex Petrov** — *Database Internals*: WAL, B-Tree, MVCC ve dağıtık depolama motorları.
* **Martin Fowler** — *Patterns of Enterprise Application Architecture*: Money Pattern, Penny Allocation ve kurumsal entegrasyon desenleri.
* **Gregor Hohpe & Bobby Woolf** — *Enterprise Integration Patterns*: Mesajlaşma, Idempotent Receiver ve Dead Letter Channel.

## 2. Ödeme Rayları ve Protokol Standartları
* **ISO 8583 (1987 / 1993 / 2003):** Financial transaction card originated messages (MTI, Bitmap, Data Elements).
* **ISO 20022:** Universal financial industry message scheme (`pacs.008`, `pacs.002`, `pacs.028`, `camt.053`, `pain.001`).
* **OpenID Foundation — FAPI 2.0 Security Profile:** Açık bankacılık için mTLS, PAR ve Certificate-Bound Access Tokens.
* **TCMB FAST & BKM ÖHVPS Teknik Dokümantasyonu:** Türkiye anlık ödeme ve Açık Bankacılık (GEÇİT) standartları.

## 3. Güvenlik, Kriptografi ve Regülasyon
* **PCI Security Standards Council:** *PCI-DSS v4.0* (Kart verisi güvenliği, CDE segmentasyonu, Tokenization).
* **NIST Post-Quantum Cryptography Standards:**
  * **FIPS 203:** ML-KEM (Key Encapsulation Mechanism)
  * **FIPS 204:** ML-DSA (Digital Signature Algorithm)
  * **FIPS 205:** SLH-DSA (Stateless Hash-Based Digital Signature)
* **BDDK:** *Bankaların Bilgi Sistemleri ve Elektronik Bankacılık Hizmetleri Hakkında Yönetmelik (BSEBY)*.
* **MASAK & KVKK:** 5549 sayılı Suç Gelirlerinin Aklanmasının Önlenmesi Kanunu ve 6698 sayılı Kişisel Verilerin Korunması Kanunu.

## 4. Post-AI, Policy-as-Code ve Açıklanabilir Yapay Zeka
* **Open Policy Agent (OPA / Rego):** Deterministik Policy-as-Code kural motorları.
* **Model Context Protocol (MCP):** AI ajanlarının kurumsal araçlara en az yetkiyle (least privilege) bağlanma standardı.
* **EU AI Act (High-Risk AI — Credit Scoring & Financial Services) & Federal Reserve SR 11-7:** Model Risk Yönetimi (MRM) ve açıklanabilirlik çerçeveleri.
* **OpenTelemetry:** Bankacılık mikroservisleri ve AI ajan kararları için uçtan uca dağıtık izleme (Distributed Tracing).
