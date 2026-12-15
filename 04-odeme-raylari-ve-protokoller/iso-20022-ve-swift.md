# ISO 20022 ve SWIFT Modernizasyonu

> *"SWIFT MT mesajları telgraf döneminden kalma sıkışık metinlerdi; ISO 20022 ise küresel finansın yapılandırılmış, zengin ve makine tarafından anlaşılabilir ortak XML/JSON dilidir."*

---

## 1. SWIFT MT'den ISO 20022 MX'e Geçiş

Onlarca yıl boyunca uluslararası para transferleri (SWIFT) eski **MT (Message Type)** formatıyla (`MT103`, `MT202`, `MT940`) yürütüldü. MT formatında adresler, vergi numaraları ve fatura referansları serbest metin (free-text) alanlarına sıkıştırıldığı için:
* **AML / Yaptırım (Sanctions) taramaları** yüksek oranda yanlış pozitif (false positive) üretiyordu.
* Otomatik mutabakat (STP — Straight-Through Processing) oranları düşük kalıyordu.

**ISO 20022** ile birlikte küresel ödeme ağları (SWIFT CBPR+, TARGET2, SEPA, FedNow, TCMB FAST) **MX (XML Schema — XSD doğrulamalı)** mesaj ailesine geçti.

### MT vs. ISO 20022 Mesaj Eşleştirmesi

| Eski SWIFT MT | Yeni ISO 20022 MX | Açıklama |
| :---: | :---: | :--- |
| `MT103` | **`pacs.008`** | Müşteri Kredi Transferi (FI to FI Customer Credit Transfer) |
| `MT202` | **`pacs.009`** | Bankalar Arası Transfer (Financial Institution Credit Transfer) |
| `MT199 / NACK` | **`pacs.002`** | Ödeme Durum Raporu (Payment Status Report — ACCP/RJCT) |
| `MT940 / MT950` | **`camt.053`** | Banka Hesap Ekstresi (Bank-to-Customer Statement) |
| `MT900 / MT910` | **`camt.054`** | Borç/Alacak Bildirimi (Debit/Credit Notification) |
| — | **`pain.001`** | Kurumsal Ödeme Başlatma (Customer Credit Transfer Initiation) |

---

## 2. Örnek `pacs.008` XML Yapısı (Özet)

```xml
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:pacs.008.001.08">
  <FIToFICstmrCdtTrf>
    <GrpHdr>
      <MsgId>FAST2026121500001982</MsgId>
      <CreDtTm>2026-12-15T12:30:05.120Z</CreDtTm>
      <NbOfTxs>1</NbOfTxs>
      <SttlmInf><SttlmMtd>CLRG</SttlmMtd></SttlmInf>
    </GrpHdr>
    <CdtTrfTxInf>
      <PmtId>
        <EndToEndId>E2E-2026-991827</EndToEndId>
        <TxId>TX-2026-991827</TxId>
        <UETR>97ed4827-7b6f-4491-a06f-b548d5a7512d</UETR>
      </PmtId>
      <IntrBkSttlmAmt Ccy="TRY">12500.00</IntrBkSttlmAmt>
      <Dbtr><Nm>Ahmet Yilmaz</Nm></Dbtr>
      <DbtrAcct><Id><IBAN>TR330006100519786457841326</IBAN></Id></DbtrAcct>
      <Cdtr><Nm>Mehmet Demir</Nm></Cdtr>
      <CdtrAcct><Id><IBAN>TR120006200000000012345678</IBAN></Id></CdtrAcct>
      <RmtInf><Ustrd>Fatura #2026-4412 Odeme</Ustrd></RmtInf>
    </CdtTrfTxInf>
  </FIToFICstmrCdtTrf>
</Document>
```

### UETR (Unique End-to-End Transaction Reference)
ISO 20022 ve SWIFT gpi'nin en kritik yeniliklerinden biri **UETR** (UUIDv4)'tür. Bir uluslararası transfer 3 muhabir bankadan geçse bile aynı UETR ile kargo takip numarası gibi uçtan uca izlenir.

---

## 3. Mühendislik Zorlukları
* **XSD Doğrulama Maliyeti:** Her mesaj katı XSD şemasına ve ülke profil kurallarına (Usage Guidelines) göre doğrulanmalıdır.
* **Karakter Seti ve Güvenlik:** XML ayrıştırıcılarda **XXE (XML External Entity)** saldırıları mutlaka devre dışı bırakılmalıdır.
* **Yapılandırılmış Adres ve Uyum:** AI destekli yaptırım/AML motorları artık `pacs.008` içindeki `<PstlAdr><StrtNm>`, `<TwnNm>`, `<Ctry>` etiketlerinden doğrudan yüksek doğrulukla eşleştirme yapabilmektedir.
