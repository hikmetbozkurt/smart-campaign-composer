# API Sözleşmesi

**Durum:** Go ve Vue tarafı bu dosyaya uyar; değişiklik Admin onayı ister. Hazır olanlar: `system`, `cities`, kampanya oluşturma, listeleme, görüntüleme, brief değiştirme, `name`, `segment`, `audience`, `content`, `channels`, `previews`, `approval`, `events`, `deliveries` ve `consents` endpoint'leri. `cancellation` tasarımdır.

**Henüz olmayanlar:** Tarih seçerek onaylama yoktur. `approval` isteğinde `scheduledAt` yalnızca `null` olabilir veya yazılmaz, dolu gelirse 400 `requestInvalid` döner. Kampanyadaki `scheduledAt` alanı ve `scheduled` durumu da zamanlama işiyle eklenir.

## 1. Genel kurallar

- Adresler `/api` ile başlar. Gövde JSON, alan adları camelCase, zamanlar UTC ve RFC 3339 biçimindedir.
- **Sürüm:** Kampanyayı değiştiren her istek, gördüğü `version` değerini gönderir. Değer eskiyse 409 `versionConflict` döner. Brief, ad, kural, kitle, içerik veya kanal değişince `version` artar; onay ve iptal artırmaz.
- Değişiklik, yanıtta dönen kampanya ile aynı transaction'da kaydedilir. Yanıt hazırlanamazsa değişiklik de geri alınır.
- Onaylanan veya iptal edilen kampanya değiştirilemez: 409 `campaignNotEditable`.
- Bilinmeyen alan içeren istek 400 alır.
- `ALLOWED_HOSTS` dışında bir adla veya tarayıcıda başka bir siteden gelen istek 403 `originNotAllowed` alır. `/healthz`, `/readyz` ve `/metrics` için de böyledir.
- Giriş ve yetki yoktur (mimari bölüm 12).

## 2. Endpoint'ler

| Yöntem ve adres | Gövde | Yanıt |
| --- | --- | --- |
| `GET /api/system` | | `{ llmMode, llmModel }`; `llmMode`: `mock` veya `claude`; mock için `llmModel` `null` olur |
| `GET /api/cities` | | `["Adana", ...]`; kullanıcıların bulunduğu şehirler. Şehir koşulu yalnızca bunları kabul eder |
| `POST /api/campaigns` | `{ brief }` | 201, kampanya |
| `GET /api/campaigns` | | `[{ id, status, name, brief, createdAt }]`, en yeni önce |
| `GET /api/campaigns/{id}` | | Kampanya |
| `PUT /api/campaigns/{id}/brief` | `{ version, brief }` | Kampanya; ad, kural ve içerik temizlenir |
| `PUT /api/campaigns/{id}/name` | `{ version, name }` | Kampanya; ad tek satır, en fazla 80 karakter |
| `POST /api/campaigns/{id}/segment` | `{ version }` | Kural üretir, kampanya döner. Kural zaten varsa kayıtlı cevap kullanılmaz |
| `PATCH /api/campaigns/{id}/segment` | `{ version, conditions }` | Değer değiştirir veya koşul siler (bölüm 4) |
| `POST /api/campaigns/{id}/audience` | `{ version }` | Kitleyi güncel veriyle yeniden hesaplar, LLM çağırmaz |
| `POST /api/campaigns/{id}/content` | `{ version }` | İçerik üretir, **SSE akışı** |
| `PUT /api/campaigns/{id}/content` | `{ version, smsBody, emailSubject, emailBody }` | Kampanya |
| `PUT /api/campaigns/{id}/channels` | `{ version, channels }` | Kampanya; en az bir kanal |
| `GET /api/campaigns/{id}/previews` | | En fazla 5 uygun alıcı için kişiselleştirilmiş metin (bölüm 3.1) |
| `POST /api/campaigns/{id}/approval` | `{ version, scheduledAt }` | Kampanya; `scheduledAt` `null` ise hemen |
| `POST /api/campaigns/{id}/cancellation` | | Zamanı gelmemiş kampanyayı iptal eder |
| `GET /api/campaigns/{id}/events` | | Canlı durum, **SSE akışı** |
| `GET /api/campaigns/{id}/deliveries` | `?status=&channel=&cursor=` | Gönderimler, sayfa başına 50 (bölüm 3.2) |
| `PUT /api/users/{id}/consents/{channel}` | `{ isGranted }` | `{ isGranted }`; izni değiştirir (bölüm 3.2) |

