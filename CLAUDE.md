# Smart Campaign Composer — Kodlama Ajanı Kuralları

Bu doküman, bu repoda kod yazan ajanın (Claude Code) çalışma tarzını ve prensiplerini tanımlar.

**Admin:** Repoyu yöneten kişi. Nihai kararların sahibidir.

**Kapsam:** `docs/case.md` neyin yapılacağını, bu dosya nasıl yapılacağını belirler. Mimari `docs/architecture.md`, AI katmanı `docs/llm-design.md`, API sözleşmesi `docs/api.md`, onaylı kararlar `DECISIONS.md` içindedir; kod bunlara uyar. Her işe başlamadan ilgili gereksinimi `docs/case.md` içinden oku. İkisi çelişirse Admin'e sor.

## Çalışma tarzı

1. **Önce anla:** Değiştireceğin kodu ve onu kullanan yerleri oku. Var olan yapıyı yeniden kullan, aynı işi yapan ikinci bir yapı kurma.
2. **Kapsamda kal:** Yalnızca istenen işi yap. İlgisiz refactor veya ek özellik gerekiyorsa uygulama, Admin'e öner.
3. **Küçük adımlarla ilerle:** Her adım derlenir ve testleri geçer durumda bitsin.
4. **Doğrula:** İlgili testleri çalıştırmadan "bitti" deme. Çalışmayan veya denenmeyen bir şey varsa açıkça söyle.
5. **Kısa raporla:** Ne değişti, nasıl doğrulandı, ne açık kaldı.

## Skill'ler

Bu projede iki skill ağırlıklı kullanılır. Kurulu değilse aşağıdaki özet geçerlidir.

- **`ponytail`:** Kod yazarken. İşi eksiksiz çözen en küçük değişikliği yap; önce var olan kodu, sonra standart kütüphaneyi kullan.
- **`caveman`:** Admin'e yazılan sohbet yanıtlarında ve kapanış notlarında. Kısa cümle, basit kelime. Kod, commit mesajı ve dokümanlar normal dille yazılır.

Bir skill bu dosyayla çelişirse bu dosya geçerlidir. `ponytail` katmanları, dış bağımlılık interface'lerini, testleri veya güvenlik kontrollerini atlama gerekçesi değildir.

## Admin'e danışma

Şu durumlarda tahmin yürütme, seçenekleri artı ve eksileriyle sun, önerini belirt ve kararı bekle:

- Gereksinim belirsizse veya iki kural çelişiyorsa.
- Veritabanı, kuyruk, framework veya yeni bir bağımlılık seçilecekse.
- API sözleşmesi, veritabanı şeması veya mimari sınırlar değişecekse.
- Silme gibi geri alınması zor bir işlem gerekiyorsa.

Onaylanan önemli kararları nedeniyle birlikte `DECISIONS.md` dosyasına yaz.

## Mimari ve OOP

- **Katmanlar:** İş kuralları (domain), kullanım senaryoları (application) ve dış dünya (HTTP, veritabanı, kuyruk, Claude, provider) ayrı durur. Bağımlılık yalnızca içeriye doğrudur; domain hiçbir framework veya SDK'yı tanımaz.
- **Kapsülleme:** Bir nesnenin kuralları kendi içindedir. Geçersiz durumda nesne oluşturulamaz.
- **Dependency injection:** Bağımlılıklar constructor'dan verilir. Global değişken ve gizli singleton kullanılmaz.
- **Go'da OOP:** Go'da sınıf kalıtımı yoktur; struct, metot, küçük interface ve composition kullanılır.
- **Vue'da:** Component yalnızca görünümden sorumludur. Mantık composable'lara, API çağrıları servis katmanına aittir. Kod TypeScript ile yazılır.

| SOLID | Bu projede anlamı |
| --- | --- |
| Single Responsibility | Segment doğrulama, içerik üretimi ve gönderim ayrı birimlerdir. |
| Open/Closed | Yeni bir kanal, mevcut gönderim kodu değiştirilmeden yeni bir implementasyonla eklenir. |
| Liskov Substitution | Mock LLM ile gerçek Claude istemcisi aynı sözleşmeye uyar, birbirinin yerine geçer. |
| Interface Segregation | Interface'ler küçüktür; kullanan taraf ihtiyacı kadarını tanımlar. |
| Dependency Inversion | İş kuralları Claude'a, veritabanına ve provider'a interface üzerinden bağlanır. |

Soyutlamayı gerçek bir ihtiyaç için kur: dış bağımlılık, test veya ikinci bir implementasyon. "İleride lazım olur" gerekçe değildir.

## Hardcoded veri yok

