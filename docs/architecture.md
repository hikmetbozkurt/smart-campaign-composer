# Sistem Mimarisi

**Durum:** Kesinleşti (25 Aralık 2026). Bu dosya hedef mimariyi anlatır; servisler adım adım eklenir, hazır olanlar `README.md` dosyasındadır. Admin'in onayladığı kararlar `DECISIONS.md` dosyasındadır.

**Kaynaklar:** `docs/case.md` ve Admin'in 24 Aralık 2026'da ilettiği değerlendirme kriterleri.

**Ayrıntılar:** AI katmanı `docs/llm-design.md`, API sözleşmesi `docs/api.md`.

## 1. Özet

Pazarlamacı brief yazar. Claude, JSON olarak bir segment kuralı ve mesaj içeriği önerir. Backend ikisini de doğrular, insan onaylar, worker'lar mesajları PostgreSQL'deki kuyruktan mock provider'a gönderir, dashboard durumu canlı gösterir.

Tasarımın dayandığı dört ilke:

1. **LLM yalnızca öneri üretir.** Veritabanına, kullanıcı verisine veya gönderime erişimi yoktur.
2. **Kural backend'dedir.** Onay, izin, limit ve tek gönderim arayüze bırakılmaz.
3. **Tek doğruluk kaynağı PostgreSQL'dir.** Kampanya, kuyruk ve hız sınırı aynı veritabanında, aynı transaction'larla yönetilir.
4. **Sonucu bilinmeyen gönderim ayrı bir durumdur.** "Başarısız" diye gösterilmez.

## 2. Servisler

```mermaid
flowchart LR
  browser[Tarayıcı] --> web[web: nginx + Vue]
  web -->|/api, SSE| api[api: Go]
  api -->|LLM arayüzü| llm[Claude API veya mock LLM]
  api --> db[(PostgreSQL)]
  worker[worker x2: Go] --> db
  worker -->|HTTP + Idempotency-Key| provider[mockprovider: Go]
  provider --> pdb[(mock_provider şeması)]
  setup[setup: migration + seed] --> db
```

| Servis | Sorumluluk | Yapmadığı |
| --- | --- | --- |
| `web` | Vue dosyalarını sunar, `/api` isteklerini ve durum kartı için `/readyz` adresini iletir (tek origin, CORS yok) | İş kuralı |
| `api` | Kampanya, LLM üretimi, doğrulama, önizleme, onay, canlı durum | Mesaj göndermez |
| `worker` | Kuyruktan alır, hız sınırına uyar, gönderir, tekrar dener | HTTP API sunmaz (yalnızca health ve metrics) |
| `mockprovider` | Gerçek provider'ı taklit eder: hata, gecikme, 429, kopan bağlantı | Uygulama tablolarına erişmez |
| `setup` | Migration ve seed'i bir kez çalıştırır, sonra kapanır | Sürekli çalışmaz |
| `postgres` | Kalıcı veri, kuyruk, hız sınırı | |

`api`, `worker`, `mockprovider` ve `setup` aynı Go modülündedir, ayrı komutlardır. Mock LLM ayrı servis değildir; `api` içindeki LLM arayüzünün ikinci implementasyonudur.

## 3. Kullanıcı akışı

1. **Brief:** `api` kampanyayı kaydeder.
2. **Kitle:** LLM segment kuralı üretir. Backend doğrular, parametreli SQL'e çevirir, kitleyi kaydeder ve kanal başına kişi sayısını döner. Arayüz, brief'te kurala dönüşen sözlerin altını çizer.
3. **İçerik:** LLM çıktısı ekrana akar. Akış bitince tam JSON doğrulanır; doğrulanana kadar onay düğmesi kapalıdır.
4. **Önizleme ve düzenleme:** Pazarlamacı metni gerçek alıcı örnekleriyle görür ve düzenler. Her kayıtta metin bütün uygun alıcılar için yeniden doğrulanır (bölüm 4.3).
5. **Onay:** Pazarlamacı hemen gönderir veya tarih seçer. Tek transaction'da kampanya onaylanır ve alıcı başına gönderim satırları oluşur.
6. **Gönderim ve takip:** Worker'lar gönderir, dashboard SSE ile saniyede bir güncel sayıları alır.

Kitle ve içerik ayrı isteklerdir ama arayüz ikisini tek tıkla art arda çalıştırır. Böylece biri başarısız olursa yalnızca o yeniden denenir. Brief ekranında hazır örnek brief'ler bulunur.

**Segment yanlışsa** pazarlamacı koşulun değerini (gün, şehir gibi) değiştirir veya koşulu siler; Claude yeniden çağrılmaz. Yeni koşul için brief'i değiştirip yeniden üretir. Değişen kural aynı backend doğrulamasından geçer, kitle sayısı ve limit raporu yeniden hesaplanır. Son koşul silinemez; kural yanlışlıkla "herkes" olamaz.

**Kanal seçimi:** SMS ve email açık gelir. Pazarlamacı onaydan önce birini kapatabilir, en az biri açık kalmalıdır. Kapalı kanal için limit kontrolü yapılmaz ve gönderim satırı oluşmaz.

## 4. AI katmanı

Mimariyi bağlayan kararlar burada; prompt ve JSON şema `docs/llm-design.md` içindedir.

### 4.1 Segment kuralı

Claude SQL değil, kapalı bir listeden seçilmiş koşullar üretir. Örnek brief'in karşılığı:

```json
{
  "outcome": "segment",
  "conditions": [
    { "field": "city", "operator": "in", "values": ["İstanbul"] },
    {
      "event": "cartAdded",
      "operator": "latestWithoutSubsequentEvent",
      "subsequentEvent": "purchase",
      "days": 30
    }
  ],
  "unsupportedRequests": []
}
```

- **Koşullar VE ile bağlanır.** "İstanbul veya Ankara" `in` ile ifade edilir. Farklı alanlar arasında VEYA desteklenmez; Claude bunu `unsupportedRequests` içinde bildirir, arayüz gösterir. Neden: Claude'un yapılandırılmış çıktısı özyinelemeli şema desteklemiyor ve düz liste daha kolay doğrulanıyor.
- **Sınır:** En fazla 10 koşul.
- **Alanlar:** şehir, son sepete ekleme, son satın alma, satın alma sayısı, toplam harcama, kayıt tarihi. Satın alma sayısı ve toplam harcama bütün geçmişi kapsar.
- **Şehir listesi** `users` tablosundaki şehirlerdir; listede olmayan şehir reddedilir.
- **Gün** 24 saattir; tam sınırdaki kayıt aralığa dahildir. Hesaplama anından sonraki tarihli kayıt sayılmaz.
- **`notWithinDays`** hiç satın almamış kişiyi de kapsar.
- **`outcome`** üç değer alır: `segment`, `allUsers`, `needsClarification`. Boş koşul listesi "herkes" sayılmaz, reddedilir. `allUsers` arayüzde belirgin uyarı çıkarır.
- **Kuralın okunur açıklamasını backend üretir**, Claude değil. Böylece insan, gerçekten çalışacak kuralı görür.

#### Terk edilmiş sepet

`latestWithoutSubsequentEvent` önceden tanımlı bir operatördür. Kişinin **en son** sepete eklemesi verilen gün aralığındaysa ve ondan sonra satın alması yoksa kişi kitleye girer.

| Senaryo | Dahil |
| --- | --- |
| 20 gün önce satın alma, 5 gün önce sepete ekleme | Evet |
| 5 gün önce sepete ekleme, 2 gün önce satın alma | Hayır |
| 10 gün önce sepete ekleme, 8 gün önce satın alma, 3 gün önce tekrar sepete ekleme | Evet |
| 31 gün önce sepete ekleme, satın alma yok | Hayır |
| Hiç sepete ekleme yok | Hayır |

- **Sıra:** `(occurred_at, id)`. İki event aynı andaysa artan `id` belirler, sonuç her zaman aynıdır.
- **Satın alma:** Herhangi bir ürün sayılır; sepetteki ürünle eşleştirme yapılmaz.
- Bu beş senaryo ve eşit zaman durumu hem entegrasyon testine hem eval setine girer. Sorgu bu senaryolarla PostgreSQL 18.7 üzerinde denendi, sonuçlar tabloyla aynı.

### 4.2 Doğrulama zinciri

| Adım | Kontrol | Başarısızsa |
| --- | --- | --- |
| 1 | `stop_reason` (ret, kesilme, şemaya uymama) | Çıktı atılır |
| 2 | JSON şeması, bilinmeyen alan yok | Hata Claude'a geri verilir, en fazla 2 tekrar |
| 3 | Alan ve operatör uyumu, gün aralığı, şehir listesi | Aynı |
| 4 | İçerik: alanlar dolu, yalnızca izinli değişkenler | Aynı |
| 5 | İçerik: karakter limiti, bütün uygun alıcılar için | **Tekrar üretilmez.** Metin gösterilir, onay kilitlenir (4.3) |
| 6 | 1-4. adımlarda tekrar hakkı bitti | Açık hata; kampanya taslak kalır, içerik elle de yazılabilir |

Claude API uzunluk sınırını şemada uygulamıyor, bu yüzden 5. adım backend'de zorunlu. Aşımı baştan azaltmak için prompt'a her değişkenin kitledeki en uzun karakter sayısı verilir; isimlerin kendisi verilmez.

### 4.3 Karakter limiti ve onay kilidi

Bir tek uygun alıcıda bile kişiselleştirme sonrası limit aşılırsa kampanya onaylanamaz.

```text
⚠ Kampanya onaylanamıyor

SMS                          Email konusu
Kontrol edilen alıcı   850   Kontrol edilen alıcı  1.020
Limiti aşan alıcı       12   Limiti aşan alıcı         3
En uzun mesaj    174 / 160   En uzun konu        84 / 80
Kısaltılması gereken    14   Kısaltılması gereken      4

[İçeriği Düzenle]            [Onayla ve Gönder 🔒]
```

- Metin otomatik kısaltılmaz, alıcı otomatik dışlanmaz, Claude kendiliğinden yeniden yazmaz. Kararı pazarlamacı verir.
- Rapor üretimden sonra, her düzenlemede ve onayda aynı backend koduyla hesaplanır.
- Onay isteği arayüz atlanarak gelse de reddedilir (422 ve aynı rapor). Hiçbir gönderim satırı oluşmaz.
- "Uygun alıcı", segmente uyan ve o kanalda izni olan kişidir. "Karakter" Unicode karakteridir; `ş` bir karakter sayılır.

### 4.4 Onayı engellemeyen uyarılar