`{channel}`: `sms` veya `email`.

**Yalnızca servis içi:** `GET /healthz`, `GET /readyz`, `GET /metrics`. `api` ve `worker` ikisi de sunar, `/api` altında değildir.

## 3. Kampanya

```json
{
  "id": "0b0f6c1e-5f0e-4d57-9f0a-3f1f7f0f2a11",
  "version": 4,
  "status": "draft",
  "name": "Sepet hatırlatması",
  "brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki ...",
  "segment": {
    "outcome": "segment",
    "conditions": [
      {
        "id": "c1",
        "field": "city",
        "operator": "in",
        "values": ["İstanbul"],
        "phrases": ["İstanbul"]
      },
      {
        "id": "c2",
        "event": "cartAdded",
        "operator": "latestWithoutSubsequentEvent",
        "subsequentEvent": "purchase",
        "days": 30,
        "phrases": ["Son 30 günde sepetine ürün ekleyip", "alışveriş yapmayan"]
      }
    ],
    "phrases": {
      "everyone": [],
      "offer": ["%30 indirim"],
      "tone": ["Samimi ama kısa"],
      "unsupported": []
    },
    "description": "Şehir: İstanbul. Son 30 günde sepete ekledi, sonrasında satın almadı.",
    "unsupportedRequests": [],
    "clarificationQuestion": null
  },
  "audience": {
    "matched": 1140,
    "sms": 850,
    "email": 1020,
    "calculatedAt": "2026-12-25T14:01:00Z",
    "removedAtApproval": null,
    "lengthGroups": [
      { "firstName": 4, "lastName": 6, "city": 8, "sms": 12, "email": 15 }
    ]
  },
  "content": {
    "smsBody": "Merhaba {{first_name}}, sepetin seni bekliyor. %50 indirimi kaçırma!",
    "emailSubject": "{{first_name}}, sepetinde %30 indirim var",
    "emailBody": "Merhaba {{first_name}}, ..."
  },
  "channels": ["sms", "email"],
  "limitReport": {
    "sms": { "limit": 160, "checked": 850, "exceeding": 12, "longest": 174, "excess": 14 },
    "emailSubject": { "limit": 80, "checked": 1020, "exceeding": 3, "longest": 84, "excess": 4 }
  },
  "approvalBlockers": ["limitExceeded"],
  "warnings": [
    { "code": "numberNotInBrief", "field": "smsBody", "values": ["50"] }
  ],
  "createdAt": "2026-12-25T14:00:00Z",
  "approvedAt": null,
  "scheduledAt": null
}
```

- **`status`:** `draft`, `scheduled`, `sending`, `completed`, `cancelled`. `draft` ve `cancelled` dışındakiler hesaplanır.
- **`segment`, `audience`, `content`, `limitReport`** henüz yoksa `null` olur.
- **`name`** ilk kural üretiminde LLM'in önerdiği addır; önceden bir ad varsa o korunur. Kural yokken veya öneri kullanılamazken `null` olur, arayüz "Adsız kampanya" yazar.
- **`phrases`** brief'te geçen sözlerdir, arayüz bunların altını çizer. Koşuldaki liste koşulun, `segment.phrases` ise herkese gönderme isteğinin (`everyone`), teklifin (`offer`), üslubun (`tone`) ve kurala çevrilemeyen isteğin (`unsupported`) kaynağıdır. Yalnızca bilgidir: kitleyi, metni ve onayı etkilemez. `segment.phrases` listeleri her zaman gelir; koşulda söz yoksa alan yazılmaz.
- **`needsClarification`** gelirse `clarificationQuestion` dolu, `conditions` ve `description` boş, `audience` `null` olur. Pazarlamacı brief'i değiştirip yeniden üretir.
- **`audience`** önizlemede kaydedilen kitledir. Onayda yalnızca küçülebilir. `sms` ve `email`, oluşan gönderim sayısına güncellenir; kapalı kanal 0 olur. `matched` ve `calculatedAt` önizlemedeki değerde kalır. `removedAtApproval`, önizlemeden sonra açık kanallardaki mesajlarından en az birini kaybeden kişi sayısıdır; yalnızca SMS izni biten kişi de sayılır. Taslakta `null` olur.
- **`audience.lengthGroups`** arayüzdeki canlı karakter sayacı içindir. Adı, soyadı ve şehri aynı uzunlukta olan kişileri kanal iznine göre sayar; isim içermez. Sayaç yalnızca bilgi verir, onayı yine kayıttaki `limitReport` belirler. Onaydan sonra `null` olur.
- **`limitReport`** kapalı kanalı içermez, kitle veya içerik yokken `null` olur. `excess`, en uzun metinden kısaltılması gereken karakterdir; aşım yoksa 0.
- **`approvalBlockers`** boşsa onay düğmesi açılır. Değerler: `segmentMissing`, `clarificationNeeded`, `audienceEmpty`, `contentMissing`, `limitExceeded`.