- **Ortama göre değişenler** (adres, port, model adı, timeout, retry sayısı, rate limit) config'ten gelir. Config başlangıçta bir kez okunur ve doğrulanır; eksikse uygulama açık bir hatayla durur.
- **İş kuralı sabitleri** (SMS 160, email konusu 80 karakter gibi) tek bir yerde, anlamlı bir isimle tanımlanır.
- **Durum ve tür değerleri** (kanal, gönderim durumu) string olarak dağıtılmaz, tipli sabit veya enum olur.
- **Prompt'lar ve arayüz metinleri** kodun arasına gömülmez, ayrı dosyalarda tutulur.
- **Secret'lar** yalnızca ortam değişkeninden okunur; koda, loga, teste veya commit'e girmez. Her yeni değişken `.env.example` dosyasına sahte değerle eklenir.
- **Test verisi** isimlendirilmiş fixture veya builder'dan gelir.

## İsimlendirme

Değişken, fonksiyon, metot, parametre ve sabitlerde **camelCase** kullanılır. Dilin veya aracın zorunlu kıldığı istisnalar:

| Yer | Biçim | Örnek |
| --- | --- | --- |
| Go'da paket dışına açık isimler | PascalCase (derleyici kuralı) | `ValidateSegmentRule` |
| Tipler, class'lar, Vue component'leri | PascalCase | `CampaignPreview` |
| Go paketleri | küçük harf, tek kelime | `campaign` |
| JSON alanları | camelCase | `scheduledAt` |
| Veritabanı tablo ve kolonları | snake_case | `created_at` |
| Ortam değişkenleri | UPPER_SNAKE_CASE | `ANTHROPIC_API_KEY` |
| Kişiselleştirme değişkenleri | brief'teki biçim | `{{first_name}}` |

- **Anlaşılır:** İsim ne yaptığını tek başına anlatır. `data`, `temp`, `handle2`, `doStuff` gibi isimler kullanılmaz. `ctx`, `err` ve kısa döngülerdeki `i` serbesttir.
- **Unique:** Aynı isim iki farklı iş için, iki farklı isim aynı iş için kullanılmaz. Aynı interface'i uygulayan tiplerin ortak metot adları bu kuralın dışındadır.
- **Biçim:** Fonksiyonlar fiille başlar (`calculateAudienceSize`), boolean'lar soru gibi okunur (`isApproved`, `hasSmsConsent`).
- Koddaki isimler ve yorumlar İngilizcedir.

## Clean code

- Fonksiyonlar tek iş yapar ve kısadır. İç içe koşul yerine erken dönüş kullan.
- Tekrarlanan iş kuralını tek yerde topla. Yalnızca benzer görünen kodu zorla birleştirme.
- Yorum "ne" değil "neden" anlatır. Ölü kod, yorum satırına alınmış kod ve sahipsiz `TODO` bırakma.
- Hataları yutma. Go'da bağlam ekleyerek sar (`fmt.Errorf("...: %w", err)`); `panic` normal akışta kullanılmaz. Kullanıcıya iç hata detayı gösterme.
- Go kodu `gofmt` ve `go vet`, frontend kodu projenin formatter ve linter'ından temiz geçer.

## Güvenilirlik ve güvenlik

- **LLM çıktısı güvenilmezdir:** JSON şemasına ve iş kurallarına göre backend'de doğrulanır, asla SQL veya kod olarak çalıştırılmaz. Segment kuralı izinli alan ve operatör listesinden parametreli sorguya çevrilir. Geçersiz çıktı için sınırlı sayıda tekrar, sonra açık hata.
- **İnsan onayı:** Onaylanmamış kampanya gönderilemez. Bu kural yalnızca arayüzde değil, backend'de uygulanır.
- **İzin:** Kanal izni backend'de, gönderimden hemen önce de kontrol edilir.
- **Tek gönderim:** Aynı kişiye aynı mesajın iki kez gitmesi, idempotency key ve veritabanındaki unique kısıtla engellenir.
- **Retry:** Yalnızca geçici hatalarda (429, 5xx, timeout), artan bekleme ve jitter ile, üst sınırlı yapılır.
- **Dış çağrılar:** Hepsinde timeout ve `context` iptali bulunur. Başlatılan her goroutine'in nasıl biteceği bellidir; servis kapanırken eldeki işi güvenle bırakır.
- **Girdi:** Her dış girdi sınırda doğrulanır. Kullanıcı veya LLM içeriği arayüzde temizlenmeden HTML olarak basılmaz.
- **Log:** Yapılandırılmıştır; API key, email ve telefon içermez.

## Test

- Yeni davranış testiyle birlikte gelir; bug düzeltmesi, önce hatayı gösteren bir testle başlar.
- Testler gerçek API key ve ağ olmadan, mock LLM ile `make test` üzerinden çalışır.
- Başarı yolunun yanında hata yolları da test edilir: geçersiz LLM çıktısı, 429, timeout, çift gönderim, izinsiz kullanıcı, limit aşımı.
- Testler birbirinden bağımsızdır; saat ve rastgelelik dışarıdan verilir. Testi geçirmek için testi silme, atlama veya gevşetme.

