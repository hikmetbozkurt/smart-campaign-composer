# Smart Campaign Composer

Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitleye, SMS ve email metnine çeviren; insan onayından sonra gönderen ve durumu canlı gösteren uygulama.

Gerçek kimseye mesaj gitmez. Alıcılar sahtedir, gönderim mock provider'a yapılır.

**Durum:** Tasarım aşaması. Uygulama kodu henüz yok; kurulum adımları çalışan kodla birlikte buraya eklenecek.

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