- **`warnings`** onayı engellemez, arayüz onay düğmesinin yanında gösterir. Kapalı kanalın metni kontrol edilmez:

| `code` | Ek alanlar |
| --- | --- |
| `recentSimilarCampaign` | `campaignId`, `approvedAt` |
| `numberNotInBrief` | `field`, `values` |
| `linkNotInBrief` | `field`, `values` |

Arayüz onay kararını kendisi hesaplamaz, `approvalBlockers` alanını kullanır. Backend aynı kontrolü onayda yeniden yapar.

**Açık kanallardan birinin kitlesi boşsa** diğeri gönderilir. `audienceEmpty`, açık kanalların hepsi boşken oluşur.

### 3.1 Önizleme

```json
[
  {
    "userId": 42,
    "firstName": "Ayşe",
    "lastName": "Kaya",
    "city": "İstanbul",
    "sms": { "body": "Merhaba Ayşe! ..." },
    "email": { "subject": "Ayşe, ...", "body": "Merhaba Ayşe, ..." }
  }
]
```

Kişinin izni olmayan veya kapalı olan kanal `null` olur. Önce her açık kanaldan ulaşılan kişiler gelir. İçerik veya kitle yoksa liste boştur. Onaydan sonra metinler kuyruktaki mesajlardan okunur; kişinin bilgisi sonradan değişse de metin ve `limitReport` değişmez.

### 3.2 Gönderimler ve izin

```json
{
  "deliveries": [
    {
      "id": "0198c0de-0000-7000-8000-000000000001",
      "userId": 42,
      "firstName": "Ayşe",
      "lastName": "Kaya",
      "city": "İstanbul",
      "channel": "sms",
      "status": "skipped",
      "statusReason": "consentWithdrawn",
      "attemptCount": 0,
      "hasConsent": false
    }
  ],
  "nextCursor": "0_0198c0de-0000-7000-8000-000000000001"
}
```

- **Sayfalama:** Sonraki sayfa için `nextCursor` değeri `cursor` olarak gönderilir; son sayfada `null` olur. Değeri istemci yorumlamaz. Süzme yokken veya yalnızca kanal seçiliyken sıra değişmez, kayıt atlanmaz ve tekrar etmez. `status` seçiliyken sıra, o duruma geçiş zamanıdır: arada bu duruma geçen kayıt sona eklenir, atlanmaz. Durumdan çıkıp geri dönen kayıt (`queued`, `sending`) yeniden görünebilir. Tam o anda kaydedilmekte olan bir satır ancak liste yenilenince görünebilir.
- **Süzme:** `status` ve `channel` boş bırakılabilir. Bilinmeyen değer veya geçersiz `cursor` 400 `requestInvalid` alır.
- **`statusReason`:** `consentWithdrawn`, `attemptsExhausted`, `deadlineExceeded`, `rejected` veya `null`.
- **`hasConsent`** kişinin o kanaldaki şu anki iznidir, onay anındaki değil.
- Adres ve telefon yanıtta yoktur. Taslakta liste boştur.

**İzin değiştirme** bütün kampanyaları etkiler. İzni kapatılan kişinin bekleyen mesajı hemen değil, worker sırası gelince `skipped` olur; sonucu belirsiz bir denemesi varsa `unknown` olur (mimari bölüm 6.3). İzin yeniden açılınca `skipped` mesaj geri gelmez. `isGranted` yoksa 400, kişi yoksa 404 döner.

## 4. Koşul düzeltme

`conditions`, kalması istenen koşulların tam listesidir. Her koşul, kampanyada geldiği gibi bütün alanlarıyla gönderilir. Listede olmayan koşul silinir.

- Yalnızca `values`, `value` ve `days` değişebilir. Gönderilen `phrases` dikkate alınmaz, kayıtlı olan kalır. Alan, event veya operatör değişirse 422 `conditionChangeNotAllowed`.
- Bilinmeyen veya tekrar eden `id` ve boş liste de 422 `conditionChangeNotAllowed` alır.
- Geçersiz değer (listede olmayan şehir, 1-365 dışında gün, aynı koşuldan iki tane) 422 `conditionInvalid` alır.

