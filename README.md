> *“İnsan bu dünyaya ilim ve dua vasıtasıyla tekemmül etmek için gelmiştir.”*  
> — **Bediüzzaman Said Nursî**

﻿# 🏦 banking-engineering-mufredati — Banka Mühendisliği Müfredatı

> **Bankacılıkta kod eskir, diller değişir, sunucular sanallaşır; ancak 1494'te Luca Pacioli'nin formüle ettiği çift taraflı muhasebe matematiği, veri tutarlılığı kanunları ve kriptografik güven asla değişmez.**

Bu depo; sıfırdan **Senior / Staff Banka Mühendisi** seviyesine uzanan **16 haftalık kapsamlı bir Banka Mühendisliği Müfredatı** ve çalışan **Go referans laboratuvarları** içerir. Amacı belirli bir framework ezberletmek değil; **bankacılık mühendisliğinin 70 yıllık tarihinden gelen birikimi, bugünün yüksek eşzamanlı dağıtık sistem gerçeklerini ve yarının otonom (Post-AI) finans mimarisini** disiplinli bir eğitim programı halinde sunmaktır.

👉 **Tam 16 Haftalık Ders Programı, Yetkinlik Matrisi, Bitirme Projesi ve Değerlendirme Rubriği için:** **[📘 `MUFREDAT.md`](./MUFREDAT.md)**
👉 **Sistem Tasarımı Vakaları & ADR Şablonu:** **[🏛️ `SISTEM-TASARIMI-VAKALARI.md`](./SISTEM-TASARIMI-VAKALARI.md)** · **Kaynakça & Standartlar:** **[📚 `KAYNAKLAR.md`](./KAYNAKLAR.md)**

---

## 🎓 Müfredat Yapısı (8 Modül · 21 Ders · 4 Uygulamalı Laboratuvar)

| Modül | Hafta | Konu Alanı | Modül Rehberi & Dersler |
| :---: | :---: | :--- | :--- |
| **01** | 1–2 | **Tarihsel Evrim ve Miras** | [📘 Modül Rehberi](./01-tarihsel-evrim-ve-miras/README.md) · [Mainframe & COBOL](./01-tarihsel-evrim-ve-miras/1950-1980-mainframe-ve-cobol.md) · [İlişkisel VT & SOA](./01-tarihsel-evrim-ve-miras/1980-2010-iliskisel-veritabani-ve-soa.md) · [Mikroservis & Açık Bankacılık](./01-tarihsel-evrim-ve-miras/2010-2025-mikroservis-ve-acik-bankacilik.md) |
| **02** | 3–4 | **Değişmeyen Finansal Matematik** | [📘 Modül Rehberi](./02-degismeyen-finansal-matematik/README.md) · [Çift Taraflı Muhasebe](./02-degismeyen-finansal-matematik/cift-tarafli-muhasebe-ledger.md) · [Para & Hassasiyet](./02-degismeyen-finansal-matematik/para-ve-hassasiyet-matematigi.md) · [Mutabakat & Denetim İzi](./02-degismeyen-finansal-matematik/mutabakat-ve-denetim-izi.md) |
| **03** | 5–6 | **Veri Tutarlılığı ve Eşzamanlılık** | [📘 Modül Rehberi](./03-veri-tutarliligi-ve-es-zamanlilik/README.md) · [ACID & İzolasyon](./03-veri-tutarliligi-ve-es-zamanlilik/acid-ve-izolasyon-seviyeleri.md) · [Kilitleme Stratejileri](./03-veri-tutarliligi-ve-es-zamanlilik/kilitleme-stratejileri.md) · [Sıcak Hesap Problemi](./03-veri-tutarliligi-ve-es-zamanlilik/sicak-hesap-problemi.md) |
| **04** | 7–8 | **Ödeme Rayları ve Protokoller** | [📘 Modül Rehberi](./04-odeme-raylari-ve-protokoller/README.md) · [ISO 8583 Kartlı Sistemler](./04-odeme-raylari-ve-protokoller/iso-8583-kartli-sistemler.md) · [ISO 20022 & SWIFT](./04-odeme-raylari-ve-protokoller/iso-20022-ve-swift.md) · [Anlık Ödeme (FAST)](./04-odeme-raylari-ve-protokoller/anlik-odeme-sistemleri-fast.md) |
| **05** | 9–10 | **Dağıtık Mimari ve Dayanıklılık** | [📘 Modül Rehberi](./05-dagitik-mimari-ve-dayaniklilik/README.md) · [Idempotency Mimarisi](./05-dagitik-mimari-ve-dayaniklilik/idempotency-mimarisi.md) · [SAGA & Outbox](./05-dagitik-mimari-ve-dayaniklilik/saga-ve-transactional-outbox.md) · [Event Sourcing & CQRS](./05-dagitik-mimari-ve-dayaniklilik/event-sourcing-ve-cqrs.md) |
| **06** | 11–12 | **Güvenlik, Kriptografi ve Regülasyon** | [📘 Modül Rehberi](./06-guvenlik-kriptografi-ve-regulasyon/README.md) · [HSM & PCI-DSS](./06-guvenlik-kriptografi-ve-regulasyon/hsm-ve-pci-dss.md) · [BDDK/TCMB/KVKK](./06-guvenlik-kriptografi-ve-regulasyon/regulasyon-mimarisi.md) · [Kuantum Sonrası Kriptografi (PQC)](./06-guvenlik-kriptografi-ve-regulasyon/kuantum-sonrasi-kriptografi-pqc.md) |
| **07** | 13–14 | **Post-AI ve Otonom Bankacılık** | [📘 Modül Rehberi](./07-post-ai-ve-otonom-bankacilik/README.md) · [Ajan Çağı & KYA](./07-post-ai-ve-otonom-bankacilik/ajan-cagi-ve-kya.md) · [Deterministik Guardrails](./07-post-ai-ve-otonom-bankacilik/deterministik-guardrails.md) · [Açıklanabilir AI (XAI)](./07-post-ai-ve-otonom-bankacilik/aciklanabilir-yapay-zeka-xai.md) |
| **08** | 6–16 | **Uygulamalı Laboratuvarlar & Bitirme** | [🧪 Lab Föyleri](./08-laboratuvar-ve-referans-kodlar/README.md) · [Lab 01 Ledger](./08-laboratuvar-ve-referans-kodlar/01-high-concurrency-ledger/) · [Lab 02 Idempotent GW](./08-laboratuvar-ve-referans-kodlar/02-idempotent-payment-gateway/) · [Lab 03 ISO 8583 TCP](./08-laboratuvar-ve-referans-kodlar/03-iso8583-tcp-simulator/) · [Lab 04 AI Guardrail](./08-laboratuvar-ve-referans-kodlar/04-agentic-payment-guardrail/) |

