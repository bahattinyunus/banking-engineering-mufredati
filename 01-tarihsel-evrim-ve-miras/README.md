# Modül 01: Bankacılık Sistemlerinin Tarihsel Evrimi ve Miras (PACB-101)

> **Hafta:** 1 – 2 · **Tahmini Süre:** 8–10 Saat · **Ön Koşul:** Temel yazılım mimarisi ve SQL bilgisi

---

## 🎯 Öğrenme Kazanımları
Bu modülü tamamlayan öğrenci:
1. Mainframe/COBOL sistemlerinin donanımsal `COMP-3` ondalık matematiğini ve CICS/Batch çalışma modelini açıklar.
2. İlişkisel veritabanı (PL/SQL) ve ESB/SOA döneminin hangi problemleri çözdüğünü, neden ölçeklenme darboğazına dönüştüğünü analiz eder.
3. Monolitik çekirdek bankacılık sistemlerini sıfır kesintiyle modernize etmek için **CDC Offloading**, **Strangler Fig** ve **Parallel Run** desenlerini uygular.
4. PSD2 / TCMB ÖHVPS Açık Bankacılık standartlarını ve **FAPI 2.0** (mTLS, PAR, JWS) güvenlik mimarisini tasarlar.

---

## 📚 Ders Akışı
1. [1950–1980: Mainframe, COBOL ve Batch Çağı](./1950-1980-mainframe-ve-cobol.md)
2. [1980–2010: İlişkisel Veritabanları, PL/SQL ve SOA](./1980-2010-iliskisel-veritabani-ve-soa.md)
3. [2010–2025: Mikroservisler, Olay Akışı ve Açık Bankacılık](./2010-2025-mikroservis-ve-acik-bankacilik.md)

---

## 🔬 Gerçek Dünya Vaka Analizi: 2018 TSB Bank Göç Krizi
Birleşik Krallık'ta TSB Bank, eski Lloyds çekirdek sisteminden yeni çekirdek platforma tek seferde (**Big Bang Cutover**) geçiş yaptığında 1.9 milyon müşteri günlerce hesaplarına erişemedi; bazı müşteriler başka kişilerin hesap bakiyelerini gördü. Krizin doğrudan maliyeti **330 milyon £** ve CEO istifasıyla sonuçlandı.
* **Tartışma:** Bu geçiş *Parallel Run + Strangler Fig* ile yapılsaydı hangi 3 kontrol noktası felaketi erken yakalardı?

---

## 🛠️ Modül Ödevi (Mimari Tasarım)
**Senaryo:** Günde 40 milyon bakiye sorgusu alan bir bankanın Oracle PL/SQL çekirdeği mobil trafik nedeniyle %95 CPU'ya ulaştı; ancak çekirdek hemen kapatılamıyor.
* **Görev:** Debezium CDC + Apache Kafka + Redis/PostgreSQL Okuma Replikası kullanarak çekirdekten okuma yükünü %80 düşürecek bir **Read-Offloading + Strangler Fig** mimari diyagramı (Mermaid) ve 1 sayfalık göç risk planı hazırlayın.

---

## ❓ Kendini Sına & Mülakat Soruları
1. *"Bankalar neden hâlâ COBOL/Mainframe kullanıyor?"* sorusuna teknik (I/O, BCD, availability) gerekçelerle nasıl yanıt verirsiniz?
2. ESB mimarisinin *"Akıllı Borular, Aptal Uç Noktalar"* tuzağı nedir? Kafka mimarisi bunu nasıl tersine çevirir?
3. Standart OAuth 2.0 neden Açık Bankacılık (ÖHVPS/PSD2) için yetersizdir? mTLS Certificate-Bound Access Token hangi saldırıyı engeller?
