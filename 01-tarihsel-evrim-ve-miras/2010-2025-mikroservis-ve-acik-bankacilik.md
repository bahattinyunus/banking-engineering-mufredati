# 2010 – 2025: Mikroservisler, Olay Akışı ve Açık Bankacılık

> *"Akıllı borular ve aptal uç noktalar (ESB) öldü; yerini aptal borular (Kafka) ve akıllı, bağımsız servisler aldı."*

---

## 1. Mobil Patlama ve 7/24 Gerçek Zamanlı Zorunluluk

Akıllı telefonların yaygınlaşması bankacılık trafiğinin doğasını kökten değiştirdi:
* Eskiden bir müşteri haftada 1 kez şubeye veya ATM'ye giderken, mobil çağda günde 5–10 kez bakiye kontrolü yapmaya başladı (**Okuma/Yazma oranı 100:1'in üzerine çıktı**).
* **TCMB FAST**, **SEPA Instant** ve **UPI** gibi sistemler paranın 7/24 saniyeler içinde el değiştirmesini zorunlu kıldı.
* Monolitik çekirdekler bu okuma fırtınasını karşılayamaz hale geldi.

---

## 2. Strangler Fig ile Monoliti Kuşatmak

Bankalar monolitik çekirdeği bir gecede yıkmak yerine **Strangler Fig (Boğucu İncir)** desenini benimsedi. Yeni yetenekler bağımsız mikroservisler olarak geliştirildi ve bir **API Gateway** üzerinden trafik kademeli olarak yönlendirildi.

```mermaid
flowchart LR
    Client["Mobil / Web / TPP"] --> GW["API Gateway\n(mTLS · OAuth2 · Rate Limit)"]
    GW -->|/v2/fast| MS1["Anlık Ödeme Servisi"]
    GW -->|/v2/accounts| MS2["Bakiye Okuma Servisi\n(CQRS / Redis)"]
    GW -->|/v1/legacy| Legacy["Monolitik Çekirdek\n(PL/SQL / Mainframe)"]
    Legacy -- "CDC (Debezium)" --> Kafka["Apache Kafka"]
    Kafka --> MS2
    MS1 --> Kafka
```

### Mikroservislerin Bankacılıktaki Gerçek Bedeli
Mikroservis mimarisi tek başına bir "gümüş kurşun" değildir. Monolitte tek bir `COMMIT` ile çözülen işlem, mikroservislerde dağıtık sistem problemlerine dönüşür:
* **Veritabanı başına servis (Database-per-Service):** Artık servisler arası `JOIN` veya 2PC (Two-Phase Commit) yapılmaz; **SAGA** ve **Transactional Outbox** gerekir.
* **Nihai Tutarlılık (Eventual Consistency):** Hesap bakiyesi çekirdek defterde anlık tutarlıyken, bildirim ve analitik projeksiyonlar milisaniyeler içinde nihai tutarlılığa ulaşır.

---

## 3. Olay Akışı (Event Streaming) ve Apache Kafka

Bankacılıkta **Apache Kafka**, sadece bir mesaj kuyruğu değil, sistemler arası merkezi sinir sistemidir:
* **Gerçek Zamanlı Fraud (Dolandırıcılık) Tespiti:** Kart provizyon olayı Kafka'ya düştüğü anda akış işleme motoru (Flink / Kafka Streams) son 5 dakikadaki coğrafi sıçramayı ve harcama hızını (velocity) hesaplar.
* **Anlık Bildirim ve Ekstre:** Çekirdek defter bloklanmadan push bildirimleri ve muhasebe entegrasyonları paralel tüketilir.
* **Denetim ve Tekrar Oynatma (Replay):** Olayların sıralı ve kalıcı saklanması, hata sonrası veri onarımını kolaylaştırır.

---

## 4. Açık Bankacılık (PSD2 ve TCMB Ödeme Hizmetleri Veri Paylaşım Servisleri - ÖHVPS)

Avrupa'da **PSD2**, Türkiye'de ise **TCMB ÖHVPS / BKM GEÇİT** düzenlemeleriyle bankaların kapalı devre dönemi sona erdi. Müşterinin açık rızasıyla üçüncü parti sağlayıcılar (**TPP — Third Party Provider**) iki temel API ailesine erişebilir:

1. **HHS (Hesap Bilgisi Hizmeti / AISP):** Müşterinin farklı bankalardaki hesap ve hareketlerini tek bir ekranda toplama.
2. **ÖBHS (Ödeme Emri Başlatma Hizmeti / PISP):** Müşterinin rızasıyla doğrudan hesaptan hesaba ödeme başlatma.

### Açık Bankacılık Güvenlik Standardı: FAPI (Financial-grade API)
Standart OAuth 2.0 bankacılık için yeterli değildir. **FAPI 2.0** şu ek katmanları zorunlu kılar:
* **mTLS (Mutual TLS):** İstemci ve sunucu karşılıklı X.509 sertifikasıyla kimlik doğrular; erişim token'ı istemcinin sertifikasına bağlanır (**Certificate-Bound Access Tokens**).
* **PAR (Pushed Authorization Requests):** Yetkilendirme parametreleri tarayıcı URL'sinde değil, arka kanalda doğrudan sunucuya iletilir.
* **JWS / İmza Doğrulama:** Ödeme emri gövdesi (payload) kriptografik olarak imzalanır; yolda değiştirilemez (non-repudiation).

---

## 5. Bulut Yerel (Cloud-Native) ve Sıfır Güven (Zero Trust)

2020'lerle birlikte yeni nesil dijital bankalar Kubernetes, konteynerler ve **Zero Trust** ağı (servisler arası dahi mTLS — Istio/Linkerd) üzerinde doğdu. Ancak Türkiye'de BDDK veri yerliliği kuralları gereği çekirdek sistemler genellikle **yerel veri merkezlerinde (On-Premise Private Cloud)** veya regülasyona uyumlu yerel bulut bölgelerinde çalıştırılmaktadır.
