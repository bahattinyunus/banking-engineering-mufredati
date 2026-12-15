# Deterministik Guardrails (Olasılıksal AI için Kesin Kafesler)

> *"Bir LLM'e 'Lütfen günde 5.000 TL'den fazla transfer yapma' diye sistem prompt'u yazmak güvenlik değil, iyi niyet dileğidir. Güvenlik, çekirdeğin önündeki deterministik kod ve politika motorudur."*

---

## 1. Temel Mimari İlke: Olasılıksal ve Deterministik Katmanların Ayrımı

Büyük Dil Modelleri (LLM) doğaları gereği **olasılıksaldır (probabilistic)**; aynı girdiye farklı zamanlarda farklı yanıt verebilir, halüsinasyon görebilir veya dolaylı prompt enjeksiyonuyla kandırılabilirler. Çekirdek bankacılık defteri (Core Ledger) ise **%100 deterministiktir**.

Bu iki dünya arasına **Deterministik Guardrail (Politika & Kural Motoru)** katmanı yerleştirilir:

```mermaid
flowchart LR
    LLM["🧠 Olasılıksal Katman\n(AI Ajan / LLM)"] -->|"Ödeme Niyeti (JSON)"| G["🛡️ Deterministik Guardrail\n1. KYA İmza & Süre\n2. Şema & IBAN Doğrulama\n3. Prompt Injection / Desen Filtresi\n4. Policy-as-Code (Limit, İzin Listesi, Saat)\n5. Risk / Step-Up Kararı"]
    G -->|ALLOW| CORE["🏦 Deterministik Core Ledger\n(Double-Entry ACID)"]
    G -->|REQUIRE_HUMAN| HITL["📱 Müşteri Biyometrik Onayı"]
    G -->|DENY| AUDIT["📜 Hash-Zincirli Denetim İzi"]
```

---

## 2. Policy-as-Code: OPA (Open Policy Agent / Rego) Yaklaşımı

Bankacılık kuralları uygulama kodunun derinliklerine dağılmak yerine sürümlenebilir, test edilebilir ve denetlenebilir **Policy-as-Code** dosyaları olarak yönetilir.

### Örnek Rego Politikası (Ajan Ödeme Denetimi)
```rego
package banking.agent.payment

default decision := "DENY"

# 1. Geçerli vekâlet, izinli alıcı ve tek işlem limiti altındaysa direkt onayla
decision := "ALLOW" if {
    input.agent.mandate_active == true
    input.payment.currency == "TRY"
    input.payment.amount_minor <= input.agent.max_single_tx_minor
    (input.agent.daily_spent_minor + input.payment.amount_minor) <= input.agent.daily_limit_minor
    input.payment.recipient_iban in input.agent.allowed_recipients
    not input.security.injection_suspected
}

# 2. Alıcı yeni ama günlük limit içindeyse insan onayı (Step-Up) iste
decision := "REQUIRE_HUMAN_APPROVAL" if {
    input.agent.mandate_active == true
    not (input.payment.recipient_iban in input.agent.allowed_recipients)
    input.payment.amount_minor <= input.agent.step_up_max_minor
    not input.security.injection_suspected
}
```

---

## 3. Ajan Ödemelerinde Savunma Derinliği (5 Katman)

1. **Kriptografik Doğrulama (KYA):** Talimat, ajanın kayıtlı anahtarıyla imzalanmış mı? Replay saldırısını önlemek için `nonce` ve `timestamp` (maks. 60 sn) geçerli mi?
2. **Girdi ve Enjeksiyon Hijyeni:** Açıklama (`memo`) veya gerekçe (`reason`) alanlarında sistem talimatı geçersiz kılma kalıpları veya şüpheli veri sızdırma desenleri var mı?
3. **Bütçe ve Hız Kısıtları (Velocity & Budget Caps):** Tek işlem limiti, günlük/haftalık toplam harcama limiti ve dakikadaki işlem sayısı (rate limit) deterministik olarak kontrol edilir.
4. **Alıcı ve Kategori Kısıtı (Allowlist / MCC Filtering):** Fatura ödeme ajanı kripto borsasına veya tanınmayan bir şahıs IBAN'ına para gönderemez.
5. **Devre Kesici (Kill Switch):** Kısa sürede olağandışı sayıda reddedilen istek üreten bir ajan otomatik olarak karantinaya alınır.

---

## 4. Uygulamalı Laboratuvar
KYA HMAC imza doğrulama, deterministik politika motoru (`ALLOW` / `REQUIRE_HUMAN_APPROVAL` / `DENY`), prompt injection tespiti, günlük limit takibi ve SHA-256 hash-zincirli denetim izi içeren çalışan Go uygulaması için bkz: [`04-agentic-payment-guardrail`](../08-laboratuvar-ve-referans-kodlar/04-agentic-payment-guardrail/).
