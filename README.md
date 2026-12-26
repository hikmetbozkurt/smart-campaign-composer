# Smart Campaign Composer

Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitleye, SMS ve email metnine çeviren; insan onayından sonra gönderen ve durumu canlı gösteren uygulama.

Gerçek kimseye mesaj gitmez. Alıcılar sahtedir, gönderim mock provider'a yapılır.

**Durum:** Proje iskeleti, veritabanı tabloları, sahte kullanıcılar ve segment motoru (kural doğrulama, kitle seçme ve kaydetme) hazır. Segment motorunu çağıran API ve arayüz henüz yok.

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

## Test

```bash
make test
```

Formatter, linter, tip kontrolü ve testler container içinde çalışır. `make` yoksa aynı iş:

```bash
docker compose -f compose.test.yaml build
docker compose -f compose.test.yaml run --rm backend-test
docker compose -f compose.test.yaml run --rm frontend-test
docker compose -f compose.test.yaml down
```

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

`docs/reviews/`, `.codex/` ve `.agents/`, salt okunur AI reviewer'ların tanımı ve engelleridir.
