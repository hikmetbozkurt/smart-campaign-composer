# Smart Campaign Composer

Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitleye, SMS ve email metnine çeviren; insan onayından sonra gönderen ve durumu canlı gösteren uygulama.

Gerçek kimseye mesaj gitmez. Alıcılar sahtedir, gönderim mock provider'a yapılır.

**Durum:** Proje iskeleti, veritabanı, sahte kullanıcılar ve brief'ten hedef kitle ile SMS ve email metni çıkaran API ve arayüz hazır. API key varsa Claude, yoksa mock LLM çalışır. Claude bağlantısı sahte sunucuyla test edildi, gerçek key ile henüz denenmedi. Onay API'de hazırdır; onaylanan mesajları iki worker kuyruktan alıp mock provider'a gönderir. Kampanya arayüzden onaylanır ve gönderim canlı izlenir. Tarih seçerek gönderme ve iptal henüz yok.

## Kurulum

Yalnızca Docker gerekir. `.env` dosyası gerekmez.

```bash
docker compose up --build
```

Arayüz: <http://localhost:8080>. API: <http://localhost:8081/healthz> ve <http://localhost:8081/readyz>.

İlk açılışta `setup` servisi tabloları kurar, 5.000 sahte kullanıcı ekler ve kapanır. `api` onu bekler. Sonraki açılışlarda yalnızca eksik migration'lar çalışır, veri çoğalmaz.

Veriye bakmak için:

```bash
docker compose exec postgres psql -U composer -c "SELECT city, count(*) FROM users GROUP BY city ORDER BY 2 DESC"
```

Seed tarihleri kurulum gününe göredir. Kurulum eskidikçe "son 30 gün" kitlesi küçülür; `docker compose down -v` sonrası yeniden açmak veriyi yeniler.

Portlar doluysa `.env.example` dosyasını `.env` adıyla kopyala, `WEB_PORT` ve `API_PORT` değerlerini değiştir. Veriyi de silerek kapatmak için: `docker compose down -v`.

## Arayüzü deneme

<http://localhost:8080> adresinde bir örnek brief seç ve **Kitleyi ve metinleri üret** düğmesine bas. Önce kitle hesaplanır, sonra metinler ekrana akar. Brief'te anlaşılan sözlerin altı çizilir; üzerine gelince ilgili koşul veya bölüm işaretlenir. Aynı ekranda kampanyanın adını ve koşulun değerini değiştirebilir veya koşulu silebilir, metni düzenleyebilir, bir kanalı kapatabilir ve gerçek alıcı örnekleriyle önizleyebilirsin. Üstteki çubuk kaydedilmemiş değişikliği ve onayı neyin engellediğini yazar. Açık ve koyu tema başlıktan seçilir.

Engel yoksa **Onaya geç** düğmesi mesaj sayılarını gösterip son kez sorar. **Onayla ve gönder** ile gönderim hemen başlar ve canlı takip ekranı açılır: kanal başına bekleyen, giden, başarısız, atlanan ve belirsiz sayıları, hız ve 429 molası saniyede bir yenilenir. Aynı ekrandaki **Gönderim listesi** durum ve kanala göre süzülür; **İzin** anahtarını kapatmak kişinin bekleyen mesajını sırası gelince atlatır.

Bağlantının kendiliğinden döndüğünü görmek için gönderim sürerken `docker compose restart api` çalıştır; worker'lar bu sırada göndermeye devam eder.

Açık kampanya sayfa adresinde (`?campaign=...`) durur; sayfa yenilenince taslak kaybolmaz, yalnızca kaydedilmemiş düzenlemeler gider. Eski kampanyalar açılış ekranındaki listededir, onaylananlar **Gönderimler** menüsündedir.

## API'yi deneme

Aşağıdaki istekler Postman ile de gönderilebilir. Bütün endpoint'ler [docs/api.md](docs/api.md) içindedir.