---

## ⚖️ Müfredatın 6 Değişmeyen Çekirdek Kanunu

Hangi yüzyılda veya hangi programlama dilinde olursanız olun, bir finansal sistem bu 6 kuralı çiğnediği an çöker:

1. **Kayan Nokta (`float` / `double`) Yasağı:** Finansal hesaplamalarda her zaman `BigDecimal`, `Decimal` veya en küçük para birimi cinsinden tam sayı (`int64` — kuruş/sent) kullanılır.
2. **Değiştirilemez Defter (`Immutable Ledger`):** Finansal bir kayıt asla `UPDATE` veya `DELETE` ile değiştirilmez; hatalı işlemler ters kayıt (**Reversal / Chargeback**) ile telafi edilir.
3. **Çift Taraflı Muhasebe (`Double-Entry Bookkeeping`):** Para yoktan var olmaz. Her işlemde tüm borç ve alacak kayıtlarının net toplamı daima `0` olmalıdır.
4. **Eşgüçlülük (`Idempotency`):** Ağ kopması sebebiyle aynı ödeme isteği 5 kez ulaşsa bile sistem işlemi yalnızca 1 kez yürütür ve aynı sonucu döner.
5. **Deterministik İzolasyon:** Olasılıksal AI kararları ile deterministik çekirdek defter arasına kural motoru (**Guardrail**) ve kriptografik onay katmanı konur.
6. **Tam Denetlenebilirlik (`Audit Trail`):** Her durum değişikliği kim (insan / servis / AI ajanı), ne zaman, hangi yetki ve kriptografik bütünlük zinciriyle yapıldığı bilgisiyle silinemez şekilde saklanır.

---

## 💻 Laboratuvarları Çalıştırma

Tüm 4 laboratuvar Go standart kütüphanesiyle (sıfır harici bağımlılık) yazılmıştır ve GitHub Actions üzerinde `-race` ile doğrulanır:

```bash
cd 08-laboratuvar-ve-referans-kodlar/01-high-concurrency-ledger && go test -race -v ./...
cd ../02-idempotent-payment-gateway && go test -race -v ./...
cd ../03-iso8583-tcp-simulator && go test -race -v ./...
cd ../04-agentic-payment-guardrail && go test -race -v ./...
```

---

<p align="center">
  <em>“İnsan bu dünyaya ilim ve dua vasıtasıyla tekemmül etmek için gelmiştir.”</em><br>
  <sub>— Bediüzzaman Said Nursî</sub>
</p>
