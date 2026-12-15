# 🏛️ Banka Mühendisliği Sistem Tasarımı Vakaları ve ADR Rehberi

Bu belge, müfredatın **Hafta 15–16 Mimari Savunma** aşaması ve kıdemli (Senior / Staff) banka mühendisliği sistem tasarımı mülakatları için hazırlanmış 4 gerçekçi vaka senaryosunu ve standart **ADR (Architecture Decision Record)** şablonunu içerir.

---

## Vaka 1: 7/24 TCMB FAST Ödeme Motoru Tasarımı (10.000 TPS)
**Gereksinimler:**
* Saniyede 10.000 anlık transfer, uçtan uca `p99 < 800 ms`
* RPO = `0`, RTO < `5 dakika`
* Ağ kopmalarında sıfır çift çekim ve `PENDING_UNKNOWN` durumlarının otomatik `pacs.028` sorgulaması
* Tüm transferlerden `4,50 TL` komisyon kesintisi (Sıcak Hesap darboğazı olmadan)

**Beklenen Mimari Bileşenler:**
* API Gateway (mTLS, rate limit, `Idempotency-Key` zorunluluğu)
* Çekirdek Defter: Kanonik kilit sıralamalı `int64` çift taraflı muhasebe + `GL_FAST_FEE` için 32/64-shard sıcak hesap dağılımı
* Transactional Outbox + Kafka + Idempotent Consumer
* TCMB FAST Bağlayıcısı: Bloke (`HOLD`) → `pacs.008` → `ACCP` (Kesinleştir) / `RJCT` (Çöz) / Timeout (`pacs.028` durum makinesi)

---

## Vaka 2: Büyük Bir E-Ticaret Kampanyasında Kart Provizyon Switch'i
**Gereksinimler:**
* "Efsane Cuma" akşamı dakikada 300.000 ISO 8583 `0100` provizyon isteği
* PIN/CVV doğrulaması HSM kümesi üzerinden, PAN asla loglara düşmeden
* Acquirer 5 saniyede yanıt alamazsa gelen `0420` Auto-Reversal mesajlarının idempotent işlenmesi

**Beklenen Mimari Bileşenler:**
* TCP bağlantı havuzlu stateless Switch pod'ları
* HSM yük dengeleyici ve aktif-aktif yedeklilik
* Tokenization / Card Vault ile PCI-DSS CDE izolasyonu
* Gerçek zamanlı Kafka akışı üzerinde milisaniyelik Fraud hız (velocity) kontrolü

---

## Vaka 3: Kurumsal Hazine İçin Otonom AI Ajanı (Post-AI Treasury)
**Gereksinimler:**
* Bir şirketin AI hazine ajanı, vadesi gelen tedarikçi faturalarını otomatik ödeyip fazla nakdi gecelik repoya aktarıyor.
* Dolaylı prompt enjeksiyonuyla saldırgan bir PDF fatura üzerinden para kaçırmaya çalışıyor.
* BDDK ve şirket iç denetimi, her kararın neden onaylandığını veya reddedildiğini 5 yıl boyunca kanıtlamalı.

**Beklenen Mimari Bileşenler:**
* KYA (Know Your Agent) vekâlet kaydı + HMAC/mTLS imzalama + Nonce replay koruması
* Deterministik OPA/Rego Guardrail (Allowlist, tek işlem / günlük bütçe, enjeksiyon filtresi, yeni alıcıda CFO biyometrik Step-Up onayı)
* SHA-256 hash-zincirli değiştirilemez denetim izi + OpenTelemetry `trace_id` korelasyonu

---

## Vaka 4: 30 Yıllık Monolitik Çekirdekten Sıfır Kesintiyle Göç
**Gereksinimler:**
* Oracle PL/SQL çekirdeğinde 12 milyon müşteri hesabı var; gece batch penceresi 3 saat sürüyor.
* Yeni dijital cüzdan ve FAST trafiği kesintisiz 7/24 çalışmak zorunda.

**Beklenen Mimari Bileşenler:**
* Aşama 1: Debezium CDC + Kafka ile okuma yükünü (bakiye/ekstre) CQRS okuma katmanına alma (Offloading)
* Aşama 2: Strangler Fig ile yeni ürünleri yeni çift taraflı defter mikroservisinde açma
* Aşama 3: Shadow Traffic + Parallel Run + otomatik 3-Way Reconciliation ile eski hesapları kademeli taşıma

---

## 📝 Standart ADR (Architecture Decision Record) Şablonu

Bitirme projesinde her kritik mimari karar için aşağıdaki formatı kullanın:

```markdown
# ADR-001: [Karar Başlığı — ör. Çekirdek Defterde int64 Minor Units Kullanımı]

- **Tarih:** YYYY-AA-GG
- **Durum:** Önerildi / Kabul Edildi / Geçersiz Kılındı
- **İlgili Modül:** Modül 02

## Bağlam (Context)
Hangi teknik veya regülatif problemi çözüyoruz?

## Karar (Decision)
Seçilen mimari yaklaşım nedir?

## Değerlendirilen Alternatifler
1. Alternatif A — Artıları / Eksileri
2. Alternatif B — Artıları / Eksileri

## Sonuçlar ve Ödünleşimler (Consequences)
Bu kararın performans, tutarlılık, regülasyon ve bakım maliyeti üzerindeki etkileri nelerdir?
```