| Adım | İstek | Gövde |
| --- | --- | --- |
| Kampanya oluştur | `POST http://localhost:8081/api/campaigns` | `{ "brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder." }` |
| Kitleyi üret | `POST http://localhost:8081/api/campaigns/{id}/segment` | `{ "version": 1 }` |
| Kitleyi yenile | `POST http://localhost:8081/api/campaigns/{id}/audience` | `{ "version": 2 }` |
| Metinleri üret | `POST http://localhost:8081/api/campaigns/{id}/content` | `{ "version": 3 }` |
| Metni düzenle | `PUT http://localhost:8081/api/campaigns/{id}/content` | `{ "version": 4, "smsBody": "Merhaba {{first_name}}", "emailSubject": "Konu", "emailBody": "Metin" }` |
| Kanal seç | `PUT http://localhost:8081/api/campaigns/{id}/channels` | `{ "version": 5, "channels": ["sms"] }` |
| Önizle | `GET http://localhost:8081/api/campaigns/{id}/previews` | |
| Onayla | `POST http://localhost:8081/api/campaigns/{id}/approval` | `{ "version": 6 }` |
| Gönderimleri listele | `GET http://localhost:8081/api/campaigns/{id}/deliveries?status=failed&channel=sms` | |
| İzni değiştir | `PUT http://localhost:8081/api/users/{userId}/consents/sms` | `{ "isGranted": false }` |

`{id}` ilk yanıttadır. Her değişiklik `version` değerini bir artırır; sonraki istekte son yanıttaki değer gönderilir. Temiz kurulumda bu brief 791 kişi bulur.

Onay `version` değerini artırmaz. Onaylanan kampanya artık değiştirilemez ve gönderim hemen başlar. İlerleme arayüzde veya canlı akışta görünür:

```bash
curl -N http://localhost:8081/api/campaigns/{id}/events
```

Bütün kampanyaların toplamı veritabanındadır:

```bash
docker compose exec postgres psql -U composer -c "SELECT channel, status, status_reason, count(*) FROM deliveries GROUP BY 1, 2, 3 ORDER BY 1, 2"
```

| `status` | Anlamı |
| --- | --- |
| `queued` | Sırada veya tekrar denenmeyi bekliyor |
| `sending` | Bir worker'ın elinde |
| `sent` | Provider kabul etti |
| `skipped` | İzin onaydan sonra çekildi, gönderilmedi |
| `failed` | Gitmediği kesin |
| `unknown` | Yanıt alınamadı, gitmiş olabilir |

Örnek brief'in 1.267 mesajı 10 ile 30 saniye arasında biter: her kanal saniyede en fazla 90 mesaj yollar, ara sıra gelen 429 bütün kanalı kısa süre durdurur, hata alan mesajlar da beklenip yeniden denenir. Hız, deneme sayısı ve bekleme süreleri `compose.yaml` içindeki `worker` servisindedir. Bir worker çökerse elindeki mesajları 30 saniye sonra diğeri devralır.

Metin üretimi parça parça gelir (server-sent events). Son event `completed` ise kampanya kaydedilmiştir; limit raporu `limitReport`, onayı durduran nedenler `approvalBlockers` alanındadır. Akışı terminalde görmek için:

```bash
curl -N -X POST http://localhost:8081/api/campaigns/{id}/content -H "Content-Type: application/json" -d '{"version": 3}'
```

### Gerçek Claude ile çalıştırma

`.env.example` dosyasını `.env` adıyla kopyala, `ANTHROPIC_API_KEY` değerini yaz ve `docker compose up --build` ile yeniden aç. Hangisinin çalıştığı <http://localhost:8081/api/system> adresinde görünür. Her üretim ücretlidir; aynı brief 7 gün içinde yeni bir kampanyada tekrar gelirse kayıtlı cevap kullanılır. Kural veya metin zaten varken yapılan istek "yeniden üret" sayılır ve yeni cevap alır.

Claude hata verirse API açık hata döner, mock LLM'e geçmez.

### Mock LLM'in sınırı

Mock LLM şehir, sepete ekleme, satın alma ve süreyi anlar. Çeviremediği sayı, şehir veya "veya" için `clarificationQuestion` alanında soru sorar. Kelime kalıplarıyla çalıştığı için "VIP müşteri" gibi tanımadığı sözleri atlayabilir; çalışacak kuralı `description` alanından kontrol et.

## Mock provider'ı deneme

