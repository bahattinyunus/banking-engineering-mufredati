# 1950 – 1980: Mainframe, COBOL ve Batch Çağı

> *"Modern geliştiriciler COBOL'u eski olduğu için eleştirir; bankacılık mimarları ise 50 yıldır sıfır veri kaybıyla çalıştığı için ona saygı duyar."*

---

## 1. Neden Hâlâ Mainframe'ler Çalışıyor?

Küresel finans sisteminde günlük kart provizyonlarının, çek takaslarının ve ana mevduat hesaplarının kayda değer bir bölümü bugün hâlâ **IBM zSeries (Mainframe)** sistemleri ve **COBOL (Common Business-Oriented Language)** üzerinde çalışmaktadır. Bunun temel sebebi teknolojik atalet değil, donanım ve yazılım düzeyindeki benzersiz mühendislik garantileridir:

| Özellik | IBM Mainframe (z/OS + CICS) | Tipik x86 Bulut Kümesi |
| :--- | :--- | :--- |
| **Erişilebilirlik** | %99.999+ (Yılda < 5 dakika kesinti) | Uygulama mimarisine bağlı |
| **G/Ç (I/O) Mimarisi** | Özel kanal işlemcileri (SAP/Channel Subsystem) | CPU üzerinden kesme (interrupt) temelli |
| **Ondalık Matematik** | Donanım seviyesinde `PACKED-DECIMAL` (BCD) | Yazılım kütüphaneleri (`BigDecimal` vb.) |
| **Hata Toleransı** | Yedekli CPU çekirdekleri anlık devralma | Pod/Node yeniden başlatma |

### Donanımsal Ondalık Hesaplama (BCD / `COMP-3`)
COBOL'da bir para tutarı `PIC S9(11)V99 COMP-3` olarak tanımlanır. `COMP-3` (Packed Decimal), her byte içine iki ondalık basamak sıkıştırır ve son yarım byte'ta (nibble) işareti (`C` pozitif, `D` negatif) saklar. Kayan nokta (`float`) dönüşümü asla gerçekleşmediği için yuvarlama hatası donanım seviyesinde imkânsızdır.

---

## 2. Batch (Toplu İşleme) Mimarisi ve Gün Sonu (EOD)

1950–1980 döneminde ağ bant genişliği ve bellek çok pahalıydı. Bu yüzden işlemler iki ayrı dünyada yürütüldü:

1. **Çevrimiçi Katman (Online — CICS):** Gün içinde şubelerden veya ATM'lerden gelen işlemler **CICS (Customer Information Control System)** üzerinden alınır ve "Memo-Post" (geçici bakiye yansıtma) mantığıyla kaydedilirdi.
2. **Gece Toplu İşleme (Batch — JCL):** Şubeler kapandıktan sonra **JCL (Job Control Language)** betikleri devreye girer; gün boyu biriken tüm hareket dosyalarını sıralar, ana müşteri dosyasını (Master File — VSAM) günceller, faiz tahakkuklarını hesaplar ve ertesi sabaha temiz bir defter bırakırdı.

```mermaid
flowchart LR
    A["Şube / ATM (Gün İçi)"] --> B["CICS Online"]
    B --> C["Geçici Hareket Dosyası\n(Memo-Post)"]
    C --> D["Gece Batch Penceresi\n(JCL + COBOL)"]
    D --> E["Ana Defter Güncelleme\n(VSAM / Master File)"]
    D --> F["Faiz Tahakkuku &\nRegülasyon Raporları"]
```

### Batch Mantığının 7/24 Dünyadaki Çıkmazı
Anlık ödeme sistemleri (**TCMB FAST**, **SEPA Instant**, **FedNow**) geceleri "sistem kapalı, gün sonu alıyoruz" diyemez. Modern bankacılıkta **"Zero-Downtime EOD"** (kesintisiz gün sonu) gereksinimi, klasik batch pencerelerinin yerini olay tabanlı (event-driven) akışlara bırakmasının ana sebebidir.

---

## 3. EBCDIC, Sabit Genişlikli Dosyalar ve Entegrasyon Tuzakları

Mainframe sistemleri ASCII veya UTF-8 yerine **EBCDIC** (Extended Binary Coded Decimal Interchange Code) karakter kodlamasını kullanır. Modern bir mikroservis Mainframe ile konuşurken üç kritik tuzakla karşılaşır:

1. **Karakter Dönüşüm Hataları:** Türkçe karakterler (`Ğ, Ş, İ, Ö, Ü, Ç`) EBCDIC Code Page `1026` (Turkish) ile UTF-8 arasında yanlış eşlenirse müşteri adları ve IBAN açıklamaları bozulur.
2. **Signed Zoned/Packed Alanlar:** Düz metin (flat file) aktarımlarında negatif tutarların son hanesi harf olarak görünebilir (örneğin `-125` değeri `12N` olarak kodlanır — overpunch sign).
3. **Copybook Bağımlılığı:** Veri şeması JSON veya Protobuf değil, sabit byte ofsetli **COBOL Copybook** dosyalarıdır. Tek bir byte kayması tüm kaydın yanlış okunmasına yol açar.

---

## 4. Modernizasyon Stratejileri: "Big Bang" Neden Başarısız Olur?

Bir bankanın 40 yıllık COBOL çekirdeğini tek seferde kapatıp yeni bir sisteme geçmesi (**Big Bang Rewrite**) tarihte defalarca milyarlarca dolarlık başarısızlıklarla sonuçlanmıştır (ör. 2018 TSB Bank göç krizi). Çünkü çekirdeğin içinde dokümante edilmemiş binlerce regülasyon istisnası ve uç durum (edge case) gömülüdür.

Bunun yerine uygulanan kanıtlanmış desenler:
* **CDC (Change Data Capture) ile Gölgeleme:** Mainframe'deki değişiklikleri gerçek zamanlı olarak Kafka'ya akıtmak ve okuma yükünü (bakiye sorgulama, ekstre) modern veritabanlarına kaydırmak (**Offloading** — MIPS maliyetini %40–60 düşürür).
* **Strangler Fig (Boğucu İncir) Deseni:** Yeni ürünleri (dijital cüzdan, FAST, sanal kart) yeni çekirdekte açıp eski ürünleri parça parça taşımak.
* **Parallel Run (Çift Koşum):** Eski ve yeni çekirdeği aynı canlı trafikle paralel çalıştırıp her gece kuruşu kuruşuna mutabakat yapmak.

---

## Özet: Mühendisin Çıkarımı
Mainframe döneminden bugüne miras kalan en önemli ders şudur: **Yüksek hız değil, öngörülebilirlik ve sıfır veri kaybı bankacılığın birincil metriğidir.**