Bunlar kesin hata değil, insanın bakması gereken işaretlerdir. Onay düğmesinin yanında görünür, onayı kilitlemez.

| Uyarı | Ne zaman |
| --- | --- |
| Benzer kampanya | Son 24 saatte (config) aynı kural ve aynı metinle onaylanmış, iptal edilmemiş başka kampanya varsa |
| Brief'te olmayan sayı | Metinde, brief'te geçmeyen bir sayı varsa (örneğin %30 yerine %50) |
| Brief'te olmayan link | Metinde, brief'te geçmeyen bir link varsa |

- **Benzer kampanya** için onayda kuralın ve açık kanallardaki metnin parmak izi saklanır. Biraz değişmiş metin farklı sayılır; koşulların ve şehirlerin sırası fark etmez. Neden engel değil: aynı kampanyayı bilerek yeniden göndermek geçerli bir istektir.
- **Sayı kontrolü** yaklaşıktır. Brief'te "yüzde otuz" yazıp metinde "%30" geçerse boşuna uyarır; brief'teki "30 gün" yüzünden yanlış bir "%30"u kaçırabilir. Bu yüzden engellemez.

### 4.5 Stream ve yapılandırılmış çıktı birlikte

Claude tek bir JSON üretir (`smsBody`, `emailSubject`, `emailBody`). Backend gelen parçalardan alan metnini ayıklayıp ekrana iletir, sonunda tam JSON'u doğrular. Şema veya değişken hatasında arayüze "yeniden üretiliyor" event'i gider ve metin temizlenir. Limit aşımında metin ekranda kalır, onay kilitlenir.

**Elenen:** Her alan için ayrı düz metin çağrısı. Akış kolaylaşır ama JSON şartı bozulur ve üç çağrı gerekir.

### 4.6 Prompt injection

Brief güvenilmeyen girdidir. Prompt'ta veri olarak ayrılır, ama güvenlik buna dayanmaz. Asıl sınırlar:

- Claude'a araç, veritabanı erişimi, secret veya kullanıcı verisi verilmez. Yalnızca brief, alan listesi ve şehir listesi gider.
- Çıktı kapalı şemaya ve izinli listeye uymak zorundadır; değerler SQL'e parametre olarak girer.
- İzin filtresini kural değil backend ekler. Kuralda izin alanı yoktur, dolayısıyla brief bunu kapatamaz.
- İçerik arayüzde düz metin basılır, email de düz metindir.
- Brief en fazla 1.000 karakterdir.

**Kalan risk:** Brief, yanlış bir kitle veya uygunsuz metin ürettirebilir. Bunu insan onayı yakalar.

### 4.7 Token maliyeti

- Müşteri verisi prompt'a girmez; büyük veritabanı token sayısını artırmaz.
- Elle düzeltme, limit aşımı ve onay Claude çağırmaz.
- Aynı brief yeniden gelirse kayıtlı ve doğrulanmış cevap kullanılır. Kayıt anahtarı brief ile birlikte model, effort, prompt sürümü ve şema sürümünü de içerir; biri değişince eski cevap kullanılmaz. Eşleşme birebirdir; benzer brief'ler farklı kitle isteyebilir. Pazarlamacı "yeniden üret" derse kayıt atlanır.
- Model ve effort config'tedir; daha ucuzu ancak eval sonucuna bakılarak seçilir.

### 4.8 Mock LLM ve eval

- **Seçim:** `ANTHROPIC_API_KEY` boşsa mock LLM, doluysa Claude kullanılır. Hangisinin çalıştığı arayüzde yazar.
- **Mock LLM** brief'ten şehir, gün, indirim gibi bilgileri basit kurallarla çıkarır ve ham JSON parçaları döner. Böylece ayıklama ve doğrulama kodu testte de gerçekten çalışır.
- **Claude istemcisi** sahte bir HTTP sunucusuna karşı test edilir (stream, 429, ret, kopma).
- **Eval seti:** Yaklaşık 20 brief ve beklenen sonuç; belirsiz ve injection içeren örnekler dahil. Kural, JSON metniyle değil sabit seed üzerinde seçtiği kişilerle karşılaştırılır; aynı kitle farklı yazılabilir. Birebir eşleşme başarı sayılır, fark varsa precision ve recall raporlanır. İçerikte limit, değişken ve indirim oranı kontrol edilir.
- **Dürüstlük notu:** Eval mock ile çalışınca yalnızca düzeneği doğrular. Claude'un doğruluğu ancak gerçek key ile ölçülür; yapılırsa çıktısı repoya eklenir.

## 5. Veri modeli

| Tablo | Önemli alanlar | Kısıt |
| --- | --- | --- |
| `users` | ad, soyad, email, telefon, şehir, kayıt tarihi | email ve telefon unique |
| `channel_consents` | kullanıcı, kanal, izin var mı, değişim zamanı | PK (kullanıcı, kanal) |
| `user_events` | artan `id`, kullanıcı, tür (sepete ekleme, satın alma), tutar, zaman | |
| `campaigns` | ad, brief, `version`, segment kuralı (JSONB), içerik, açık kanallar, parmak izi, `approved_at`, `scheduled_at` | en az bir açık kanal; onaylıysa kural ve açık kanalların metni dolu |
| `campaign_audience` | kampanya, kanal, kullanıcı (önizlenen kitle) | PK (kampanya, kanal, kullanıcı) |
| `deliveries` | kampanya, kullanıcı, kanal, adres ve metin (dondurulmuş), durum, `status_changed_at` (trigger yazar), `next_attempt_at`, lease bilgisi | **unique (kampanya, kullanıcı, kanal)** |
| `delivery_attempts` | gönderim, deneme no, sonuç, HTTP kodu, `Retry-After`, süre | unique (gönderim, deneme no) |
| `channel_limits` | kanal, `next_slot_at`, `paused_until` | PK (kanal) |
| `llm_responses` | anahtar (hash), doğrulanmış cevap, oluşma zamanı | PK (anahtar) |
| `mock_provider.messages` | `Idempotency-Key`, provider mesaj no, kanal, adres, metin | PK (key); uygulama tablolarına bağ yok |

