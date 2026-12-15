# Modül 02: Değişmeyen Finansal Matematik ve Muhasebe Defteri (PACB-201)

> **Hafta:** 3 – 4 · **Tahmini Süre:** 10–12 Saat · **Ön Koşul:** Modül 01 ve temel SQL DDL/Trigger bilgisi

---

## 🎯 Öğrenme Kazanımları
Bu modülü tamamlayan öğrenci:
1. IEEE 754 kayan nokta (`float`/`double`) hatalarının finansal sistemlerde nasıl mutabakat kırılması ürettiğini matematiksel olarak kanıtlar.
2. `int64` minor units, `BigDecimal`, **Banker's Rounding** ve **Kalan Dağıtım (Penny Allocation)** algoritmalarını uygular.
3. 5 temel hesap sınıfını (`ASSET`, `LIABILITY`, `EQUITY`, `REVENUE`, `EXPENSE`) ve çok para birimli FX köprü hesaplarını kullanarak sıfır-toplamlı çift taraflı defter şeması kurar.
4. `UPDATE`/`DELETE` olmadan ters kayıt (**Reversal**), **3-Way Reconciliation** ve **SHA-256 Hash-Zincirli Denetim İzi** tasarlar.

---

## 📚 Ders Akışı
1. [Çift Taraflı Muhasebe (Double-Entry Ledger)](./cift-tarafli-muhasebe-ledger.md)
2. [Para ve Hassasiyet Matematiği](./para-ve-hassasiyet-matematigi.md)
3. [Mutabakat, Ters Kayıt ve Denetim İzi](./mutabakat-ve-denetim-izi.md)

---

## 🔬 Gerçek Dünya Vaka Analizi: Vancouver Menkul Kıymetler Borsası Yuvarlama Felaketi (1982)
Vancouver Borsası endeks yazılımı her işlemde endeksi 4 ondalıktan 3 ondalığa **aşağı kırpıyordu (truncation)**. 22 ay içinde endeks gerçek değeri `1098.89` olması gerekirken `524.81`'e kadar eridi ve piyasa güveni sarsıldı.
* **Ders:** Tek başına önemsiz görünen yuvarlama sapmaları, yüksek işlem hacminde sistematik bilanço bozulmasına dönüşür.

---

## 🛠️ Modül Ödevi (SQL & Muhasebe Modelleme)
**Senaryo:** Bir müşteri hesabındaki `10.000,00 TL` ile `USD` alıyor (kur `35,1250`), banka `%0,20` kambiyo gider vergisi (BSMV) ve `15,00 TL` işlem komisyonu kesiyor.
* **Görev:**
  1. Tüm borç ve alacak ayaklarını (Müşteri TRY, Müşteri USD, FX Pozisyon TRY/USD, Komisyon Geliri, Vergi Emanet Hesabı) **TRY toplamı = 0** ve **USD toplamı = 0** olacak şekilde tablo halinde çıkarın.
  2. Bu işlemin yanlış kurdan yapıldığını varsayarak **Ters Kayıt (Reversal)** yevmiyesini yazın.

---

## ❓ Kendini Sına & Mülakat Soruları
1. Müşteri vadesiz mevduat hesabı bankanın bilançosunda neden `ASSET` değil `LIABILITY` (Yükümlülük) hesabıdır?
2. `100,00 TL` tutarını 3 eşit taksite bölerken kaybolan 1 kuruş muhasebe kurallarına göre nasıl dağıtılır?
3. Veritabanı yöneticisinin (DBA) geçmiş bir defter satırını gizlice değiştirdiğini kriptografik olarak nasıl kanıtlarsınız?
