# Para ve Hassasiyet Matematiği

> *"Bir bankacılık sisteminde `float64` veya `double` kullanmak, uçağın altimetresini tahminle çalıştırmak gibidir."*

---

## 1. IEEE 754 Kayan Nokta (`float` / `double`) Neden Felakettir?

Bilgisayarlar sayıları ikili (binary — taban 2) sistemde saklar. Onluk tabanda sonlu olan `0.1` (`1/10`) kesri, ikili tabanda sonsuz devreden bir sayıdır:

$$0.1_{10} = 0.00011001100110011\dots_2$$

Sonuç olarak hemen her modern programlama dilinde (JavaScript, Python, Go, Java, C++):

```text
0.1 + 0.2 === 0.30000000000000004
19.99 * 100 === 1998.9999999999998
```

Günde 10 milyon işlem yapan bir bankada her işlemde oluşan $10^{-16}$ boyutundaki sapmalar biriktiğinde gün sonu mutabakatı **asla sıfırlanmaz** ve regülatör denetiminden geçilemez.

---

## 2. Doğru Veri Temsili: İki Altın Standart

### A. En Küçük Para Birimi Olarak Tam Sayı (`int64` / `BIGINT` — Minor Units)
Çekirdek defter (Core Ledger) ve ödeme geçitlerinde en hızlı, en güvenli yöntem para tutarını en küçük birim (kuruş, sent) cinsinden **64-bit işaretli tam sayı (`int64`)** olarak saklamaktır.

* `125,50 TRY` → `12550` (`currency: "TRY"`, `exponent: 2`)
* `1.000 JPY` → `1000` (`currency: "JPY"`, `exponent: 0` — Japon Yeni'nin kuruşu yoktur!)
* `10,500 BHD` → `10500` (`currency: "BHD"`, `exponent: 3` — Bahreyn Dinarı 3 ondalıklıdır!)

**Kapasite:** `int64` maksimum değeri `9.223.372.036.854.775.807` (~92 katrilyon TL). Taşma (overflow) kontrolü için her zaman güvenli toplama/çarpma yardımcı fonksiyonları kullanılmalıdır.

### B. Sabit Ondalık (`NUMERIC(18, 4)` / `BigDecimal` / `Decimal`)
Faiz tahakkuku, döviz kuru (FX — ör. `34.187250`), vergi oranları ve hisse/kripto kesirli miktarları için **keyfi hassasiyetli ondalık (arbitrary-precision decimal)** kullanılır:
* **PostgreSQL / Oracle:** `NUMERIC(19, 4)` veya `NUMBER(19, 4)`
* **Java:** `java.math.BigDecimal` (asla `new BigDecimal(0.1)` değil, `new BigDecimal("0.1")`!)
* **Python:** `decimal.Decimal("0.1")`
* **Go:** `shopspring/decimal` veya `math/big.Rat` (hesaplama sırasında) + `int64` (defterde saklama).

---

## 3. Yuvarlama Stratejileri: Bankacı Yuvarlaması (Banker's Rounding)

Günlük milyonlarca faiz veya KDV hesabında sürekli yukarı yuvarlamak (`HALF_UP`) sistematik bir sapma (bias) üretir. Finansal sistemlerde **IEEE 754 `ROUND_HALF_EVEN` (Banker's Rounding)** standardı tercih edilir:

* Sayı tam ortadaysa (`.5`), **en yakın çift sayıya** yuvarlanır:
  * `2.5` → `2`
  * `3.5` → `4`
  * `4.5` → `4`
  * `5.5` → `6`

Bu yöntem uzun vadede yukarı ve aşağı yuvarlama hatalarının istatistiksel olarak birbirini götürmesini sağlar.

---

## 4. Para Bölme Problemi (Penny Allocation / Fowler's Money Pattern)

**100,00 TL** tutarındaki bir faturayı **3 taksite** bölmek istediğinizde ne olur?

* `10000 / 3 = 3333` kuruş (33,33 TL).
* `3333 * 3 = 9999` kuruş → **1 kuruş kayboldu!**

Bankacılıkta para asla kaybolmaz. **Kalan Dağıtım (Remainder Allocation)** algoritması kullanılır:

```go
// Allocate, toplam kuruş tutarını n parçaya kayıpsız dağıtır.
// Örnek: Allocate(10000, 3) => [3334, 3333, 3333] (Toplam = 10000)
func Allocate(totalMinor int64, parts int) []int64 {
    base := totalMinor / int64(parts)
    rem := totalMinor % int64(parts)
    result := make([]int64, parts)
    for i := 0; i < parts; i++ {
        result[i] = base
        if int64(i) < rem {
            result[i]++
        }
    }
    return result
}
```

---

## 5. ISO 4217 Para Birimi ve Döviz (FX) Muhasebesi

Farklı para birimleri asla tek bir toplama işlemine sokulamaz. Döviz alım-satımında (örneğin `TRY` → `USD`) çift taraflı muhasebe **her para birimi kendi içinde 0 olacak şekilde** köprü (FX Position / Wash) hesapları üzerinden kurulur:

| Hesap | Para Birimi | Yön | Tutar |
| :--- | :---: | :--- | ---: |
| Müşteri TRY Hesabı | `TRY` | DEBIT | `-3.500,00` |
| Banka FX Pozisyon (TRY) | `TRY` | CREDIT | `+3.500,00` |
| Banka FX Pozisyon (USD) | `USD` | DEBIT | `-100,00` |
| Müşteri USD Hesabı | `USD` | CREDIT | `+100,00` |

Sonuç: **TRY toplamı = 0**, **USD toplamı = 0**. Hiçbir para birimi diğerine karışmadan bilanço dengede kalır.