Mock provider gerçek SMS ve email servisinin yerine geçer, kimseye mesaj göndermez. Dışarıya port açmaz, bu yüzden istek container içinden atılır (Windows'ta Git Bash ile):

```bash
docker compose exec mockprovider wget -Y off -qO- --header "Idempotency-Key: deneme-1" --post-data '{"channel":"sms","to":"+905000000001","subject":null,"body":"Merhaba"}' http://127.0.0.1:8080/messages
```

Aynı komut ikinci kez çalışınca aynı `providerMessageId` döner, yeni mesaj oluşmaz. Ara sıra gelen gecikme, 503, 429 ve kopma bilerek üretilir; oranları `compose.yaml` içindeki `FAULT_...` değerleridir. Ayrıntı: [docs/api.md](docs/api.md) bölüm 8.

## Ölçümler

`api` ve `worker` Prometheus biçiminde `/metrics` sunar. `worker` dışarıya port açmaz:

```bash
curl http://localhost:8081/metrics
docker compose exec worker wget -Y off -qO- http://127.0.0.1:8080/metrics
```

İkinci komut tek worker'ı okur; ikincisi için `exec --index 2 worker` yaz. Metriklerin listesi [docs/architecture.md](docs/architecture.md) bölüm 7'dedir.

## Test

```bash
make test
```

Formatter, linter, tip kontrolü ve testler container içinde çalışır. Son adım uçtan uca testlerdir: gerçek bir tarayıcı (Chromium) uygulamayı baştan sona kullanır. Key ve internet gerekmez, `.env` içinde key olsa da kullanılmaz. Çalışan uygulamaya ve verisine dokunmaz. İlk çalıştırma yaklaşık 1 GB'lık tarayıcı imajını indirir.

Uçtan uca bir test kalırsa ekran görüntüsü ve adım kaydı (`trace.zip`) `frontend/test-results/` altındadır. Kaydı <https://trace.playwright.dev> sayfasına sürükleyerek aç; dosya tarayıcında kalır.

`make` yoksa aynı iş aşağıdadır. `-p` değerini silme: `down -v` yalnızca test veritabanını silsin diye oradadır.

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

## Eval

`evals/briefs.json` içindeki 23 brief'i çalıştırır, seçilen kişileri beklenenlerle karşılaştırır ve raporu `evals/results/` altına yazar:

```bash
make eval
```

`.env` içinde `ANTHROPIC_API_KEY` varsa Claude'u ölçer ve ücretlidir. Yoksa mock LLM çalışır; o rapor yalnızca düzeneği sınar ve mock'un anlamadığı brief'ler yanlış görünür. Çalışan uygulamaya ve verisine dokunmaz. `make` yoksa aynı iş aşağıdadır. `-p` değerini silme: `down -v` yalnızca eval veritabanını silsin diye oradadır.

```bash
docker compose -p smart-campaign-composer-eval -f compose.yaml -f compose.eval.yaml down -v
docker compose -p smart-campaign-composer-eval -f compose.yaml -f compose.eval.yaml build setup eval
docker compose -p smart-campaign-composer-eval -f compose.yaml -f compose.eval.yaml run --rm eval
docker compose -p smart-campaign-composer-eval -f compose.yaml -f compose.eval.yaml down -v
```

Ölçüler ve hedefler [docs/llm-design.md](docs/llm-design.md) bölüm 8'dedir.

## Mimari

- **Frontend:** Vue 3, TypeScript
- **Backend:** Go; ayrı `api` ve `worker` süreçleri
- **Veri, kuyruk ve hız sınırı:** PostgreSQL
- **LLM:** Claude API; API key yoksa mock LLM

Claude yalnızca öneri üretir. Backend çıktıyı doğrular, insan onaylar, worker'lar gönderir.

## Dokümanlar

| Dosya | İçerik |
| --- | --- |
| [docs/case.md](docs/case.md) | Case tanımı |
| [docs/architecture.md](docs/architecture.md) | Sistem mimarisi ve bilinen sınırlar |
| [docs/llm-design.md](docs/llm-design.md) | Prompt, JSON şema, doğrulama, eval |
| [docs/api.md](docs/api.md) | API sözleşmesi |
| [DECISIONS.md](DECISIONS.md) | Onaylanan kararlar ve nedenleri |
| [CLAUDE.md](CLAUDE.md) | Kod yazan ajanın kuralları |

`docs/reviews/`, `.codex/` ve `.agents/`, salt okunur AI reviewer'ların tanımı ve engelleridir. `.agents/` altındaki Antigravity engeli şu an kapalıdır.
