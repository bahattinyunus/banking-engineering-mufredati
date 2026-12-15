# Ajan Çağı ve KYA (Know Your Agent)

> *"Dün bankanın karşısında oturum açan bir insan vardı (**KYC**). Yarın bankanın API'sine bağlanan, müşteri adına fatura ödeyen, hazine optimizasyonu yapan ve kredi pazarlığı yürüten otonom bir AI ajanı olacak (**KYA**)."*

---

## 1. KYC'den KYA'ya (Know Your Agent) Paradigma Kayması

Geleneksel bankacılık kimlik doğrulaması (`username + password + SMS OTP / biyometri`) **insanın ekranda hazır bulunduğu** varsayımına dayanır. Oysa kişisel finans ajanları veya kurumsal hazine ajanları (Treasury Agents) arka planda 7/24 otonom çalışır.

Banka çekirdeğinin her gelen ajan isteğinde deterministik olarak yanıtlaması gereken 5 **KYA** sorusu:

1. **Kimlik (Agent Identity):** Bu ajan hangi üretici/platform tarafından çalıştırılıyor? Kriptografik kimliği (DID / X.509 / HMAC / JWT) geçerli mi?
2. **Vekâlet (Delegation Mandate):** Gerçek müşteri (`principal_id`), bu ajana ne zaman, hangi kapsamda ve hangi süreyle yetki verdi?
3. **Kapsam ve Limit (Bounded Authority):** Ajan yalnızca belirli kategorilerde mi (ör. elektrik/su faturası) yoksa belirli bir günlük tutar limitiyle mi (ör. günde maks. 5.000 TL) işlem yapabilir?
4. **Niyet Bütünlüğü (Intent Integrity):** Ajanın gönderdiği ödeme talimatı gerçekten müşterinin başlangıç niyetinden mi türedi, yoksa dışarıdan okuduğu bir e-posta/web sayfasındaki **dolaylı prompt enjeksiyonu (Indirect Prompt Injection)** sonucu mu oluştu?
5. **İptal Edilebilirlik (Instant Revocation):** Müşteri tek tuşla ajanın vekâletini (mandate) iptal ettiğinde tüm yetkiler milisaniyeler içinde düşüyor mu?

---

## 2. KYA Vekâlet Mimarisi (Delegated Mandate Flow)

```mermaid
sequenceDiagram
    participant U as Müşteri (Principal)
    participant Bank as Banka Yetki & KYA Servisi
    participant Agent as AI Finans Ajanı (MCP Client)
    participant Guard as Deterministik Guardrail
    participant Core as Core Ledger

    U->>Bank: Biyometrik / 3DS Onay ile Ajan Vekâleti Ver
    Bank-->>Agent: İmzalı Vekâlet Token'ı (Scope, Limit, Expiry)
    Agent->>Guard: Ödeme Talimatı + Vekâlet + Kriptografik İmza + Niyet Özeti
    Guard->>Guard: 1. İmza & Vekâlet Doğrulama (KYA)
    Guard->>Guard: 2. Politika Motoru (Limit, İzinli Alıcı, Hız)
    Guard->>Guard: 3. Anomali / Step-Up Onay Kontrolü
    Guard->>Core: Doğrulanmış Deterministik Transfer Komutu
    Core-->>Guard: Ledger TX ID + Denetim İzi Hash'i
    Guard-->>Agent: Onay Yanıtı
```

---

## 3. MCP (Model Context Protocol) ve Bankacılık Güvenlik Sınırları

AI ajanlarının finansal araçlara erişiminde **MCP (Model Context Protocol)** hızla standartlaşmaktadır. Bir banka MCP sunucusu açarken şu prensiplere uymalıdır:
* **En Az Yetki (Least Privilege):** Okuma araçları (`get_balance`, `list_transactions`) ile yazma araçları (`initiate_payment`) kesinlikle ayrı yetki kapsamlarında (scope) sunulur.
* **İnsan Döngüsünde (Human-in-the-Loop / Step-Up Auth):** Belirlenen risk eşiğinin üzerindeki veya yeni bir alıcı IBAN'ına yapılan transferlerde ajan işlemi doğrudan tamamlayamaz; yalnızca **taslak (Payment Draft)** oluşturur ve müşterinin mobil uygulamasına biyometrik onay bildirimi gönderir.
* **Sıfır Güven Ajan Çıktısı:** Ajanın ürettiği her parametre (tutar, IBAN, açıklama) **güvenilmez kullanıcı girdisi (untrusted input)** gibi doğrulanır.
