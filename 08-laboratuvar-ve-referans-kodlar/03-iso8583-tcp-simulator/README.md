# Lab 03: ISO 8583 Raw TCP Switch Simulator

Bu laboratuvar, POS ve ATM cihazlarının konuştuğu **ISO 8583:1987** protokolünü JSON olmadan, doğrudan **ham TCP soketi** üzerinden 2-byte uzunluk başlığı ve 64-bit ikili (binary) Bitmap ile uygular.

## Özellikler
* **Binary Primary Bitmap Kodlayıcı/Çözücü:** 8 byte (64 bit) bit haritası üzerinden `DE2` (LLVAR PAN), `DE3`, `DE4` (12 haneli kuruş tutarı), `DE7`, `DE11` (STAN), `DE38` (Onay Kodu), `DE39` (Yanıt Kodu), `DE41`, `DE49` alanlarını ayrıştırır.
* **Canlı TCP Switch Sunucusu:**
  * `0800 → 0810`: Ağ Echo / Heartbeat testi
  * `0100 → 0110`: Provizyon (`00` Onay, `51` Yetersiz Bakiye, `14` Geçersiz Kart, `13` Geçersiz Tutar)
  * `0400 → 0410`: İptal / Reversal (bloke iadesi)

## Çalıştırma

```bash
go test -v -count=1 ./...
```
