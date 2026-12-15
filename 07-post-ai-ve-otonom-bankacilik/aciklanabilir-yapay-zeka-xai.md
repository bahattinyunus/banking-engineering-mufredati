# Açıklanabilir Yapay Zeka (XAI) ve Model Yönetişimi

> *"Bir müşterinin kredi başvurusu reddedildiğinde veya hesabı fraud şüphesiyle bloke edildiğinde, BDDK müfettişine 'Yapay zeka kara kutusu 0.87 skor üretti' diyemezsiniz."*

---

## 1. Finansal AI'da Neden Açıklanabilirlik Zorunludur?

Avrupa Birliği **EU AI Act** (kredi skorlamayı **Yüksek Riskli AI — High-Risk AI** sınıfına alır), ABD **ECOA / SR 11-7** ve Türkiye'de **BDDK / KVKK** düzenlemeleri, müşteriyi etkileyen otomatik kararlarda üç temel hak tanır:
1. **Gerekçe Hakkı (Adverse Action Notice):** Müşteri kredisinin neden reddedildiğini anlaşılır, somut faktörlerle bilme hakkına sahiptir.
2. **Ayrımcılık Yasağı (Fairness & Bias Audit):** Model cinsiyet, yaş, yerleşim yeri veya bunların dolaylı vekil değişkenleri (proxy variables) üzerinden ayrımcılık yapmadığını istatistiksel olarak kanıtlamak zorundadır.
3. **İtiraz ve İnsan Müdahalesi:** Müşteri otomatik karara itiraz edip bir insan uzman tarafından incelenmesini talep edebilir.

---

## 2. Üretimde Kullanılan XAI Teknikleri

| Teknik | Kullanım Alanı | Bankacılıktaki Çıktısı |
| :--- | :--- | :--- |
| **SHAP (SHapley Additive exPlanations)** | Kredi Skorlama, Fraud (XGBoost / LightGBM) | Her özelliğin karara sayısal katkısı (ör. *"Kredi kullanım oranı %85 → -42 puan"*) |
| **LIME** | Karmaşık derin öğrenme / metin modelleri | Tekil bir karar etrafında yerel doğrusal açıklama |
| **Counterfactual Explanations** | Müşteriye aksiyon önerisi | *"Kredi kartı borcunuzu 15.000 TL azaltırsanız başvurunuz onaylanacaktır."* |
| **Monotonicity Constraints** | Regüle kredi modelleri | Gelir arttıkça kredi skorunun asla düşmemesini matematiksel olarak zorunlu kılmak |

---

## 3. Denetlenebilir AI Karar Kaydı (Decision Audit Schema)

Her AI tabanlı kredi, fraud veya ajan kararı, aradan 5 yıl geçse bile birebir yeniden üretilebilecek (**Reproducible Decisioning**) biçimde kaydedilmelidir:

```json
{
  "decision_id": "dec_01945f2c-8a1b-7c3d-9e4f-1a2b3c4d5e6f",
  "timestamp_utc": "2026-12-15T12:45:10.421Z",
  "trace_id": "4bf92f3577b34da6a3ce929d0e0e4736",
  "model_registry": {
    "model_name": "retail-credit-risk-v4",
    "model_version": "4.2.1",
    "artifact_sha256": "e3b0c44298fc1c149afbf4c8996fb924..."
  },
  "decision": "DECLINED",
  "probability_default": 0.184,
  "threshold_applied": 0.150,
  "top_reason_codes": [
    { "code": "RC_HIGH_DTI", "feature": "debt_to_income_ratio", "shap_impact": +0.062 },
    { "code": "RC_RECENT_DELINQUENCY", "feature": "days_past_due_12m", "shap_impact": +0.041 }
  ],
  "human_override": null
}
```

---

## 4. Model Risk Yönetimi (MRM) ve Canlı İzleme

Bankacılıkta bir AI modeli yayına alındıktan sonra işi bitmez; sürekli izlenir:
* **Data Drift & Concept Drift:** Enflasyon veya faiz şoklarında müşteri harcama kalıpları değişir; modelin **PSI (Population Stability Index)** değeri `0.25`'i geçerse otomatik alarm üretilir ve model yeniden doğrulamaya alınır.
* **Champion / Challenger Mimarisi:** Yeni model önce canlı trafiğin %100'ünde **gölge modda (Shadow Mode)** koşar; kararları müşteriye yansıtılmadan mevcut şampiyon modelle karşılaştırılır.
* **OpenTelemetry Entegrasyonu:** Bir ödeme veya kredi isteğinin API Gateway → AI Model → Guardrail → Core Ledger yolculuğu tek bir `trace_id` ile uçtan uca bağlanır.