Migration'lar `backend/migrations/` içindedir, yalnızca ileri gider.

- **Kimlikler:** `campaigns` ve `deliveries` UUIDv7, `users` ve `user_events` sayıdır. UUID, veritabanı sıfırlansa da aynı `Idempotency-Key` değerinin tekrar üretilmesini önler.
- **`channel_limits`** satırlarını migration oluşturur; bunlar seed verisi değildir.
- **`delivery_attempts.outcome`** boşsa worker sonucu yazamadan durmuştur; mesaj gitmiş olabilir.
- **İzin satırı yoksa** izin yok sayılır.

`deliveries` hem kuyruk hem durum kaydıdır. Bekleyen ve gönderilmekte olan satırlar için iki kısmi index kullanılır; bitmiş satırlar kuyruğu yavaşlatmaz.

**Segment index'leri:** `user_events (user_id, event_type, occurred_at DESC, id DESC)` ve `users (city)`. 500 bin kullanıcı ve 2 milyon event ile PostgreSQL 18.7'de denendi: terk edilmiş sepet sorgusu index'siz 15 saniyede bitmedi, index'lerle 100 ms'nin altında sürdü.

**Kampanya durumu:** Yalnızca `draft`, `approved` ve `cancelled` saklanır. "Zamanlandı", `scheduled_at` gelecekteyse; "gönderiliyor" ve "tamamlandı", açık gönderim kalıp kalmadığından hesaplanır; iki kayıt birbiriyle çelişemez.

**Gönderim durumu:**

```mermaid
stateDiagram-v2
  [*] --> queued
  queued --> sending: worker aldı
  sending --> queued: geçici hata, tekrar denenecek
  sending --> sent: provider kabul etti
  sending --> failed: kalıcı hata veya hak bitti
  sending --> skipped: izin geri çekildi
  queued --> skipped: zamanlanmış kampanya iptal edildi
  sending --> unknown: sonuç öğrenilemedi
```

## 6. Güvenilirlik

### 6.1 Onay

`api` kampanya satırını kilitler, sürümü kontrol eder, kitleyi belirler, metinleri kişiselleştirir ve bütün gönderim satırlarını aynı transaction'da yazar.

**Kitle onayda yalnızca daralabilir.** Segment hesaplanınca seçilen kişiler kanal başına `campaign_audience` tablosuna yazılır; pazarlamacının gördüğü sayı budur. Onayda bu listeden yalnızca hâlâ kurala uyan ve izni olanlar kalır. Önizlemeden sonra kurala uyan veya izin veren kişi eklenmez. Kontrol saati kilit alındıktan sonra okunur; onay sırada beklerken satın alan kişi de çıkar.

- Çıkan kişi sayısı onay sonucunda gösterilir. Açık kanallardaki mesajlarından en az birini kaybeden kişi sayılır.
- Taslak uzun süre beklediyse pazarlamacı "kitleyi yenile" ile listeyi güncel veriyle yeniden hesaplar. Claude çağrılmaz, `version` artar ve yeni sayı görülmeden onay verilemez.
- Onaydan sonra liste silinir; kalıcı kayıt `deliveries` tablosudur.

- Aynı onay ikinci kez gelirse mevcut sonuç döner, yeni satır oluşmaz.
- İçerik başka sekmede değiştiyse sürüm uyuşmaz, 409 döner.
- Yarım kalmış onay olamaz: ya hepsi kuyruktadır ya hiçbiri.
- Kitle boşsa veya bir alıcıda limit aşılıyorsa onay reddedilir (bölüm 4.3).

### 6.2 Tek gönderim

Üç katman birlikte çalışır:

1. **Veritabanı:** Unique kısıt, aynı kişi ve kanal için ikinci satırı engeller.
2. **Worker:** `FOR UPDATE SKIP LOCKED` ile iki worker aynı satırı alamaz. Her alışta süreli lease ve yeni bir token verilir; eski token ile sonuç yazılamaz, gönderimden hemen önceki son kontrol de token'ı doğrular. Worker çökerse lease dolunca iş devralınır.
3. **Provider:** Gönderim id'si `Idempotency-Key` olarak gider ve her denemede aynıdır.

**Provider kabul etti ama yanıt kayboldu:** Worker bunu "sonuç belirsiz" sayar ve aynı key ile tekrar dener. Provider mesajı yeniden göndermez, ilk yanıtı döner. Haklar bitene kadar yanıt alınamazsa durum `unknown` olur.

**Sınır:** Bu garanti provider'ın idempotency desteğine dayanır. Desteklemeyen bir provider'da ağ üzerinden kesin tek gönderim mümkün değildir; orada belirsiz sonuçta tekrar denememek, mükerrer yerine eksik gönderimi seçmek gerekir.

