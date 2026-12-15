# Regülasyon Mimarisi: BDDK, TCMB, MASAK ve KVKK

> *"Bankacılıkta regülasyon sonradan eklenen bir hukuk metni değildir; sistem mimarisinin en temel fonksiyonel olmayan gereksinimidir (Compliance-as-Architecture)."*

---

## 1. Türkiye Finansal Regülasyon Ekosistemi ve Mimari Etkileri

| Kurum | Temel Düzenleme | Yazılım Mimarisine Doğrudan Etkisi |
| :--- | :--- | :--- |
| **BDDK** | Bankaların Bilgi Sistemleri ve Elektronik Bankacılık Hizmetleri Hakkında Yönetmelik (BSEBY) | **Birincil ve ikincil sistemlerin yurt içinde bulunması (Veri Yerliliği)**, görevler ayrılığı (SoD), 10 yıl log saklama, yılda en az 1 kez Felaket Kurtarma (DR) tatbikatı |
| **TCMB** | Ödeme ve Elektronik Para Kuruluşları Yönetmeliği / FAST / ÖHVPS | 7/24 kesintisiz erişilebilirlik, BKM GEÇİT / FAPI 2.0 uyumlu Açık Bankacılık, anlık likidite raporlaması |
| **MASAK** | Suç Gelirlerinin Aklanmasının Önlenmesi (AML / CFT) | Gerçek zamanlı şüpheli işlem (ŞİB) skorlama, yaptırım listesi (OFAC/BM/MASAK) taraması, KYC/e-KYC |
| **KVKK** | 6698 Sayılı Kişisel Verilerin Korunması Kanunu | Açık rıza yönetimi, veri minimizasyonu, anonimleştirme, yurt dışına veri aktarım kısıtları |

---

## 2. Veri Yerliliği (Data Residency) ve Bulut Mimarisi

BDDK yönetmeliği gereği bankaların birincil veri merkezleri (Primary DC) ve felaket kurtarma merkezleri (DR — en az farklı deprem/coğrafi bölgede) **Türkiye sınırları içinde** olmak zorundadır.

* **AI / LLM Kullanımında Kritik Kural:** Müşteri verisi (TCKN, IBAN, ad-soyad, harcama geçmişi) içeren prompt'lar **asla yurt dışındaki genel (public) LLM API'lerine doğrudan gönderilemez!**
* **Mimari Çözüm:**
  1. **Yerel / On-Premise Model Barındırma:** Türkiye'deki veri merkezlerinde GPU kümeleri üzerinde barındırılan açık ağırlıklı veya kurumsal modeller.
  2. **PII Maskeleme / Tokenization Ağ Geçidi (AI Privacy Gateway):** Dış bir model zorunluysa yalnızca anonimleştirilmiş, geri döndürülemez sentetik/maskeli veriler geçirilir.

---

## 3. Görevler Ayrılığı (Segregation of Duties — SoD) ve Dört Göz İlkesi

BDDK denetimlerinde en sık bulgu yazılan alanlardan biri **SoD** ihlalleridir:
* Kodu yazan geliştirici, kendi kodunu **canlı ortama (production) doğrudan deploy edemez** ve canlı veritabanına yazma yetkisine sahip olamaz.
* Canlı veritabanında acil müdahale (Break-Glass) gerekiyorsa **PAM (Privileged Access Management)** üzerinden zaman kısıtlı, ekran kayıtlı ve ikinci bir yöneticinin onayıyla (**Four-Eyes Principle**) erişim açılır.

---

## 4. İş Sürekliliği: RPO ve RTO Hedefleri

Çekirdek bankacılık ve FAST gibi kritik ödeme sistemleri için tipik regülasyon ve SLA hedefleri:
* **RPO (Recovery Point Objective — Maksimum Veri Kaybı):** **`0` saniye** (Aktif-Aktif veya Senkron Replikasyon).
* **RTO (Recovery Time Objective — Maksimum Kesinti Süresi):** Kritik ödeme servisleri için **< 15 dakika** (hedef < 2 dakika otomatik failover).
* **Değiştirilemez Log Saklama:** Tüm finansal ve erişim logları 5651 ve BDDK kapsamında zaman damgalı ve değiştirilemez biçimde **en az 5–10 yıl** saklanır.
