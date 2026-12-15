# 🎓 Banka Mühendisliği Müfredatı (Post-AI Core Banking Curriculum)

> **Program Kodu:** `PACB-101..801` · **Süre:** 16 Hafta (Modüler / Kendi Hızında) · **Seviye:** Orta → İleri (Mid → Staff Banking Systems Engineer)

Bu müfredat, bir yazılım geliştiriciyi yalnızca CRUD API yazan bir uygulayıcı olmaktan çıkarıp; **yüksek tutarlılıklı, denetlenebilir, regülasyona uyumlu, 7/24 kesintisiz çalışan ve yapay zeka ajanlarına karşı deterministik olarak korunan çekirdek bankacılık sistemleri tasarlayabilen bir Banka Mühendisi** olarak yetiştirmek için tasarlanmıştır.

---

## 🎯 1. Program Çıktıları (Learning Outcomes)

Bu müfredatı başarıyla tamamlayan bir mühendis aşağıdaki yetkinlikleri **çalışan kod ve mimari tasarımla** kanıtlayabilir:

1. **Tarihsel ve Mimari Okuryazarlık:** Mainframe/COBOL, Oracle PL/SQL, ESB/SOA ve Kafka tabanlı modern çekirdek bankacılık sistemlerinin neden o şekilde tasarlandığını analiz eder; sıfır kesintiyle (Strangler Fig / CDC) modernizasyon planı çıkarır.
2. **Finansal Matematik ve Çift Taraflı Muhasebe:** Kayan nokta (`float`) kullanmadan `int64` / `BigDecimal` ile kuruş hassasiyetinde, değiştirilemez (immutable) ve sıfır toplamlı (`SUM = 0`) çift taraflı muhasebe motoru yazar.
3. **Eşzamanlılık ve Veri Tutarlılığı:** `READ COMMITTED`, `REPEATABLE READ`, `SERIALIZABLE` izolasyon seviyelerinde Lost Update ve Write Skew anomalilerini tespit eder; kanonik kilit sıralaması ve sıcak hesap (Hot Account) çözümleriyle saniyede binlerce eşzamanlı işlemi deadlock olmadan yönetir.
4. **Ödeme Rayları ve Protokol Mühendisliği:** Ham TCP üzerinde ISO 8583 (`0100`/`0110`/`0400`) kart mesajlarını bit düzeyinde ayrıştırır; ISO 20022 (`pacs.008`/`pacs.002`) ve TCMB FAST akışlarında belirsiz durum (`PENDING_UNKNOWN`) yönetimini kurgular.
5. **Dağıtık Dayanıklılık:** Ağ kopmaları altında sıfır çift çekim garantili **Idempotency** geçidi, **Transactional Outbox**, **SAGA** telafi akışları ve **Event Sourcing / CQRS** projeksiyonları inşa eder.
6. **Güvenlik, Kriptografi ve Regülasyon:** HSM anahtar hiyerarşisini, PCI-DSS v4.0 kapsam daraltmayı (Tokenization), BDDK/TCMB/MASAK/KVKK mimari kısıtlarını ve Kuantum Sonrası Kriptografi (PQC — ML-KEM / ML-DSA) geçişini uygular.
7. **Post-AI ve Otonom Bankacılık:** Müşteri adına işlem yapan AI ajanları için **KYA (Know Your Agent)** vekâlet protokolü, **Deterministik Guardrails (Policy-as-Code)**, prompt injection savunması ve regülatöre kanıtlanabilir **XAI** denetim izi tasarlar.

---

## 📋 2. Ön Koşullar (Prerequisites)