### 6.3 İzin

İzin iki kez kontrol edilir: onayda kitle oluşurken ve her denemeden hemen önce, hız sınırı beklemesi bittikten sonra. İkinci kontrol iki adımdır: deneme kaydedilirken ve provider bağlantısı hazır olduktan sonra, mesajın gövdesi yazılmadan hemen önce. İzin çekildiyse, kanal durduysa veya son kontrol zamanında yanıt vermediyse deneme silinir, mesaj kuyruğa döner.

- Onaydan sonra izin çekilirse gönderim `skipped` olur, nedeni kaydedilir.
- Önceki deneme belirsizse yeniden gönderilmez, durum `unknown` kalır; mesaj gitmiş olabilir.
- **Kalan pencere:** Son sorgunun okuması ile gövdenin yazılması arasında çekilen izin o mesajı durduramaz; 429 molası için de aynısı geçerlidir. Bağlantı kurma süresi bu pencereye girmez. Sorgunun yanıtı en fazla `FINAL_CHECK_TIMEOUT` (100 ms) beklenir, üst sınırı bu belirler; yanıttan sonra yalnızca gövdenin yazılması kalır. Sıfıra inmez, çünkü veritabanı ile provider tek transaction paylaşamaz.
- **Sınır:** Gövdeden önce başlıklar yola çıkmış olabilir. Gövdesi yarım kalan isteği provider mesaj olarak kabul edemez.

### 6.4 Hız sınırı

Kanal başına tek satır (`channel_limits`), bütün worker'lar için sıradaki gönderim zamanını tutar. Worker aldığı iş kadar ardışık slot ayırır ve her mesajı kendi slotunda yollar. Kuyruktan tek seferde en fazla 10 mesaj alır (config) ve son slotu gelince yenilerini ister. Worker sayısı artınca toplam hız değişmez.

- **Varsayılan hız saniyede 90.** Slotlar tam 100'e ayarlanırsa ağ gecikmesi mesajları sıkıştırıp sınırı aşabilir. 100 ms'den fazla geciken slot kullanılmaz: mesaj deneme sayılmadan kuyruğa döner ve yeni slot alır. Gecikme, veritabanı yanıtının yolda geçirdiği süre de sayılarak ölçülür.
- **429 önceden ayrılmış slotları da durdurur.** 429 alan worker `paused_until` değerini yazar. Her worker, slotu gelince ve isteği yollamadan hemen önce bu değeri okur; mola varsa slotunu kullanmaz, mesajı mola sonuna bırakır ve sonra yeni slot alır. Yeni slotlar mola bitmeden verilmez. Yalnızca 429 yazıldığı anda ağa çıkmış istekler geri çağrılamaz.
- **HTTP istemcisinin otomatik tekrarı kapalıdır.** Go, `Idempotency-Key` taşıyan isteği kopan bağlantıda kendiliğinden yeniden yollar ve hız sınırını atlar. İstek gövdesi yeniden okunamaz verilir (`GetBody = nil`); bütün tekrarlar kuyruktan geçer.
- SMS ve email ayrı sınıra ve ayrı worker havuzuna sahiptir; biri durursa diğeri devam eder.
- Mock provider da 100'ü bağımsız uygular ve aşımda 429 döner.

### 6.5 Hata ve retry

| Yanıt | Anlamı | Davranış |
| --- | --- | --- |
| 2xx | Kabul edildi | `sent` |
| 429 | Kabul edilmedi, hız aşıldı | Bütün kanal `Retry-After` kadar, bu değer yoksa normal bekleme kadar durur; deneme hakkı harcanmaz. Mesajın kendi süresi dolmuş olsa da kanal durur |
| Bağlantı hiç kurulamadı (reddedildi, DNS hatası) | Provider'a kesin ulaşmadı | Artan bekleme ve jitter; en fazla 5 deneme |
| 5xx, bağlantı kurulduktan sonra timeout veya kopma | Sonuç belirsiz | Aynı key ile, artan bekleme ve jitter; en fazla 5 deneme |
| 409 | Aynı key hâlâ işleniyor, sonuç belirsiz | Aynı key ile, artan bekleme ve jitter; 5 denemeye sayılır |
| 3xx ve diğer 4xx | Kalıcı hata | Tekrar yok: `failed`, önceki deneme belirsizse `unknown` |

- **Bekleme** 2 saniyeden başlar, her hatada ikiye katlanır, en fazla 1 dakikadır (config). Bunun yarısı sabit, yarısı rastgeledir. 5 deneme böylece 15 ile 30 saniye arasına yayılır.
- **`Retry-After`** saniye veya HTTP tarihi olabilir. Tarih, yanıttaki `Date` header'ına göre hesaplanır; saat farkı sonucu bozmaz. Eksik, geçersiz veya geçmişteyse normal bekleme uygulanır.
- Bekleme hiçbir zaman `Retry-After` değerinden kısa olmaz. Her gönderimin bir son tarihi vardır (varsayılan 1 saat); süre buna sığmıyorsa erken denemek yerine gönderim sonlandırılır. Son tarih yalnızca tekrarları sınırlar: worker'lar uzun süre kapalı kalsa da hiç denenmemiş mesaj ilk denemesini alır.
- Haklar veya süre bittiğinde, herhangi bir denemenin sonucu belirsiz kaldıysa durum `unknown` olur. Hiçbir deneme provider'a ulaşmadıysa veya hepsi kesin reddedildiyse `failed` olur.
- **Sonucu yazılmamış deneme** (worker çöktü) belirsiz sayılır ve hakkı harcar. Beşinci denemede çöken işi devralan worker yeniden göndermez, durum `unknown` olur.
- Sınır, mesaj gövdesinin yazılmaya başlayıp başlamadığıdır. HTTP istemcisi gövdeyi ancak bağlantı hazırken okur. Başladıysa ihtiyatlı davranılır ve sonuç belirsiz sayılır.
- Kapanışta worker yeni iş almaz, süren istekleri bitirir, göndermediklerini kuyruğa bırakır.
- **`status_reason`** son durumun nedenidir: `consentWithdrawn`, `attemptsExhausted`, `deadlineExceeded` veya `rejected`.