## 5. Onay ve iptal

| Durum | Yanıt |
| --- | --- |
| İlk geçerli onay | 200, kampanya |
| Aynı `version` ile tekrar | 200, mevcut kampanya; yeni gönderim oluşmaz, ilk `scheduledAt` korunur |
| Eski `version` | 409 `versionConflict` |
| Engel var | 422 `approvalBlocked`, `details`: `{ approvalBlockers, limitReport }`. Hiçbir şey kaydedilmez, taslak ve önizlenen kitle aynen kalır |
| `scheduledAt` geçmişte veya 30 günden ileride | 422 `scheduleInvalid` |
| İptal edilmiş kampanyayı onaylama | 409 `campaignNotEditable` |
| İptal, gönderim zamanı geçtikten sonra | 409 `cancellationTooLate` |
| Taslağı iptal | 409 `campaignNotScheduled` |
| İptali tekrarlama | 200, mevcut kampanya |

## 6. Akışlar

### 6.1 İçerik üretimi

`POST` yanıtı `text/event-stream` olarak gelir. Arayüz `fetch` ile okur, bağlantı koparsa otomatik yeniden denemez.

| Event | Veri | Anlamı |
| --- | --- | --- |
| `delta` | `{ field, text }` | Alanın sonuna eklenecek metin |
| `restarted` | `{ attempt }` | Çıktı geçersizdi; ekrandaki metni temizle. `attempt` başlayan denemenin numarasıdır, ilk tekrar 2'dir |
| `completed` | Kampanya | Kaydedildi; limit raporu içindedir |
| `failed` | Hata (bölüm 7) | Üretim bitti, önceki içerik korunur |

Kayıtlı cevap kullanıldığında da akış aynıdır: her alan için bir `delta`, ardından `completed`.

Her akış tam olarak bir `completed` veya `failed` ile biter. Hiçbiri gelmeden kapanan akış hata sayılır. Akış ilk event ile başlar; ondan önceki hatalar normal HTTP hatasıdır. Bağlantı metin yazılırken koparsa LLM isteği iptal edilir ve hiçbir şey kaydedilmez. Tam kayıt anında koparsa metin kaydedilmiş olabilir; arayüz hata göstermeden önce kampanyayı yeniden okur. Kayıtlı metin ekrana akanla aynıysa sonucu kabul eder. Kampanya başka türlü değişmişse `versionConflict` gibi davranır, başka sekmenin düzenlemesini ezmez.

### 6.2 Canlı durum

Tarayıcının `EventSource` arayüzüyle okunur. Bağlanınca ve sonra saniyede bir tam durum gelir:

```text
event: progress
data: {"status":"sending","channels":{"sms":{"queued":410,"sending":12,"sent":420,"failed":1,"skipped":6,"unknown":1,"sentPerSecond":88,"pausedUntil":null}}}
```

- **`channels`** yalnızca gönderimi olan kanalları içerir. Taslakta boştur, akış onayı bekler.
- **`sentPerSecond`** bu kampanyanın son 3 saniyedeki ortalamasıdır. **`pausedUntil`** bütün kanalın 429 molasıdır; mola yoksa veya bittiyse `null` olur.
- **Kopma:** İlk event her zaman tam durumdur, kaçan event sorunu yoktur. `EventSource` kopan bağlantıyı kendisi yeniler, ama proxy hata sayfası dönerse vazgeçer; arayüz bu durumda 2 saniye sonra yeni bağlantı açar.
- `api` kapanırken açık akışları bitirir.

`status` değeri `completed` veya `cancelled` olunca sunucu son event'i yollar ve akışı kapatır; arayüz de `EventSource` nesnesini kapatır, yoksa tarayıcı yeniden bağlanır.

## 7. Hatalar

```json
{
  "error": {
    "code": "versionConflict",
    "message": "Kampanya başka bir yerde değişti. Sayfayı yenile.",
    "details": null
  }
}
```

`message` kullanıcıya gösterilebilir, iç ayrıntı içermez. Arayüz kararını `code` ile verir.

| HTTP | `code` |
| --- | --- |
| 400 | `requestInvalid` |
| 403 | `originNotAllowed` |
| 404 | `notFound` |
| 409 | `versionConflict`, `campaignNotEditable`, `campaignNotScheduled`, `cancellationTooLate` |
| 422 | `briefInvalid`, `nameInvalid`, `conditionInvalid`, `conditionChangeNotAllowed`, `contentInvalid`, `channelsInvalid`, `approvalBlocked`, `scheduleInvalid`, `segmentRequired`, `llmRefused` |
| 429 | `llmLimitReached` |
| 502 | `llmOutputInvalid`, `llmUnavailable`, `llmKeyRejected`, `llmRequestRejected` |
| 500 | `internalError` |

