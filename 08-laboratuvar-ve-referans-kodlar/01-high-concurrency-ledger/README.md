# Lab 01: High-Concurrency Double-Entry Ledger

Bu laboratuvar, çekirdek bankacılığın en temel 3 kanununu çalışan Go kodu ve 5.000 eşzamanlı goroutine stres testiyle kanıtlar:

1. **Kayan Nokta Yasağı (`int64` Minor Units):** Tüm tutarlar kuruş cinsinden `int64` ile tutulur.
2. **Çift Taraflı Muhasebe & Değiştirilemezlik:** Her işlemin borç/alacak toplamı matematiksel olarak `0`'dır. İptaller `UPDATE`/`DELETE` ile değil, `Reverse()` ters kaydıyla yapılır.
3. **Deadlock-Free Kanonik Kilit Sıralaması:** İki hesap aynı anda karşılıklı transfer (`A → B` ve `B → A`) yaptığında kilitler her zaman alfabetik ID sırasıyla alınır; deadlock olasılığı sıfırdır.

## Dosyalar
* [`ledger.go`](./ledger.go): Çekirdek çift taraflı muhasebe motoru
* [`ledger_test.go`](./ledger_test.go): 5.000 eşzamanlı çekim, 2.000 karşılıklı transfer (deadlock testi), çok ayaklı komisyon ve ters kayıt testleri
* [`schema.sql`](./schema.sql): PostgreSQL üretim şeması ve `DEFERRABLE` sıfır-toplam tetikleyicisi

## Çalıştırma

```bash
go test -v -count=1 ./...
```