## Komutlar

| İş | Komut |
| --- | --- |
| Uygulamayı aç | `docker compose up --build` |
| Bütün kontroller ve testler | `make test` |
| LLM doğruluğunu ölç (`.env` içinde key varsa ücretlidir) | `make eval` |
| Frontend kodunu biçimlendir | `frontend/` içinde `npm run format` |
| Go kodunu biçimlendir | `backend/` içinde `gofmt -w .` |

## Repo kuralları

- Commit ve push yalnızca Admin isteyince yapılır. Commit'ler küçük ve tek konuludur.
- `.codex/`, `.agents/`, `docs/reviews/` ve `docs/case.md` Admin istemeden değiştirilmez. Bunlar reviewer engelleri ve case tanımıdır.
- Kurulum, komut veya mimari değişirse `README.md` aynı işte güncellenir.
- `ai-sessions/` altına eklenecek kayıtlardan API key ve kişisel bilgiler temizlenir.
- Bu dosyanın Türkçe ve İngilizce bölümleri birlikte güncellenir.

## Bitti sayılma ölçütü

- [ ] İstenen davranış çalışıyor, `docs/case.md` ile uyumlu.
- [ ] `make test`, formatter ve linter temiz geçiyor; sonuçlar gerçekten görüldü.
- [ ] Hardcoded değer, secret, ölü kod ve belirsiz isim yok.
- [ ] Gerekli dokümanlar güncel, açık kalan noktalar raporda yazılı.

---

# Smart Campaign Composer — Coding Agent Rules (English)

This document defines the working style and principles of the agent (Claude Code) that writes code in this repo.

**Admin:** The person who manages the repo. The Admin owns all final decisions.

**Scope:** `docs/case.md` defines what to build; this file defines how to build it. The architecture is in `docs/architecture.md`, the AI layer in `docs/llm-design.md`, the API contract in `docs/api.md` and the approved decisions in `DECISIONS.md`; the code follows them. Before starting any task, read the relevant requirement in `docs/case.md`. If the two conflict, ask the Admin.

## Working style

1. **Understand first:** Read the code you will change and the places that use it. Reuse what exists; do not build a second structure that does the same job.
2. **Stay in scope:** Do only the requested work. If an unrelated refactor or extra feature seems needed, do not apply it; suggest it to the Admin.
3. **Work in small steps:** Every step ends with code that compiles and passes its tests.
4. **Verify:** Do not say "done" without running the relevant tests. State openly anything that does not work or was not tried.
5. **Report briefly:** What changed, how it was verified, what is still open.

## Skills

Two skills are used heavily in this project. If they are not installed, the summary below applies.

- **`ponytail`:** When writing code. Make the smallest change that fully solves the task; use existing code first, then the standard library.
- **`caveman`:** In chat replies and closing notes to the Admin. Short sentences, simple words. Code, commit messages and documents use normal language.

If a skill conflicts with this file, this file wins. `ponytail` is not a reason to skip the layers, the interfaces for external dependencies, tests or security checks.

## Consulting the Admin

In these cases, do not guess. Present the options with their advantages and disadvantages, state your recommendation, and wait for the decision:

- A requirement is unclear, or two rules conflict.
- A database, queue, framework or new dependency has to be chosen.
- An API contract, the database schema or an architectural boundary will change.
- An action that is hard to undo, such as a deletion, is needed.

Record important approved decisions, with their reasons, in `DECISIONS.md`.

## Architecture and OOP

- **Layers:** Business rules (domain), use cases (application) and the outside world (HTTP, database, queue, Claude, provider) are kept separate. Dependencies point inward only; the domain knows no framework or SDK.
- **Encapsulation:** An object holds its own rules. An object cannot be created in an invalid state.
- **Dependency injection:** Dependencies are passed through the constructor. Global variables and hidden singletons are not used.
- **OOP in Go:** Go has no class inheritance; use structs, methods, small interfaces and composition.
- **In Vue:** A component is responsible only for the view. Logic belongs in composables, API calls in the service layer. Code is written in TypeScript.

| SOLID | What it means in this project |
| --- | --- |
| Single Responsibility | Segment validation, content generation and sending are separate units. |
| Open/Closed | A new channel is added as a new implementation, without changing the existing sending code. |
| Liskov Substitution | The mock LLM and the real Claude client follow the same contract and are interchangeable. |
| Interface Segregation | Interfaces are small; the consumer defines only what it needs. |
| Dependency Inversion | Business rules reach Claude, the database and the provider through interfaces. |

Create an abstraction for a real need: an external dependency, a test or a second implementation. "We may need it later" is not a reason.