* En az bir sistem/backend dilinde (Go, Java, C#, Rust veya Python) orta seviye programlama deneyimi
* Temel SQL (`SELECT`, `JOIN`, `INDEX`, `TRANSACTION`) ve HTTP/TCP ağ bilgisi
* Git, terminal kullanımı ve temel veri yapıları bilgisi

---

## 🗓️ 3. 16 Haftalık Müfredat Planı (Syllabus)

### Faz I — Bankacılık Temelleri ve Finansal Matematik (Hafta 1–4)

| Hafta | Modül | Ders Konuları | Uygulama / Ödev |
| :---: | :--- | :--- | :--- |
| **1** | **Modül 01** | [Mainframe, COBOL ve Batch Çağı](./01-tarihsel-evrim-ve-miras/1950-1980-mainframe-ve-cobol.md) · [İlişkisel VT, PL/SQL ve SOA](./01-tarihsel-evrim-ve-miras/1980-2010-iliskisel-veritabani-ve-soa.md) | [Modül 01 Rehberi](./01-tarihsel-evrim-ve-miras/README.md) — Monolit → Strangler Fig göç diyagramı |
| **2** | **Modül 01** | [Mikroservisler, Kafka ve Açık Bankacılık (PSD2/ÖHVPS)](./01-tarihsel-evrim-ve-miras/2010-2025-mikroservis-ve-acik-bankacilik.md) | FAPI 2.0 (mTLS + PAR + JWS) akış analizi |
| **3** | **Modül 02** | [Çift Taraflı Muhasebe (Ledger)](./02-degismeyen-finansal-matematik/cift-tarafli-muhasebe-ledger.md) · [Para ve Hassasiyet Matematiği](./02-degismeyen-finansal-matematik/para-ve-hassasiyet-matematigi.md) | [Modül 02 Rehberi](./02-degismeyen-finansal-matematik/README.md) — Çok para birimli FX defter şeması |
| **4** | **Modül 02** | [Mutabakat (3-Way Reconciliation), Ters Kayıt ve Denetim İzi](./02-degismeyen-finansal-matematik/mutabakat-ve-denetim-izi.md) | Hash-zincirli audit doğrulama & ters kayıt tasarımı |

### Faz II — Eşzamanlılık, Ödeme Rayları ve Dağıtık Dayanıklılık (Hafta 5–10)

| Hafta | Modül | Ders Konuları | Uygulama / Ödev |
| :---: | :--- | :--- | :--- |
| **5** | **Modül 03** | [ACID ve İzolasyon Seviyeleri](./03-veri-tutarliligi-ve-es-zamanlilik/acid-ve-izolasyon-seviyeleri.md) · [Kilitleme Stratejileri](./03-veri-tutarliligi-ve-es-zamanlilik/kilitleme-stratejileri.md) | [Modül 03 Rehberi](./03-veri-tutarliligi-ve-es-zamanlilik/README.md) — Lost Update & Write Skew analizi |
| **6** | **Modül 03 + Lab 01** | [Sıcak Hesap Problemi](./03-veri-tutarliligi-ve-es-zamanlilik/sicak-hesap-problemi.md) | **Lab 01:** [`01-high-concurrency-ledger`](./08-laboratuvar-ve-referans-kodlar/01-high-concurrency-ledger/) (5.000 eşzamanlı çekim testi) |
| **7** | **Modül 04 + Lab 03** | [ISO 8583 Kartlı Sistemler](./04-odeme-raylari-ve-protokoller/iso-8583-kartli-sistemler.md) | **Lab 03:** [`03-iso8583-tcp-simulator`](./08-laboratuvar-ve-referans-kodlar/03-iso8583-tcp-simulator/) (Ham TCP `0100→0110` Switch) |
| **8** | **Modül 04** | [ISO 20022 ve SWIFT](./04-odeme-raylari-ve-protokoller/iso-20022-ve-swift.md) · [Anlık Ödeme Sistemleri (TCMB FAST)](./04-odeme-raylari-ve-protokoller/anlik-odeme-sistemleri-fast.md) | [Modül 04 Rehberi](./04-odeme-raylari-ve-protokoller/README.md) — FAST Timeout (`pacs.028`) durum makinesi |
| **9** | **Modül 05 + Lab 02** | [Idempotency Mimarisi](./05-dagitik-mimari-ve-dayaniklilik/idempotency-mimarisi.md) · [SAGA ve Transactional Outbox](./05-dagitik-mimari-ve-dayaniklilik/saga-ve-transactional-outbox.md) | **Lab 02:** [`02-idempotent-payment-gateway`](./08-laboratuvar-ve-referans-kodlar/02-idempotent-payment-gateway/) |
| **10** | **Modül 05** | [Event Sourcing ve CQRS](./05-dagitik-mimari-ve-dayaniklilik/event-sourcing-ve-cqrs.md) | [Modül 05 Rehberi](./05-dagitik-mimari-ve-dayaniklilik/README.md) — Read-Your-Own-Writes & Snapshot tasarımı |

### Faz III — Güvenlik, Regülasyon ve Post-AI Otonom Bankacılık (Hafta 11–14)

| Hafta | Modül | Ders Konuları | Uygulama / Ödev |
| :---: | :--- | :--- | :--- |
| **11** | **Modül 06** | [HSM ve PCI-DSS v4.0](./06-guvenlik-kriptografi-ve-regulasyon/hsm-ve-pci-dss.md) · [Regülasyon Mimarisi (BDDK/TCMB/MASAK/KVKK)](./06-guvenlik-kriptografi-ve-regulasyon/regulasyon-mimarisi.md) | [Modül 06 Rehberi](./06-guvenlik-kriptografi-ve-regulasyon/README.md) — CDE daraltma ve veri yerliliği denetimi |
| **12** | **Modül 06** | [Kuantum Sonrası Kriptografi (PQC)](./06-guvenlik-kriptografi-ve-regulasyon/kuantum-sonrasi-kriptografi-pqc.md) | CBOM (Cryptographic Bill of Materials) ve hibrit TLS/imza planı |
| **13** | **Modül 07 + Lab 04** | [Ajan Çağı ve KYA](./07-post-ai-ve-otonom-bankacilik/ajan-cagi-ve-kya.md) · [Deterministik Guardrails](./07-post-ai-ve-otonom-bankacilik/deterministik-guardrails.md) | **Lab 04:** [`04-agentic-payment-guardrail`](./08-laboratuvar-ve-referans-kodlar/04-agentic-payment-guardrail/) |
| **14** | **Modül 07** | [Açıklanabilir Yapay Zeka (XAI) ve Model Risk Yönetimi](./07-post-ai-ve-otonom-bankacilik/aciklanabilir-yapay-zeka-xai.md) | [Modül 07 Rehberi](./07-post-ai-ve-otonom-bankacilik/README.md) — BDDK uyumlu AI karar denetim şeması |

### Faz IV — Bitirme Projesi ve Mimari Değerlendirme (Hafta 15–16)

| Hafta | Aktivite | Teslimat |
| :---: | :--- | :--- |
| **15** | **Bitirme Projesi (Capstone)** — Entegrasyon | 4 laboratuvarı tek bir uçtan uca "Post-AI Mini Çekirdek Banka" akışında birleştirme |
| **16** | **Kaotik Test, Mutabakat ve Mimari Savunma** | Stres testi raporu, sıfır-toplam kanıtı, ADR (Architecture Decision Records) sunumu |

---

## 🏆 4. Yetkinlik Seviye Matrisi (Competency Matrix)

| Yetkinlik Alanı | Junior Banka Mühendisi | Mid-Level Banka Mühendisi | Senior / Staff Banka Mühendisi |
| :--- | :--- | :--- | :--- |
| **Muhasebe & Veri** | `float` kullanmaz, temel çift taraflı kayıt yazar | Çok ayaklı komisyon, FX ve ters kayıt tasarlar | Sıcak hesap sharding, 3-way mutabakat ve self-healing defter kurar |
| **Eşzamanlılık** | `TRANSACTION` ve `FOR UPDATE` bilir | Deadlock önler, `SERIALIZABLE` retry yazar | Saniyede 10.000+ TPS altında kilit çekişmesi ve RPO=0 mimarisi tasarlar |
| **Ödeme Sistemleri** | API üzerinden FAST/kart çağrısı yapar | ISO 8583/20022 ayrıştırır, timeout/reversal yönetir | Ödeme switch'i, likidite yönetimi ve aktif-aktif DR kurgular |
| **Güvenlik & Uyum** | PAN maskeler, secret'ları koda gömmez | mTLS, FAPI, Outbox, PCI-DSS CDE sınırlarını uygular | HSM hiyerarşisi, BDDK/MASAK denetim mimarisi ve PQC geçişini yönetir |
| **Post-AI Bankacılık** | LLM araçlarını temel seviyede bağlar | Ajan çıktılarını kural motoruyla (Guardrail) doğrular | KYA vekâlet protokolü, XAI denetlenebilirlik ve sıfır güven ajan mimarisi kurar |

---

## 🎓 5. Bitirme Projesi (Capstone): "AegisBank — Post-AI Mini Çekirdek"

Müfredatı tamamlamak için geliştiricinin aşağıdaki 5 gereksinimi sağlayan uçtan uca bir sistem kurması beklenir:

1. **Çekirdek Defter:** Lab 01 motoru üzerinde en az 2 para birimi (`TRY`, `USD`), komisyon geliri GL hesabı ve `GL_FEE_INCOME` için 16-shard sıcak hesap dağılımı.
2. **Idempotent Ödeme Geçidi:** Lab 02 HTTP API'si üzerinden gelen tüm transferlerin Lab 01 defterine bağlanması ve Outbox olaylarının tüketiciye en az bir kez (idempotent consumer ile tam bir kez etki) ulaşması.
3. **Kart Switch Entegrasyonu:** Lab 03 ISO 8583 TCP sunucusunun gelen `0100` provizyonlarını Lab 01'de bloke (`HOLD`) olarak açıp `0400` reversal ile geri alması.
4. **AI Ajan Guardrail Katmanı:** Lab 04 politika motorunun yalnızca `ALLOW` verdiği talimatları Lab 02 ödeme geçidine iletmesi; `REQUIRE_HUMAN_APPROVAL` kararlarını ayrı bir onay kuyruğunda bekletmesi.
5. **Kanıt Paketi:**
   * `go test -race ./...` %100 yeşil
   * 5.000 eşzamanlı istek sonrası `VerifyInvariants() == nil`
   * `VerifyAuditChain() == nil`
   * En az 3 adet **ADR (Architecture Decision Record)** belgesi

---

## 📊 6. Değerlendirme Rubriği (100 Puan)

| Kriter | Ağırlık | Başarı Ölçütü |
| :--- | :---: | :--- |
| **Finansal Doğruluk (Zero-Sum & Precision)** | %30 | Sıfır `float` kullanımı, tüm senaryolarda `SUM(entries) == 0`, negatif bakiye koruması |
| **Eşzamanlılık ve Dayanıklılık** | %25 | `-race` temiz, deadlock yok, ağ kopmasında sıfır çift çekim |
| **Protokol ve Güvenlik Uyumu** | %20 | Geçerli ISO 8583/20022 ayrıştırma, KYA imza/replay/injection koruması |
| **Denetlenebilirlik ve Gözlemlenebilirlik** | %15 | Hash-zincirli audit trail, ters kayıt (reversal), anlamlı XAI reason code'ları |
| **Mimari Dokümantasyon (ADR)** | %10 | Trade-off analizi, net Mermaid diyagramları ve tekrarlanabilir testler |
