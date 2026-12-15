# Çift Taraflı Muhasebe (Double-Entry Ledger)

> *"1494'te Venedikli matematikçi Luca Pacioli'nin tanımladığı çift taraflı muhasebe sistemi, insanlık tarihinin en dayanıklı veri tutarlılığı algoritmasıdır."*

---

## 1. Tek Taraflı Bakiye Güncellemesi Neden Çöker?

Bankacılığa yeni başlayan geliştiricilerin ilk refleksi `accounts` tablosunda bir `balance` kolonu tutup şu sorguyu yazmaktır:

```sql
-- ❌ HATALI YAKLAŞIM: Tek taraflı güncelleme
UPDATE accounts SET balance = balance - 25000 WHERE id = 'A';
UPDATE accounts SET balance = balance + 25000 WHERE id = 'B';
```

Bu yaklaşımın felaket senaryoları:
* **Kaynak İzlenemez:** Hesap A'dan çıkan 250 TL nereye gitti? Komisyon kesildiyse hangi gelir hesabına aktı?
* **Hata Tespiti İmkânsız:** Sistemde bir bug 1 kuruş buharlaştırdığında veya yoktan 100 TL ürettiğinde bunu matematiksel olarak kanıtlayacak bir denklem yoktur.
* **Geçmişe Dönük Sorgulama Yok:** *"3 ay önce saat 14:00'te bu hesabın bakiyesi neydi?"* sorusuna cevap verilemez.

---

## 2. Çift Taraflı Muhasebenin Altın Denklemi

Çift taraflı muhasebede **para asla yoktan var olmaz ve yok olmaz**; yalnızca bir hesaptan diğerine akar. Her finansal olay (**Journal / Transaction**) en az iki satırdan (**Posting / Entry**) oluşur: bir **Borç (Debit)** ve bir **Alacak (Credit)**.

$$\sum \text{Borçlar (Debits)} - \sum \text{Alacaklar (Credits)} = 0$$

### Temel Muhasebe Hesap Türleri (Chart of Accounts)

| Hesap Türü | Normal Bakiyesi | Artıran İşlem | Azaltan İşlem | Bankacılık Örneği |
| :--- | :--- | :--- | :--- | :--- |
| **Varlık (Asset)** | Borç (Debit) | Debit (+) | Credit (-) | Kasa, TCMB Rezerv Hesabı, Verilen Krediler |
| **Yükümlülük (Liability)** | Alacak (Credit) | Credit (+) | Debit (-) | Müşteri Vadesiz Mevduat Hesapları |
| **Özkaynak (Equity)** | Alacak (Credit) | Credit (+) | Debit (-) | Banka Sermayesi |
| **Gelir (Revenue)** | Alacak (Credit) | Credit (+) | Debit (-) | EFT/FAST Komisyon Geliri, Kredi Faiz Geliri |
| **Gider (Expense)** | Borç (Debit) | Debit (+) | Credit (-) | Mevduat Faiz Gideri, BKM/Kart Takas Gideri |

> **Önemli Not:** Müşteri mevduat hesabı, bankanın bilançosunda bir **Yükümlülük (Liability)** hesabıdır! Banka müşteriye o parayı borçludur. Bu yüzden müşterinin hesabına para yattığında muhasebe kaydı **Alacak (Credit)**, müşteri para çektiğinde **Borç (Debit)** olarak işlenir.

---

## 3. Çok Ayaklı İşlem Örneği: Komisyonlu FAST Transferi

Ali, Ayşe'ye **1.000,00 TL** FAST gönderiyor ve banka **4,50 TL** komisyon alıyor. Tutarlar kuruş (`int64`) cinsinden:

| Satır | Hesap | Tür | Yön | Tutar (Kuruş) | İşaretli Etki |
| :---: | :--- | :--- | :--- | ---: | ---: |
| 1 | `TR_ALI` (Müşteri Mevduat) | Liability | DEBIT | 100.450 | `-100.450` |
| 2 | `TR_AYSE` (Müşteri Mevduat) | Liability | CREDIT | 100.000 | `+100.000` |
| 3 | `GL_FAST_FEE_INCOME` (Komisyon Geliri) | Revenue | CREDIT | 450 | `+450` |
| **Toplam** | | | | | **`0`** |

Tek bir atomik işlem (Journal) içinde 3 satır kaydedilir ve toplam net etki tam olarak **`0`** olur.

---

## 4. Üretim Seviyesi PostgreSQL Defter Şeması

```sql
-- 1. Hesap Planı (Müşteri hesapları + Banka iç GL hesapları)
CREATE TABLE accounts (
    id              UUID PRIMARY KEY,
    account_number  VARCHAR(34) UNIQUE NOT NULL,
    account_type    VARCHAR(16) NOT NULL CHECK (account_type IN ('ASSET','LIABILITY','EQUITY','REVENUE','EXPENSE')),
    currency        CHAR(3) NOT NULL,
    allow_negative  BOOLEAN NOT NULL DEFAULT FALSE,
    -- Materyalize edilmiş anlık bakiye (performans için önbellek; tek gerçek kaynak ledger_entries'dir)
    balance_minor   BIGINT NOT NULL DEFAULT 0,
    version         BIGINT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. İşlem Başlığı (Journal) — Her ticari olay için 1 satır
CREATE TABLE ledger_transactions (
    id              UUID PRIMARY KEY,
    idempotency_key VARCHAR(128) UNIQUE NOT NULL,
    reference_type  VARCHAR(32) NOT NULL, -- 'TRANSFER', 'FEE', 'REVERSAL', 'INTEREST'
    reversed_tx_id  UUID REFERENCES ledger_transactions(id),
    description     TEXT NOT NULL,
    posted_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 3. Değiştirilemez Defter Satırları (Immutable Postings)
CREATE TABLE ledger_entries (
    id              BIGSERIAL PRIMARY KEY,
    transaction_id  UUID NOT NULL REFERENCES ledger_transactions(id),
    account_id      UUID NOT NULL REFERENCES accounts(id),
    direction       VARCHAR(6) NOT NULL CHECK (direction IN ('DEBIT', 'CREDIT')),
    amount_minor    BIGINT NOT NULL CHECK (amount_minor > 0),
    signed_amount   BIGINT NOT NULL, -- DEBIT için -, CREDIT için + (veya hesap türüne göre standart)
    currency        CHAR(3) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ledger_entries_account_time ON ledger_entries (account_id, created_at DESC);
CREATE INDEX idx_ledger_entries_tx ON ledger_entries (transaction_id);

-- 4. Veritabanı Düzeyinde Sıfır-Toplam Garantisi (Deferred Constraint Trigger)
CREATE OR REPLACE FUNCTION check_transaction_balanced() RETURNS TRIGGER AS $$
DECLARE
    v_sum BIGINT;
BEGIN
    SELECT COALESCE(SUM(signed_amount), 0) INTO v_sum
    FROM ledger_entries
    WHERE transaction_id = NEW.transaction_id;

    IF v_sum <> 0 THEN
        RAISE EXCEPTION 'Unbalanced ledger transaction %: sum=%', NEW.transaction_id, v_sum;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE CONSTRAINT TRIGGER trg_ledger_balanced
AFTER INSERT ON ledger_entries
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION check_transaction_balanced();
```

---

## 5. Uygulamalı Laboratuvar
Bu mimarinin 5.000 eşzamanlı isteğe karşı deadlock-free kilit sıralaması ve çift taraflı sıfır-toplam doğrulamasıyla çalışan Go implementasyonu için bkz: [`01-high-concurrency-ledger`](../08-laboratuvar-ve-referans-kodlar/01-high-concurrency-ledger/).