## No hardcoded data

- **Values that vary by environment** (address, port, model name, timeout, retry count, rate limit) come from config. Config is read and validated once at startup; if something is missing, the application stops with a clear error.
- **Business rule constants** (such as 160 characters for SMS and 80 for the email subject) are defined in one place with a meaningful name.
- **Status and type values** (channel, delivery status) are not scattered as strings; they are typed constants or enums.
- **Prompts and interface texts** are not embedded in the code; they are kept in separate files.
- **Secrets** are read only from environment variables; they never enter code, logs, tests or commits. Every new variable is added to `.env.example` with a fake value.
- **Test data** comes from named fixtures or builders.

## Naming

Variables, functions, methods, parameters and constants use **camelCase**. Exceptions required by the language or tool:

| Where | Format | Example |
| --- | --- | --- |
| Go names exported from a package | PascalCase (compiler rule) | `ValidateSegmentRule` |
| Types, classes, Vue components | PascalCase | `CampaignPreview` |
| Go packages | lowercase, single word | `campaign` |
| JSON fields | camelCase | `scheduledAt` |
| Database tables and columns | snake_case | `created_at` |
| Environment variables | UPPER_SNAKE_CASE | `ANTHROPIC_API_KEY` |
| Personalization variables | the format in the brief | `{{first_name}}` |

- **Clear:** A name explains what it does on its own. Names such as `data`, `temp`, `handle2` and `doStuff` are not used. `ctx`, `err`, and `i` in short loops are allowed.
- **Unique:** One name is not used for two different jobs, and two names are not used for the same job. Method names shared by types that implement the same interface are outside this rule.
- **Form:** Functions start with a verb (`calculateAudienceSize`); booleans read like a question (`isApproved`, `hasSmsConsent`).
- Names and comments in the code are in English.

## Clean code

- Functions do one job and are short. Use early returns instead of nested conditions.
- Keep a repeated business rule in one place. Do not force together code that only looks similar.
- Comments explain "why", not "what". Do not leave dead code, commented-out code or ownerless `TODO`s.
- Do not swallow errors. In Go, wrap them with context (`fmt.Errorf("...: %w", err)`); `panic` is not used in normal flow. Do not show internal error details to the user.
- Go code passes `gofmt` and `go vet` cleanly; frontend code passes the project's formatter and linter.

## Reliability and security

- **LLM output is untrusted:** It is validated in the backend against the JSON schema and the business rules, and is never executed as SQL or code. The segment rule is turned into a parameterized query from a list of allowed fields and operators. Invalid output gets a limited number of retries, then a clear error.
- **Human approval:** An unapproved campaign cannot be sent. This rule is enforced in the backend, not only in the interface.
- **Permission:** Channel permission is checked in the backend, including immediately before sending.
- **Single delivery:** An idempotency key and a unique constraint in the database prevent the same message from going to the same person twice.
- **Retry:** Only for temporary errors (429, 5xx, timeout), with increasing waits and jitter, up to a limit.
- **External calls:** All of them have a timeout and `context` cancellation. It is clear how every started goroutine ends; on shutdown, the service safely releases the work in hand.
- **Input:** Every external input is validated at the boundary. User or LLM content is not rendered as HTML in the interface without sanitization.
- **Logs:** They are structured and contain no API keys, emails or phone numbers.

## Testing

- New behavior comes with its test; a bug fix starts with a test that shows the bug.
- Tests run through `make test` with a mock LLM, without a real API key or network.
- Failure paths are tested as well as the success path: invalid LLM output, 429, timeout, duplicate sending, user without permission, exceeded limit.
- Tests are independent of each other; time and randomness are injected. Do not delete, skip or loosen a test to make it pass.

## Commands

| Task | Command |
| --- | --- |
| Start the application | `docker compose up --build` |
| All checks and tests | `make test` |
| Measure LLM accuracy (costs money when `.env` has a key) | `make eval` |
| Format frontend code | `npm run format` in `frontend/` |
| Format Go code | `gofmt -w .` in `backend/` |

## Repo rules

- Commit and push only when the Admin asks. Commits are small and cover a single subject.
- `.codex/`, `.agents/`, `docs/reviews/` and `docs/case.md` are not changed unless the Admin asks. They are the reviewer restrictions and the case definition.
- If setup, commands or architecture change, `README.md` is updated in the same task.
- API keys and personal information are removed from records added to `ai-sessions/`.
- The Turkish and English sections of this file are updated together.

## Definition of done

- [ ] The requested behavior works and complies with `docs/case.md`.
- [ ] `make test`, the formatter and the linter pass cleanly; the results were actually seen.
- [ ] There are no hardcoded values, secrets, dead code or unclear names.
- [ ] The necessary documents are up to date, and open points are stated in the report.
