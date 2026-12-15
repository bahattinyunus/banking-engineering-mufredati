# Sıcak Hesap Problemi (Hot Account / Contention Problem)

> *"100.000 çalışanın maaşı aynı anda tek bir kurumsal hesaptan çıkarken veya bir e-ticaret kampanyasında tüm ödemeler tek bir komisyon hesabına akarken, standart satır kilitleme veritabanınızı diz çöktürür."*

---

## 1. Sıcak Hesap (Hot Account) Nedir?

Çift taraflı muhasebede her müşteri işleminde genellikle **ortak bir banka iç hesabı** (GL — General Ledger) da etkilenir:
* **FAST / EFT Komisyon Gelir Hesabı (`GL_FEE_INCOME`)**
* **BKM / Visa Takas Havuz Hesabı (`GL_SETTLEMENT_POOL`)**
* **Dev E-Ticaret Üye İşyeri Hesabı (`MERCHANT_MEGASTORE`)**

Saniyede 5.000 farklı müşteri ödeme yaptığında müşteri hesapları birbirinden bağımsızdır (5.000 ayrı satır); ancak hepsi aynı `GL_FEE_INCOME` satırına `FOR UPDATE` kilidi atmak ister! Sonuç: **5.000 işlem tek bir satırda tek şeride (serial bottleneck) düşer**, gecikme patlar ve zaman aşımları başlar.

```mermaid
flowchart LR
    C1["Müşteri 1"] --> HOT["🔥 GL_FEE_INCOME\n(Tek Satır Kilidi = DARBOĞAZ)"]
    C2["Müşteri 2"] --> HOT
    C3["Müşteri 5000"] --> HOT
```

---

## 2. Kanıtlanmış 4 Mühendislik Çözümü

### Çözüm 1: Alt Hesap Bölmeleme (Account Sharding / Sub-Accounts)
Tek bir `GL_FEE_INCOME` hesabı yerine $N$ adet alt hesap (`GL_FEE_INCOME_00` ... `GL_FEE_INCOME_63`) açılır. Her işlem rastgele veya `hash(tx_id) % 64` ile bir alt hesabı günceller.
* **Yazma kapasitesi:** 64 kat artar.
* **Toplam bakiye okuma:** `SELECT SUM(balance_minor) FROM accounts WHERE parent_id = 'GL_FEE_INCOME';`
* Gün sonunda (veya periyodik olarak) alt hesaplar ana toplama hesabına süpürülür (**Sweep**).

### Çözüm 2: Sadece Ekleme ve Asenkron Toplama (Append-Only + Batch Aggregation)
Gelir ve takas hesapları (negatif bakiye kontrolü gerekmeyen hesaplar) için canlı işlem anında `accounts.balance_minor` satırını **hiç kilitlemeden** yalnızca `ledger_entries` tablosuna `INSERT` atılır.
* `INSERT` işlemi satır kilidi çakışması yaratmaz.
* Arka plandaki bir agregasyon işçisi (Aggregator) her 1 saniyede bir yeni kayıtları toplayıp tek bir `UPDATE` ile `GL_FEE_INCOME` bakiyesini günceller (5.000 kilit yerine **1 kilit**!).

### Çözüm 3: Çift Aşamalı Rezervasyon (Two-Phase / Pending Hold)
Maaş ödemesi gibi büyük bir hesaptan binlerce çıkış yapılacaksa:
1. İşveren hesabından toplam maaş bütçesi (`50.000.000 TL`) tek bir işlemle **dağıtım ara hesabına** veya 32 adet **shard dağıtım hesabına** bölünür.
2. 100.000 çalışan ödemesi bu 32 ara hesaptan paralel olarak dağıtılır.

### Çözüm 4: Bellek İçi Tek İş Parçacıklı Motor (LMAX Disruptor / TigerBeetle Yaklaşımı)
Yeni nesil finansal defter motorları (ör. **TigerBeetle**, **LMAX**) kilit çekişmesini tamamen ortadan kaldırmak için işlemleri disk I/O öncesi bellekte toplu paketler (batching) halinde tek bir deterministik olay döngüsünde (single-threaded state machine) işler. Böylece kilit maliyeti sıfıra inerken saniyede **100.000+ TPS** çift taraflı muhasebe transferi gerçekleştirilebilir.

---

## 3. Hangi Çözüm Nerede Kullanılır?

| Senaryo | Önerilen Strateji |
| :--- | :--- |
| Banka Komisyon / Gelir GL Hesapları | **Append-Only + Asenkron Toplama** veya **Account Sharding** |
| Büyük Üye İşyeri (E-Ticaret) Tahsilatı | **Account Sharding (32–64 alt hesap)** |
| Toplu Maaş / Temettü Dağıtımı | **Ön Bölümleme + Paralel Dağıtım** |
| Bireysel Müşteri Hesabı | Standart `FOR UPDATE` + Kanonik Sıralama |
