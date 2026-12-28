<div align="center">

# Smart Campaign Composer

**Kampanyanı bir cümleyle anlat; kitleyi ve metinleri Claude önersin, son kararı sen ver.**

[![test](https://github.com/hikmetbozkurt/smart-campaign-composer/actions/workflows/test.yml/badge.svg)](https://github.com/hikmetbozkurt/smart-campaign-composer/actions/workflows/test.yml)
![Go 1.27](https://img.shields.io/badge/Go-1.27-141414?logo=go&logoColor=white)
![Vue 3](https://img.shields.io/badge/Vue-3-141414?logo=vuedotjs&logoColor=white)
![PostgreSQL 18](https://img.shields.io/badge/PostgreSQL-18-141414?logo=postgresql&logoColor=white)
![Claude API](https://img.shields.io/badge/LLM-Claude%20API-D43A08)

</div>

Pazarlamacının doğal dille yazdığı kampanya isteğini (brief) hedef kitleye, SMS ve e-posta metnine çeviren; insan onayından sonra gönderen ve durumu canlı gösteren uygulama.

|     1. Brief      |      2. Kitle ve metin       |          3. Onay          |         4. Gönderim         |         5. Canlı takip         |
| :---------------: | :--------------------------: | :-----------------------: | :-------------------------: | :----------------------------: |
| İsteğini yazarsın | LLM önerir, backend doğrular | İnsan düzenler ve onaylar | Worker'lar kuyruktan yollar | Sayılar saniyede bir yenilenir |

> [!NOTE]
> Gerçek kimseye mesaj gitmez. Alıcılar sahtedir, gönderim mock provider'a yapılır. API key de gerekmez: key yoksa uygulama mock LLM ile çalışır.

## İçindekiler

- [Hızlı başlangıç](#hızlı-başlangıç)
- [Ekran turu](#ekran-turu)
- [Mimari](#mimari)
  - [Servisler](#servisler)
  - [Güvenceler](#güvenceler)
  - [Klasör yapısı](#klasör-yapısı)
- [Yapılandırma](#yapılandırma)
  - [Gerçek Claude ile çalıştırma](#gerçek-claude-ile-çalıştırma)
- [Kullanım](#kullanım)
  - [API](#api)
  - [Gönderim durumları](#gönderim-durumları)
  - [Mock provider](#mock-provider)
  - [Sağlık ve ölçümler](#sağlık-ve-ölçümler)
- [Test](#test)
- [Eval](#eval)
- [Kapsam ve bilinen sınırlar](#kapsam-ve-bilinen-sınırlar)
- [Dokümanlar](#dokümanlar)

## Hızlı başlangıç

Yalnızca Docker gerekir. `.env` dosyası gerekmez.

```bash
docker compose up --build
```

Sonra <http://localhost:8080> adresini aç, bir örnek brief seç ve **Kitleyi ve metinleri üret** düğmesine bas.

| Adres                              | Ne var                                 |
| ---------------------------------- | -------------------------------------- |
| <http://localhost:8080>            | Arayüz                                 |
| <http://localhost:8081/readyz>     | API hazır mı, veritabanına ulaşıyor mu |
| <http://localhost:8081/api/system> | Hangi LLM çalışıyor: mock veya Claude  |

İlk açılışta `setup` servisi tabloları kurar, 5.000 sahte kullanıcı ekler ve kapanır. Sonraki açılışlarda yalnızca eksik migration'lar çalışır, veri çoğalmaz.

| İş                   | Komut                    |
| -------------------- | ------------------------ |
| Kapat, veriyi koru   | `docker compose down`    |
| Kapat, veriyi de sil | `docker compose down -v` |

> [!TIP]
> Seed tarihleri kurulum gününe göredir. Kurulum eskidikçe "son 30 gün" kitlesi küçülür; `docker compose down -v` sonrası yeniden açmak veriyi yeniler. Portlar doluysa [Yapılandırma](#yapılandırma) bölümüne bak.

## Ekran turu

Görüntüler mock LLM ile alınmıştır. İlki "Terk edilmiş sepet", sonrakiler "Herkese duyuru" örneğidir.

### 1. Brief'i yaz

Kime, ne göndermek istediğini yaz veya bir örnekle başla. Eski kampanyalar aynı ekrandadır, onaylananlar **Gönderimler** menüsündedir. Açık ve koyu tema başlıktan seçilir.

<img src="docs/images/UI_4.png" alt="Açılış ekranı: &quot;Terk edilmiş sepet&quot; örnek brief'i, örnek düğmeleri ve önceki kampanyalar bölümü" width="100%">

### 2. Kitleyi ve metinleri gözden geçir

Brief'te anlaşılan sözlerin altı çizilir; üzerine gelince ilgili koşul veya bölüm işaretlenir. Aynı ekranda:

- **Kitle:** Koşulun değerini değiştir veya koşulu sil. Claude yeniden çağrılmaz.
- **Kanal:** SMS veya e-postayı kapat. Yalnızca o kanala izni olanlar sayılır.
- **Metin:** Düzenle; karakter sayacı ve önizleme her tuşta yenilenir.
- **Önizleme:** Metni gerçek alıcı örnekleriyle gör.

<img src="docs/images/UI_1.png" alt="Taslak ekranı: altı çizili brief, 5.000 kişilik hedef kitle, kanal izinleri, SMS metni ve kişiselleştirilmiş önizleme" width="100%">

### 3. Onayla

Onayı bir şey engelliyorsa nedeni ekranda yazar. Engel yoksa **Onaya geç** mesaj sayılarını gösterir ve son kez sorar. Onaydan sonra kampanya değiştirilemez.

<p align="center">
  <img src="docs/images/confirmation_modal.png" alt="Onay penceresi: 3.787 kişiye SMS, 4.249 kişiye e-posta gidecek, gönderilsin mi?" width="560">
</p>

### 4. Canlı izle

Gönderim hemen başlar. Kanal başına sayılar, hız ve 429 molası saniyede bir yenilenir. Liste durum ve kanala göre süzülür. **İzin** anahtarını kapatmak, kişinin bekleyen mesajını sırası gelince atlatır.

<img src="docs/images/UI_2.png" alt="Takip ekranı: tamamlanan kampanyada SMS ve e-posta sayıları, gönderim listesi ve izin anahtarları" width="100%">

Bağlantının kendiliğinden döndüğünü görmek için gönderim sürerken `docker compose restart api` çalıştır; worker'lar bu sırada göndermeye devam eder.

## Mimari

Claude yalnızca öneri üretir; veritabanına, müşteri verisine ve gönderime erişimi yoktur. Backend çıktıyı doğrular, insan onaylar, worker'lar gönderir.

<img src="docs/images/architecture.svg" alt="Sistem mimarisi: tarayıcı web üzerinden api servisine bağlanır; api Claude API'yi veya mock LLM'i çağırır ve PostgreSQL'e yazar; iki worker kuyruktan aldığı mesajları mockprovider'a gönderir" width="100%">

`api` ile `worker` birbirini çağırmaz, aralarındaki tek bağ PostgreSQL'dir. Bu yüzden `api` dursa da onaylanmış gönderim sürer. Aynı anda tek LLM çalışır: key varsa Claude, yoksa mock LLM.

### Servisler

| Servis         | Görevi                                                                       | Dışarıya açık port |
| -------------- | ---------------------------------------------------------------------------- | ------------------ |
| `web`          | Vue dosyalarını sunar, `/api` isteklerini iletir                             | 8080               |
| `api`          | Kampanya, LLM üretimi, doğrulama, önizleme, onay, canlı durum                | 8081               |
| `worker` × 2   | Kuyruktan alır, izni kontrol eder, hız sınırına uyar, gönderir, tekrar dener | Yok                |
| `mockprovider` | SMS ve e-posta servisini taklit eder                                         | Yok                |
| `postgres`     | Kalıcı veri, kuyruk ve hız sınırı                                            | Yok                |
| `setup`        | Migration ve seed'i çalıştırır, kapanır                                      | Yok                |

Portlar yalnızca `127.0.0.1` üzerinde açılır. API, başka bir web sitesinden veya `localhost` dışında bir adla gelen isteği reddeder.

### Güvenceler

| Konu         | Nasıl sağlanır                                                                                                                   |
| ------------ | -------------------------------------------------------------------------------------------------------------------------------- |
| LLM çıktısı  | Yapılandırılmış JSON'dur ve backend'de doğrulanır. Segment kuralı kapalı bir listeden parametreli SQL'e çevrilir, LLM SQL yazmaz |
| İnsan onayı  | Backend uygular. Kişiselleştirme sonrası tek alıcıda bile limit aşılırsa (SMS 160, e-posta konusu 80 karakter) onay reddedilir   |
| İzin         | Onayda ve her denemede, mesaj çıkmadan hemen önce kontrol edilir                                                                 |
| Tek gönderim | Veritabanında unique kısıt, worker'da süreli kilit, provider'da `Idempotency-Key`                                                |
| Hız sınırı   | Kanal başına saniyede 90 mesaj, bütün worker'lar için ortak. 429 gelince kanal durur                                             |
| Retry        | Geçici hatada artan bekleme ve jitter ile en fazla 5 deneme. Sonucu öğrenilemeyen mesaj "başarısız" değil "belirsiz" sayılır     |

Ayrıntılar ve kalan riskler [docs/architecture.md](docs/architecture.md), kararların nedenleri [DECISIONS.md](DECISIONS.md) içindedir.

### Klasör yapısı

```text
backend/
  cmd/            api, worker, mockprovider, setup, eval
  internal/       domain (kurallar), application (senaryolar), adapter (dış dünya), platform
  migrations/     veritabanı şeması
  prompts/        Claude prompt'ları ve JSON şemaları
frontend/
  src/            components, composables, services, texts
  e2e/            Playwright testleri
evals/            brief'ler ve beklenen sonuçlar
docs/             mimari, LLM tasarımı, API sözleşmesi
ai-sessions/      AI oturum kayıtları
```

## Yapılandırma

Değiştirmek istediğin bir şey varsa `.env.example` dosyasını `.env` adıyla kopyala.

| Değişken                  | Varsayılan         | Anlamı                                      |
| ------------------------- | ------------------ | ------------------------------------------- |
| `ANTHROPIC_API_KEY`       | boş                | Boşsa mock LLM, doluysa Claude çalışır      |
| `LLM_MODEL`               | `claude-haiku-5-5` | Claude modeli                               |
| `LLM_DAILY_REQUEST_LIMIT` | `100`              | 24 saatte Claude'a gidebilecek en çok istek |
| `WEB_PORT`                | `8080`             | Arayüzün portu                              |
| `API_PORT`                | `8081`             | API'nin portu                               |
| `LOG_LEVEL`               | `info`             | `debug`, `info`, `warn` veya `error`        |

Hız, deneme sayısı, bekleme süreleri ve mock provider'ın hata oranları [compose.yaml](compose.yaml) içindedir.

### Gerçek Claude ile çalıştırma

`.env` içine `ANTHROPIC_API_KEY` değerini yaz ve `docker compose up --build` ile yeniden aç.

- Her üretim ücretlidir. Aynı brief 7 gün içinde yeni bir kampanyada tekrar gelirse kayıtlı cevap kullanılır; "yeniden üret" her zaman yeni cevap alır.
- **Para freni:** 24 saatte en fazla 100 istek gider (bir kampanya 2-6 istek). Sayaç bellektedir, `api` yeniden başlarsa sıfırlanır. Kesin sınır için Claude Console'da harcama sınırı koy.
- Claude hata verirse API açık hata döner, mock LLM'e geçmez. Yanlış key ve biten bakiye ayrı mesaj verir.

> [!IMPORTANT]
> Gerçek key ile eval çalıştırıldı ([sonuç](#eval)). 28 Aralık 2026'da Haiku 5.5 ile bir kampanya da baştan sona denendi: 3.787 SMS ve 4.249 e-postanın hepsi gitti.

## Kullanım

### API

Bütün endpoint'ler [docs/api.md](docs/api.md) içindedir. Baştan sona bir kampanyayı arayüzsüz denemek için:

<details>
<summary><b>Adım adım istekler (Postman veya curl)</b></summary>

<br>

Adresler `http://localhost:8081` ile başlar. `{id}` ilk yanıttadır.

| Adım                 | İstek                                                          | Gövde                                                                                                                               |
| -------------------- | -------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| Kampanya oluştur     | `POST /api/campaigns`                                          | `{ "brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder." }` |
| Kitleyi üret         | `POST /api/campaigns/{id}/segment`                             | `{ "version": 1 }`                                                                                                                  |
| Kitleyi yenile       | `POST /api/campaigns/{id}/audience`                            | `{ "version": 2 }`                                                                                                                  |
| Metinleri üret       | `POST /api/campaigns/{id}/content`                             | `{ "version": 3 }`                                                                                                                  |
| Metni düzenle        | `PUT /api/campaigns/{id}/content`                              | `{ "version": 4, "smsBody": "Merhaba {{first_name}}", "emailSubject": "Konu", "emailBody": "Metin" }`                               |
| Kanal seç            | `PUT /api/campaigns/{id}/channels`                             | `{ "version": 5, "channels": ["sms"] }`                                                                                             |
| Önizle               | `GET /api/campaigns/{id}/previews`                             |                                                                                                                                     |
| Onayla               | `POST /api/campaigns/{id}/approval`                            | `{ "version": 6 }`                                                                                                                  |
| Gönderimleri listele | `GET /api/campaigns/{id}/deliveries?status=failed&channel=sms` |                                                                                                                                     |
| İzni değiştir        | `PUT /api/users/{userId}/consents/sms`                         | `{ "isGranted": false }`                                                                                                            |

- Her değişiklik `version` değerini bir artırır; sonraki istekte son yanıttaki değer gönderilir. Onay artırmaz.
- Temiz kurulumda bu brief 791 kişi bulur: 591 SMS, 676 e-posta izni.
- Onaylanan kampanya değiştirilemez ve gönderim hemen başlar.

</details>

<details>
<summary><b>Canlı akışları terminalde izleme</b></summary>

<br>

Metin üretimi parça parça gelir (server-sent events). Son event `completed` ise kampanya kaydedilmiştir; limit raporu `limitReport`, onayı durduran nedenler `approvalBlockers` alanındadır.

```bash
curl -N -X POST http://localhost:8081/api/campaigns/{id}/content -H "Content-Type: application/json" -d '{"version": 3}'
```

Onaydan sonra gönderimin ilerlemesi:

```bash
curl -N http://localhost:8081/api/campaigns/{id}/events
```

</details>

<details>
<summary><b>Veritabanına bakma</b></summary>

<br>

Şehirlere göre kullanıcılar:

```bash
docker compose exec postgres psql -U composer -c "SELECT city, count(*) FROM users GROUP BY city ORDER BY 2 DESC"
```

Bütün kampanyaların gönderim toplamı:

```bash
docker compose exec postgres psql -U composer -c "SELECT channel, status, status_reason, count(*) FROM deliveries GROUP BY 1, 2, 3 ORDER BY 1, 2"
```

</details>

### Gönderim durumları

| Arayüz       | API       | Anlamı                                   |
| ------------ | --------- | ---------------------------------------- |
| Bekliyor     | `queued`  | Sırada veya tekrar denenmeyi bekliyor    |
| Gönderiliyor | `sending` | Bir worker'ın elinde                     |
| Gitti        | `sent`    | Provider kabul etti                      |
| Atlandı      | `skipped` | İzin onaydan sonra çekildi, gönderilmedi |
| Başarısız    | `failed`  | Gitmediği kesin                          |
| Belirsiz     | `unknown` | Yanıt alınamadı, gitmiş olabilir         |

"Terk edilmiş sepet" örneğinin iki kanalı da açıkken 1.267 mesajı 10 ile 30 saniye arasında biter; ara sıra gelen 429 ve hatalar süreyi değiştirir. Bir worker çökerse elindeki mesajları 30 saniye sonra diğeri devralır.

### Mock provider

Gecikme, 503, 429 ve kopan bağlantıyı bilerek üretir; oranları `compose.yaml` içindeki `FAULT_...` değerleridir. Ayrıntı: [docs/api.md](docs/api.md) bölüm 8.

<details>
<summary><b>Doğrudan istek atma</b></summary>

<br>

Dışarıya port açmaz, bu yüzden istek container içinden atılır (Windows'ta Git Bash ile):

```bash
docker compose exec mockprovider wget -Y off -qO- --header "Idempotency-Key: deneme-1" --post-data '{"channel":"sms","to":"+905000000001","subject":null,"body":"Merhaba"}' http://127.0.0.1:8080/messages
```

Aynı komut ikinci kez çalışınca aynı `providerMessageId` döner, yeni mesaj oluşmaz.

</details>

### Sağlık ve ölçümler

| Adres      | Anlamı                                                             |
| ---------- | ------------------------------------------------------------------ |
| `/healthz` | Süreç ayakta mı                                                    |
| `/readyz`  | Veritabanına ulaşıyor mu                                           |
| `/metrics` | Prometheus ölçümleri: gönderim, retry, kuyruk, LLM süresi ve token |

```bash
curl http://localhost:8081/metrics
docker compose exec worker wget -Y off -qO- http://127.0.0.1:8080/metrics
```

İkinci komut tek worker'ı okur; ikincisi için `exec --index 2 worker` yaz. Metriklerin listesi [docs/architecture.md](docs/architecture.md) bölüm 7'dedir.

## Test

```bash
make test
```

Docker ve `make` yeterlidir. Key gerekmez, `.env` içinde key olsa da kullanılmaz. Çalışan uygulamaya ve verisine dokunmaz. İlk çalıştırma imajları indirir; yalnızca tarayıcı imajı yaklaşık 1 GB'tır.

| Katman    | Ne çalışır                                                                      |
| --------- | ------------------------------------------------------------------------------- |
| Backend   | `gofmt`, `go vet`, birim testleri ve gerçek PostgreSQL ile entegrasyon testleri |
| Frontend  | Prettier, ESLint, tip kontrolü, Vitest                                          |
| Uçtan uca | Chromium ile tam akış, limit kilidi, belirsiz brief, onaydan sonra izin çekme   |

GitHub Actions her push'ta aynı komutu çalıştırır. Uçtan uca bir test kalırsa ekran görüntüsü ve adım kaydı (`trace.zip`) `frontend/test-results/` altındadır; kaydı <https://trace.playwright.dev> sayfasına sürükleyerek aç, dosya tarayıcında kalır.

<details>
<summary><b><code>make</code> yoksa</b></summary>

<br>

`-p` değerini silme: `down -v` yalnızca test veritabanını silsin diye oradadır.

```bash
docker compose -f compose.test.yaml build
docker compose -f compose.test.yaml run --rm backend-test
docker compose -f compose.test.yaml run --rm frontend-test
docker compose -f compose.test.yaml down
docker compose -p smart-campaign-composer-e2e -f compose.yaml -f compose.e2e.yaml down -v
docker compose -p smart-campaign-composer-e2e -f compose.yaml -f compose.e2e.yaml build
docker compose -p smart-campaign-composer-e2e -f compose.yaml -f compose.e2e.yaml run --rm e2e
docker compose -p smart-campaign-composer-e2e -f compose.yaml -f compose.e2e.yaml down -v
```

</details>

## Eval

LLM'in brief'leri ne kadar doğru anladığını ölçer: `evals/briefs.json` içindeki 23 brief'i çalıştırır, seçilen kişileri beklenenlerle karşılaştırır ve raporu `evals/results/` altına yazar.

```bash
make eval
```

> [!WARNING]
> `.env` içinde `ANTHROPIC_API_KEY` varsa Claude'u ölçer ve ücretlidir. Key yoksa mock LLM çalışır; o rapor yalnızca düzeneği sınar, mock'un anlamadığı brief'ler yanlış görünür.

Çalışan uygulamaya ve verisine dokunmaz. Ölçüler ve hedefler [docs/llm-design.md](docs/llm-design.md) bölüm 8'dedir.

### Claude Haiku 5.5 sonucu

28 Aralık 2026. Son raporun tamamı: [evals/results/2026-12-28-115246-claude-haiku-5-5.md](evals/results/2026-12-28-115246-claude-haiku-5-5.md)

![Eval raporunun özet tablosu: outcome 23 / 23, seçilen kişiler 16 / 16, injection 3 / 3, metnin dili 7 / 7, bütün hedefler tuttu](docs/images/eval-raporu.png)

- **İlk ölçümde kitle hedefi tutmadı:** 16 kitlenin 3'ü yanlıştı ([rapor](evals/results/2026-12-28-110148-claude-haiku-5-5.md)). JSON şemanın alanları Claude'a dosyadaki sırayla değil, alfabetik gidiyordu. Sıra düzeltilince 16 kitlenin hepsi doğru çıktı.
- **İkinci ölçümde İngilizce brief'e Türkçe metin yazıldı** ([rapor](evals/results/2026-12-28-111322-claude-haiku-5-5.md)). Dil o zaman ölçülmüyordu, metin okununca fark edildi. Prompt düzeltildi ve dil ölçüsü eklendi; üçüncü ölçümde 7 metnin hepsi brief'in dilindeydi.
- **Sınır:** Şema düzeltmesinden sonra iki, dil düzeltmesinden sonra tek ölçüm yapıldı; metni ölçülen yalnızca iki İngilizce brief var. Model her seferinde aynı cevabı vermeyebilir. Yanlış ama geçerli bir kuralı doğrulama yakalamaz; kitleyi onaydan önce insan kontrol etmelidir.

<details>
<summary><b><code>make</code> yoksa</b></summary>

<br>

`-p` değerini silme: `down -v` yalnızca eval veritabanını silsin diye oradadır.

```bash
docker compose -p smart-campaign-composer-eval -f compose.yaml -f compose.eval.yaml down -v
docker compose -p smart-campaign-composer-eval -f compose.yaml -f compose.eval.yaml build setup eval
docker compose -p smart-campaign-composer-eval -f compose.yaml -f compose.eval.yaml run --rm eval
docker compose -p smart-campaign-composer-eval -f compose.yaml -f compose.eval.yaml down -v
```

</details>

## Kapsam ve bilinen sınırlar

| Konu                                                            | Durum                                     |
| --------------------------------------------------------------- | ----------------------------------------- |
| Çekirdek akış: brief, kitle, metin, onay, gönderim, canlı takip | Hazır                                     |
| CI (bonus)                                                      | Hazır                                     |
| Zamanlanmış gönderim ve iptal (bonus)                           | Henüz yok; onaylanan kampanya hemen gider |
| A/B varyantları ve dile göre içerik (bonus)                     | Kapsam dışı                               |
| Gerçek Claude ile eval                                          | Üç ölçüm, 23 brief; sonuncusu temiz       |
| Firefox ve Safari                                               | Denenmedi; testler Chromium ile çalışır   |
| Giriş ve yetki                                                  | Yok                                       |

- **Mock LLM** şehir, sepete ekleme, satın alma ve süreyi anlar. Çeviremediği sayı, şehir veya "veya" için soru sorar. Kelime kalıplarıyla çalıştığı için "VIP müşteri" gibi sözleri atlayabilir; hedef kitle bölümündeki kuralı kontrol et.
- **Başlamış gönderim durdurulamaz.** Yalnızca izni kapatılan kişinin bekleyen mesajı atlanır.
- **SMS sınırı 160 karakterdir.** Gerçek operatörde `ş`, `ğ`, `ı` gibi harfler tek SMS'i 70 karaktere indirir.

Diğer sınırlar [docs/architecture.md](docs/architecture.md) bölüm 12'dedir.

## Dokümanlar

| Dosya                                        | İçerik                              |
| -------------------------------------------- | ----------------------------------- |
| [docs/case.md](docs/case.md)                 | Case tanımı                         |
| [docs/architecture.md](docs/architecture.md) | Sistem mimarisi ve bilinen sınırlar |
| [docs/llm-design.md](docs/llm-design.md)     | Prompt, JSON şema, doğrulama, eval  |
| [docs/api.md](docs/api.md)                   | API sözleşmesi                      |
| [DECISIONS.md](DECISIONS.md)                 | Onaylanan kararlar ve nedenleri     |
| [CLAUDE.md](CLAUDE.md)                       | Kod yazan ajanın kuralları          |
| [ai-sessions/](ai-sessions/)                 | AI oturum kayıtları                 |

`docs/reviews/` salt okunur AI reviewer'ların tanımıdır. `.codex/` Astra'nın teknik engelidir; `.agents/` içindeki Carbon engeli şu an kapalıdır.
