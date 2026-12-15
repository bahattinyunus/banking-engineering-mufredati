# 1980 – 2010: İlişkisel Veritabanları, PL/SQL ve SOA Çağı

> *"Bu dönemde bankanın gerçek uygulama sunucusu Java veya C# değil; Oracle veritabanının ta kendisiydi."*

---

## 1. İlişkisel Devrim ve ACID Güvencesi

1980'lerden itibaren **Oracle**, **IBM DB2** ve **Microsoft SQL Server** gibi ilişkisel veritabanı yönetim sistemleri (RDBMS), bankacılık çekirdeklerinin merkezine yerleşti. Dosya tabanlı (VSAM) depolamadan ilişkisel tablolara geçiş, geliştiricilere iki devrimsel yetenek sundu:

1. **Bildirimsel Sorgulama (SQL):** Veriye erişmek için fiziksel disk yapısını bilmeye gerek kalmadı.
2. **Standart ACID İşlemleri:** `BEGIN TRANSACTION ... COMMIT / ROLLBACK` bloğu sayesinde bir hesaptan para düşerken diğerine ekleme işlemi atomik hale geldi.

---

## 2. Veritabanı Merkezli Mimari (Thick Database / PL/SQL)

1990'lar ve 2000'lerde ağ gecikmesi yüksekti ve uygulama sunucuları pahalıydı. Bu nedenle bankalar iş mantığının %80'ini **Stored Procedure** (Oracle PL/SQL, Sybase/SQL Server T-SQL) olarak doğrudan veritabanının içine yazdı.

### Örnek: Klasik PL/SQL Havale Prosedürü Mantığı
```sql
CREATE OR REPLACE PROCEDURE sp_execute_transfer (
    p_from_account IN NUMBER,
    p_to_account   IN NUMBER,
    p_amount       IN NUMBER,
    p_tx_ref       IN VARCHAR2
) IS
    v_balance NUMBER(18, 2);
BEGIN
    -- 1. Deadlock önlemek için küçük ID'den büyüğe kilitleme
    SELECT balance INTO v_balance
    FROM accounts
    WHERE account_id = p_from_account
    FOR UPDATE;

    IF v_balance < p_amount THEN
        RAISE_APPLICATION_ERROR(-20001, 'Yetersiz bakiye');
    END IF;

    -- 2. Defter kayıtları ve bakiye güncelleme
    INSERT INTO ledger_entries(tx_ref, account_id, amount) VALUES (p_tx_ref, p_from_account, -p_amount);
    INSERT INTO ledger_entries(tx_ref, account_id, amount) VALUES (p_tx_ref, p_to_account, +p_amount);

    UPDATE accounts SET balance = balance - p_amount WHERE account_id = p_from_account;
    UPDATE accounts SET balance = balance + p_amount WHERE account_id = p_to_account;

    COMMIT;
EXCEPTION
    WHEN OTHERS THEN
        ROLLBACK;
        RAISE;
END;
```

### Bu Yaklaşımın Güçlü ve Zayıf Yönleri
* **Güçlü:** Veri ile kod aynı bellek adres uzayındadır; ağ gidiş-gelişi (round-trip) sıfırdır. Tek bir ACID bloğunda yüksek tutarlılık sağlanır.
* **Zayıf:** Versiyon kontrolü (Git), birim testi (unit test), CI/CD ve yatay ölçekleme (horizontal scaling) son derece zordur. Tek bir veritabanı sunucusu büyütülebildiği kadar (**Scale-Up**) büyür; bir noktadan sonra donanım ve lisans maliyeti astronomik boyutlara ulaşır.

---

## 3. SOA (Service-Oriented Architecture) ve ESB (Enterprise Service Bus)

2000'lerin başında bankalar internet şubesi, çağrı merkezi, ATM, POS ve şube ekranlarını aynı çekirdeğe bağlamak zorunda kaldı. Ortaya **SOA** ve merkezde tüm sistemleri birbirine bağlayan **ESB** (IBM WebSphere MQ/Message Broker, Oracle Service Bus, TIBCO) mimarisi çıktı.

```mermaid
flowchart TB
    subgraph Kanallar
        K1["İnternet Şubesi"]
        K2["Şube Ekranı"]
        K3["ATM / POS"]
        K4["Çağrı Merkezi"]
    end

    ESB["Enterprise Service Bus (ESB)\nSOAP / XML · Routing · Dönüşüm · Orkestrasyon"]

    subgraph Çekirdek
        DB1["Core Banking (Oracle PL/SQL)"]
        DB2["Kart Sistemi"]
        DB3["Kredi / Risk"]
    end

    K1 & K2 & K3 & K4 --> ESB
    ESB --> DB1 & DB2 & DB3
```

### ESB Neden Darboğaza Dönüştü?
Başlangıçta düzen getiren ESB, zamanla **"Akıllı Borular, Aptal Uç Noktalar" (Smart Pipes, Dumb Endpoints)** anti-desenine dönüştü:
* İş kuralları XML/XSLT dönüşümlerinin içine gömüldü.
* Tek bir kanalın şeması değiştiğinde merkezi ESB katmanı yeniden derlenip yayınlanmak zorunda kaldı.
* Tüm trafik tek bir merkezi geçitten geçtiği için yüksek hacimli mobil trafikte tek hata noktası (SPOF) haline geldi.

---

## 4. Kapalı Devre Bankacılık Zihniyeti

Bu dönemde banka sistemleri dış dünyaya tamamen kapalıydı. Başka bir finansal uygulama kullanıcının rızasıyla bile hesap hareketlerini okuyamazdı (ekran kazıma / screen scraping dışında). Güvenlik modeli **çevre güvenliğine (Perimeter Security)** dayanıyordu: *"Güvenlik duvarının içindeki herkes güvenilirdir."*

Bu varsayım, 2010 sonrasında mikroservisler, bulut ve Açık Bankacılık ile kökten yıkılacaktır.