### 6.6 Kanıt

Bu bölümün çekirdek SQL'i ve HTTP davranışı 25 Aralık 2026'da atılacak bir prototiple PostgreSQL 18.7 üzerinde denendi: 3 worker, 1348 alıcı, 8 eşzamanlı onay, 429, 503, kopan yanıt ve yanıttan sonra çöken worker'lar. Aşağıdaki sonuçlar düzeltilmiş sürümün iki koşusundandır.

| Ölçüm | Sonuç |
| --- | --- |
| Başarılı olan onay | 1 (diğer 7'si "zaten onaylı") |
| Önizlemeden sonra izin verip kitleye giren kişi | 0 |
| Aynı mesajı iki kez alan kişi | 0 |
| İzinsiz gönderim | 0 |
| 429 molası sırasında çıkan istek | 0 (10 ve 15 molada) |
| 1 saniyedeki en yüksek çıkış / varış | 91 / 91 |

**Denemenin yakaladığı hata:** İlk sürümde varış saniyede 104'e çıktı. Neden, Go HTTP istemcisinin `Idempotency-Key` taşıyan isteği bağlantı kopunca hız sınırına sormadan kendiliğinden tekrarlamasıydı. Çözüm bölüm 6.4'tedir.

Prototip repoda değildir; aynı senaryoların kalıcı testleri `backend/cmd/worker/main_test.go` ve `backend/internal/adapter/postgres` içindedir, `make test` ile çalışır.

### 6.7 Zamanlanmış gönderim

Ayrı bir zamanlayıcı yoktur. Onayda oluşan satırların `next_attempt_at` değeri seçilen zamandır; worker'lar o ana kadar satırları görmez.

- **Kitle ve metin onay anında dondurulur.** İnsan ne onayladıysa o gider, limit raporu da geçerli kalır. İzin yine her denemeden hemen önce kontrol edilir.
- **Bedeli:** Onay ile gönderim arasında satın alma yapan kişi mesajı yine alır.
- **İptal:** Gönderim zamanı gelene kadar mümkündür ve geri alınmaz. Bekleyen satırlar tek transaction'da `skipped` olur, nedeni kaydedilir. Zaman geçtiyse 409 döner.
- **Zaman:** UTC saklanır, arayüz tarayıcının saat diliminde gösterir. Karşılaştırmada veritabanı saati kullanılır. Geçmiş tarih ve 30 günden ilerisi reddedilir.
- Bölüm 6.5'teki 1 saatlik son tarih, onaydan değil gönderim zamanından başlar.

## 7. Canlı takip ve gözlem

- **SSE:** `api` saniyede bir kampanyanın durum sayılarını ve kanal hızını tam olarak yollar. İzin nedeniyle atlananlar ayrı gösterilir. Bağlantı kopunca tarayıcı yeniden bağlanır ve ilk event ile günceldir; kaçan event sorunu yoktur. Proxy hata sayfası dönerse tarayıcı vazgeçer, bu durumda arayüz bağlantıyı kendisi yeniler.
- **İçerik üretimi** `POST` yanıtı olarak akar. `EventSource` kullanılmaz, çünkü otomatik yeniden bağlanma LLM'i tekrar çağırırdı.
- **`/healthz`** süreç ayakta mı, **`/readyz`** veritabanına erişiyor mu. LLM erişilemezse servis hazır sayılmaya devam eder; gönderim ondan bağımsızdır.
- Üç adres de `api` portunda açıktır (`127.0.0.1`). Worker'ların kendi adresleri yalnızca compose ağı içindedir.
- **Gönderim listesi** `id` sırasıyla gelir, bu sıra gönderim sürerken değişmez. Durum süzgeci seçiliyken liste kendiliğinden yenilenmez; yoksa satırlar kayar ve yanlış kişinin izni kapatılabilir.
- **`/metrics`** (Prometheus): Gönderimi her worker kendisi sayar, toplam Prometheus'ta alınır. Kuyruk ortak olduğu için yalnızca `api` ölçer. Veritabanı yoksa kuyruk ölçümü eksik gelir, diğerleri çalışır.

| Metrik | Servis | Anlamı |
| --- | --- | --- |
| `composer_deliveries_finished_total` | `worker` | Son duruma ulaşan mesajlar; `channel`, `status` |
| `composer_provider_attempts_total` | `worker` | Provider istekleri; `outcome="rateLimited"` 429'dur |
| `composer_delivery_retries_total` | `worker` | Kuyruğa geri dönen denemeler |
| `composer_provider_request_duration_seconds` | `worker` | Provider yanıt süresi |
| `composer_queue_waiting` | `api` | Kuyruktaki mesajlar |
| `composer_queue_oldest_wait_seconds` | `api` | Zamanı gelmiş en eski mesajın bekleme süresi |
| `composer_llm_request_duration_seconds` | `api` | Claude yanıt süresi; `result`: `answered` veya `failed` |
| `composer_llm_tokens_total` | `api` | Claude token sayısı; `direction`: `input` veya `output` |
| `composer_llm_invalid_answers_total` | `api` | Doğrulamadan geçmeyen LLM cevapları, mock dahil |

- Loglar yapılandırılmıştır; email, telefon, key ve mesaj metni içermez.

## 8. Klasör yapısı

```text
backend/
  cmd/            api, worker, mockprovider, setup
  internal/
    domain/       campaign, segment, content, delivery (saf kurallar)
    application/  kullanım senaryoları ve ihtiyaç duydukları interface'ler
    adapter/      postgres, claude, mockllm, provider, http, metrics
    platform/     config, log
  migrations/
  prompts/
frontend/
  src/            views, components, composables, services
  e2e/            Playwright testleri; arayüzün metinlerini ve linter ayarını kullanır
evals/            brief'ler ve beklenen sonuçlar
ai-sessions/      AI oturumlarının ham kayıtları
compose.yaml, compose.test.yaml, compose.e2e.yaml, compose.eval.yaml, Makefile
```

Bağımlılık içeriye doğrudur: `adapter` → `application` → `domain`. Yeni kanal, yeni bir kanal tanımı ve gönderici adaptörüdür.

## 9. Kurulum ve test

- **`.env` gerekmez.** Compose, `${ANTHROPIC_API_KEY:-}` ile varsa `.env` değerini alır, yoksa boş geçer. Diğer ayarların varsayılanı compose dosyasındadır.
- **Sıra:** `postgres` sağlıklı, sonra `setup` biter, sonra diğerleri başlar.
- **Seed:** 5.000 kullanıcı, sabit rastgelelik tohumu, tarihler kurulum gününe göre. Örnek brief her temiz kurulumda dolu bir kitle bulur (791 kişi; izinlilerden 591 SMS, 676 email). Tabloda kullanıcı varsa seed çalışmaz.
- **Mock provider hataları** normalde rastgeledir; testte istenen hata (örneğin "kabul et, sonra bağlantıyı kes") tek tek seçilir.
- **CI:** GitHub Actions her push'ta `make test` çalıştırır.
- **`make test`** her şeyi container içinde çalıştırır. Ana makinede yalnızca Docker ve `make` gerekir. İlk image derlemesi internet ister, testlerin kendisi istemez.

| Test katmanı | Kapsam |
| --- | --- |
| Birim | Segment doğrulama, limitler, `Retry-After`, durum geçişleri |
| Entegrasyon (gerçek PostgreSQL) | Sepet senaryoları, limit kilidi, çift onay, birden fazla worker, hız sınırı, izin çekme, kaybolan yanıt, worker çökmesi, zamanlama ve iptal |
| Frontend | Composable'lar, akış ve hata durumları |
| Uçtan uca (gerçek tarayıcı) | Brief'ten tamamlanan gönderime tam akış, limit kilidi, belirsiz brief, onaydan sonra izin çekme; mock LLM ve mock provider ile |

**Uçtan uca testler** `compose.yaml` içindeki servislerin aynısıyla, ayrı bir compose projesinde ve boş veritabanıyla çalışır. `compose.e2e.yaml` yalnızca şunları değiştirir: LLM key'i boştur, dış ağ ve portlar kapalıdır, mock provider'ın rastgele hataları kapalıdır. Hataları test seçer. Ekrandaki sayılar, mock provider'ın gerçekten kabul ettiği mesajlarla karşılaştırılır.

## 10. Kararlar

**Kesin** satırlarda tek makul seçenek gördüm; itiraz yoksa böyle ilerler. **Onaylandı** satırlarının ayrıntısı `DECISIONS.md` dosyasındadır.

| Karar | Seçim | Neden | Elenen | Durum |
| --- | --- | --- | --- | --- |
| Veritabanı | PostgreSQL 18 | Transaction, unique kısıt, satır kilidi, JSONB | MySQL: ek kazancı yok | Onaylandı |
| Kuyruk ve hız sınırı | PostgreSQL tabloları | Onay ve kuyruğa yazma tek transaction; hedef hız düşük | Redis, RabbitMQ: iki sistem arasında tutarlılık sorunu. River: gönderim durumu, lease ve limit yine bize kalır | Onaylandı |
| SMS 160 | İsim yerine konduktan sonra, en uzun alıcıya göre | Alıcının gördüğü metin sınırı aşmaz | Şablonu saymak: gerçek mesaj 160'ı geçebilir | Onaylandı |
| Terk edilmiş sepet | Son sepete eklemeden sonra satın alma yok | Yeniden sepete ekleyen eski müşteriyi de yakalar | "30 günde hiç satın alma yok": bu kişiyi kaçırır | Onaylandı |
| Limit aşımı | Onay kilitlenir, otomatik düzeltme yok | Gidecek metne insan karar verir | Otomatik kısaltma, alıcı dışlama, Claude'a yeniden yazdırma | Onaylandı |
| Segment düzeltme | Koşulun değerini değiştirme ve koşulu silme | Yanlış gün veya şehir, yeni AI çağrısı olmadan düzelir | Yalnızca brief: her düzeltme yeni üretim. Tam editör: daha çok arayüz ve test. Ham JSON: pazarlamacıya uygun değil | Onaylandı |
| Kanal seçimi | İkisi de açık gelir, onaydan önce kapatılabilir | "Sadece SMS" isteyen brief karşılanır | Hep iki kanal: bu brief yanlış gönderilir | Onaylandı |
| Bonus | CI ve zamanlanmış gönderim | CI temiz ortamda çalıştığını kanıtlar; kuyruk zamanlamayı zaten taşıyor | A/B ve dile göre içerik: çekirdekten zaman alır. Yalnızca CI: Admin zamanlamayı da istedi | Onaylandı |
| Frontend dili | TypeScript | API ve event tipleri derlemede kontrol edilir | JavaScript: daha az kurulum | Onaylandı |
| Süreçler | API ve worker ayrı, tek modül | Worker'lar çoğaltılabilir; uzun gönderim API'yi etkilemez | Tek süreç: eşzamanlılık gösterilemez. Mikroservis: gereksiz | Kesin |
| Canlı takip | SSE | Akış tek yönlü, yeniden bağlanma hazır | WebSocket: çift yön gerekmiyor | Kesin |
| Segment biçimi | Kapalı listeden düz koşullar | Doğrulanabilir, SQL üretmez | LLM'in SQL yazması: case yasaklıyor | Kesin |
| LLM modeli | Config'ten, varsayılan `claude-haiku-5-5` | Ucuz ve hızlı; eval yetmezse config'ten değişir | Opus 5.6, Sonnet 5.6: daha pahalı ve yavaş | Onaylandı |
| Kitle zamanı | Önizlemede kaydedilir, onayda yalnızca daralır | Pazarlamacının görmediği kişi eklenmez, uygunluğu biten kişi çıkar | Onayda baştan hesaplamak: görülmeyen kişi girer. Aynen dondurmak: arada satın alan kişi kalır | Onaylandı |

**Kütüphaneler (onaylandı):** Go'da `pgx`, `goose`, `anthropic-sdk-go`, Prometheus istemcisi; HTTP için standart kütüphane. Frontend'de Vue 3, Vite, Vitest, Playwright.

## 11. Ölçek

Bu tasarım birkaç bin alıcı ve saniyede 200 mesaj içindir. Büyürse sırayla değişecekler:

1. **Çok müşteri:** Segment sorgusunu veritabanı index'lerle çalıştırır, Claude müşteri görmez. Şehir dışındaki koşullar yavaşlarsa onlara da index eklenir.
2. **Büyük kitle:** Onay transaction'ı uzar. Satırlar parça parça, arka planda oluşturulur.
3. **Canlı sayılar:** Her saniye sayım yerine artan sayaç tutulur.
4. **Yüksek hız:** PostgreSQL kuyruğu darboğaz olursa mesaj kuyruğuna geçilir. Gönderim kaydı PostgreSQL'de kalır.

## 12. Kapsam dışı ve bilinen sınırlar

- **Giriş ve yetki yok.** Case istemiyor; portlar yalnızca `127.0.0.1` üzerinde açılır. Başka bir sitenin, kullanıcının tarayıcısı üzerinden istek göndermesini `api` engeller: adres `ALLOWED_HOSTS` içinde olmalı, istek aynı siteden gelmelidir. Gerçek üründe onaylayan kişi kaydedilmelidir.
- **SMS parçaları:** `ş`, `ğ`, `ı` gibi harfler gerçek operatörde mesajı UCS-2'ye çevirir ve tek SMS 70 karaktere iner. Case 160 karakter dediği için kural 160'tır.
- **Model değişirse** parametreleri, fiyatı ve Anthropic'in veri saklama şartı yeniden kontrol edilir. Örneğin Opus 5.6, 30 günlük veri saklama ister.
- **Bonuslar:** Zamanlanmış gönderim çekirdek akış bitince yapılır. A/B varyantları ve dile göre içerik kapsam dışıdır.
- **Başlamış gönderim durdurulamaz;** iptal yalnızca zamanı gelmemiş kampanyada vardır. Başladıktan sonra yalnızca izin çekme gönderimi engeller.
- **Seed yaşlanır:** Volume haftalarca durursa "son 30 gün" kitlesi küçülür. `docker compose down -v` ile yenilenir.

## 13. Case ile kriterler arasındaki farklar

| Konu | `docs/case.md` | Kriterler | Çözüm |
| --- | --- | --- | --- |
| API key | `.env` dosyasından okunur | `.env` olmadan çalışır | İkisi de sağlanır (bölüm 9) |
| Mock LLM | Testler için | Uygulamanın kendisi için de | Key yoksa uygulama mock ile açılır |
| `ai-sessions/` | Export veya paylaşım linki | Ham kayıt | Ham dosya eklenir, yalnızca secret ve kişisel bilgi maskelenir |
| `CLAUDE.md` | Geçmiyor | Komut ve mimari de içermeli | Kod oluşunca eklenir; çalışmayan komut yazılmaz |
| Commit geçmişi | Geçmiyor | Küçük adımlar, yeniden yazılmamış | Her commit tek konuludur; geçmiş yeniden yazılmaz |