- `llmOutputInvalid`: 3 denemede geçerli çıktı alınamadı veya cevap token sınırında kesildi.
- `llmUnavailable`: Claude'a ulaşılamadı, cevap yarıda koptu veya süre doldu. Mock'a geçilmez.
- `llmKeyRejected`: Key yanlış veya yetkisiz (401, 403). `llmRequestRejected`: Bakiye, harcama sınırı veya model adı sorunu (400, 402, 404 ve aylık sınır). İkisi de ayar düzelmeden geçmez.
- `llmLimitReached`: Uygulamanın kendi günlük sınırı doldu, Claude'a istek gitmedi.
- Elle düzenlenen içerik limiti aşsa da **kaydedilir** ve onay kilitlenir. `contentInvalid` yalnızca boş alan, bilinmeyen değişken, konuda satır sonu ve 5.000 karakteri aşan email metni içindir.
- Kural veya kitle yokken ya da `needsClarification` beklerken içerik istemek, kural düzeltmek veya kitleyi yenilemek 422 `segmentRequired` döner.

## 8. Mock provider

Yalnızca `worker` çağırır, dışarıya açılmaz.

`POST /messages`, header `Idempotency-Key: <gönderim id>`, gövde `{ channel, to, subject, body }`. SMS'te `subject` `null` olur.

| Yanıt | Anlamı |
| --- | --- |
| 202 `{ providerMessageId }` | Kabul edildi. Aynı key tekrar gelirse aynı yanıt, yeni mesaj yok |
| 409 | Aynı key şu an işleniyor |
| 422 | Geçersiz mesaj, eksik key veya aynı key farklı gövdeyle geldi |
| 429 ve `Retry-After` | Hız aşıldı, mesaj kabul edilmedi; saniye veya HTTP tarihi |
| 503 | Geçici hata |
| 500 | Beklenmeyen hata |
| Yanıtsız kopma | Mesaj kabul edilmiş veya edilmemiş olabilir |

Hata yanıtının gövdesi `{ code }` biçimindedir ve yalnızca okuyan kişi içindir; worker HTTP koduna göre karar verir.

- **Hız sınırı** kanal başınadır ve herhangi bir 1 saniyelik aralıkta en fazla 100 isteği geçirir. Aynı key ile gelen tekrarlar da sayılır.
- **Tarih biçimindeki `Retry-After`**, aynı yanıttaki `Date` header'ı ile karşılaştırılır.
- **İstemci beklemeden ayrılırsa** işlem yarıda kesilmez: istek tam ulaştıysa ve bir hata seçilmediyse mesaj yine kabul edilir. O sırada aynı key ile gelen istek 409 alır.

**Hatalar.** Normalde rastgele çıkar, oranları config'ten gelir (`compose.yaml` içindeki `FAULT_...` değerleri). Daha önce kabul edilmiş bir key'in tekrarı rastgele hata almaz, ilk yanıtı alır; yalnızca hız sınırı ve testin seçtiği hata ona da uygulanır.

| `fault` | Davranış |
| --- | --- |
| `delay` | Mesajı `FAULT_DELAY` kadar geç kabul eder |
| `unavailable` | 503, mesaj kabul edilmez |
| `rateLimitedSeconds`, `rateLimitedDate` | 429, `Retry-After` saniye veya tarih |
| `dropAfterAccept` | Mesajı kabul eder, yanıt vermeden bağlantıyı kapatır |

**Test adresleri.** Yalnızca `TEST_TOOLS_ENABLED` değeri `true` iken açıktır, aksi halde 404 döner.

| İstek | İş |
| --- | --- |
| `POST /test/faults` `{ fault }` | Sıraya bir hata ekler, 204 döner. İşlenen her mesaj sıradan bir hata alır; sıra boşsa oranlar geçerlidir |
| `GET /test/messages` | Kabul edilen mesajlar: `{ messages: [{ idempotencyKey, providerMessageId, channel, to, subject, body, acceptedAt }] }` |
| `GET /test/requests` | Ulaşan bütün `POST /messages` istekleri, reddedilenler dahil: `{ idempotencyKeys: [...] }`. Tekrar gelen key tekrar yazılır; liste bellektedir |
