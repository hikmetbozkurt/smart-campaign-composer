# Smart Campaign Composer

Pazarlamacının doğal dille yazdığı bir kampanya isteğini Claude ile hedef kitleye ve SMS ve email mesajlarına çeviren; onaya sunan ve gönderip durumunu canlı gösteren uçtan uca bir sistem kuracaksın.

- **Frontend:** Vue.js
- **Backend:** Go
- **LLM:** Claude API

## İş bağlamı

Insider One müşterileri her gün milyonlarca kişiye SMS ve email gönderiyor. Bir kampanya hazırlamak için kitleyi tanımlamak, her kanal için metin yazmak ve karakter limitlerine uymak gerekiyor. Bu case'te pazarlamacının yalnızca ne istediğini yazdığı, gerisini Claude'un önerdiği ve son kararı insanın verdiği bir araç kurmanı istiyoruz.

## Kullanıcı akışı

**Örnek brief**

> *“Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.”*

1. **Kitle çıkarılır**
   Claude brief'ten bir segment kuralı üretir, arayüz kaç kişiye gideceğini gösterir.
2. **Mesajlar üretilir**
   SMS ve email içeriği ekrana stream edilerek akar.
3. **İnsan onaylar**
   Pazarlamacı önizler, gerekirse düzenler ve onaylar.
4. **Gönderilir**
   Mesajlar kuyruk üzerinden mock provider'a gönderilir.
5. **Canlı izlenir**
   Dashboard gönderim durumunu gösterir.

Gerçek kimseye mesaj gitmez. Alıcılar senin oluşturacağın sahte kullanıcılardır, gönderim de senin yazacağın mock provider'a yapılır.

## Fonksiyonel gereksinimler

### Kitle

- Claude'un ürettiği segment kuralı backend'de doğrulanır; LLM çıktısı doğrudan SQL olarak çalıştırılmaz.
- İzni olmayan kullanıcıya o kanaldan mesaj gönderilmez.

### İçerik

- İçerik kanal limitlerine uymalı: SMS en fazla 160 karakter, email konusu en fazla 80 karakter.
- `{{first_name}}` gibi kişiselleştirme değişkenleri desteklenir.

### Gönderim

- Asenkron kuyruk, kanal başına saniyede en fazla 100 mesaj.
- Aynı kişiye aynı mesaj iki kez gitmez. Retry stratejisini sen tasarla.

### Takip

- Canlı gönderim durumu, metrics ve health check endpoint'leri.

## AI gereksinimleri

Case'in en önemli kısmı. Claude'u çağırmak yeterli değil; çıktısını güvenilir hale getirmeni bekliyoruz.

- **Doğrulama:** Claude'un çıktısı yapılandırılmış (JSON) olmalı ve backend'de kontrol edilmeli.
- **Test edilebilirlik:** testler gerçek API key olmadan, mock bir LLM ile çalışmalı.

## Kaynaklar

**Claude API key:** Uygulama key'i `.env` dosyasındaki `ANTHROPIC_API_KEY` değişkeninden okumalı; repoya bir `.env.example` ekle. Geliştirme sırasında mock bir LLM ile çalışabilir, gerçek modelle denemek istersen [Claude Console](https://platform.claude.com/)'dan kendi API key'ini alabilirsin.

Aşağıdakileri de kendin hazırlayacaksın:

- **Sahte kullanıcı verisi:** birkaç bin kullanıcılık bir seed. Hangi alanlara ihtiyaç olduğuna (ad, email, telefon, şehir, alışveriş geçmişi, kanal izinleri gibi) sen karar ver.
- **Mock SMS/email provider:** gerçek bir servisi taklit eden basit bir servis. Retry ve rate limit mantığını gerçekten test edebilmek için zaman zaman hata, gecikme ve 429 döndürmeli.

## Teknoloji

Frontend Vue.js, backend Go. Veritabanı, kuyruk ve kütüphaneler senin seçimin.

## Teslim edilecekler

- GitHub veya GitLab repository
- `docker compose up` ile tek komutla kurulum (seed verisi ve mock provider dahil)
- `make test` ile çalışan testler
- `README.md`: kurulum ve kısa mimari özeti
- `DECISIONS.md`: önemli kararların ve nedenleri
- `ai-sessions/`: Claude session export'ların (aşağıya bakın)

> **Kapsam notu:** Her şeyi yapmak yerine çekirdek akışı sağlam yapmanı tercih ederiz. Yetiştiremediklerini README'de belirtmen yeterli.

## Bonus (isteğe bağlı)

- Zamanlanmış gönderim
- A/B varyantları
- Kullanıcının diline göre içerik
- CI pipeline

## AI araçları kullanımı

Claude Code, Cursor gibi araçları kullanman serbest, hatta bekleniyor. Önemli olan üretilen kodu anlaman ve sahiplenmen.

Case boyunca Claude ile yaptığın **tüm çalışma session'larının export'larını** repodaki `ai-sessions/` klasörüne ekle (Claude Code'da `/export`, claude.ai'da paylaşım linki). Göndermeden önce API key ve kişisel bilgileri temizle.

> **Neden istiyoruz:** Kayıtları ne kadar AI kullandığına göre puanlamıyoruz. Problemi nasıl ele aldığını ve AI çıktısını nasıl doğruladığını görmek istiyoruz.

## Değerlendirme

| Kriter | Ağırlık |
| --- | --- |
| LLM entegrasyonu | %25 |
| Mimari ve kararlar | %20 |
| Backend güvenilirliği | %20 |
| Frontend | %20 |
| Test ve kod kalitesi | %15 |

---

# Smart Campaign Composer (English)

You will build an end-to-end system that uses Claude to turn a campaign request, written by a marketer in natural language, into a target audience and SMS and email messages; submits it for approval; then sends it and shows its status live.

- **Frontend:** Vue.js
- **Backend:** Go
- **LLM:** Claude API

## Business context

Insider One customers send SMS and email to millions of people every day. Preparing a campaign requires defining the audience, writing copy for each channel, and respecting character limits. In this case, we want you to build a tool where the marketer only writes what they want, Claude suggests the rest, and a human makes the final decision.

## User flow

**Example brief**

> *“Send a 30% discount reminder to users in Istanbul who added a product to their cart in the last 30 days but did not make a purchase. Keep it friendly but short.”*

1. **The audience is extracted**
   Claude generates a segment rule from the brief, and the interface shows how many people it will reach.
2. **The messages are generated**
   The SMS and email content is streamed to the screen.
3. **A human approves**
   The marketer previews, edits if necessary, and approves.
4. **It is sent**
   Messages are sent to the mock provider through a queue.
5. **It is tracked live**
   The dashboard shows the delivery status.

No messages go to real people. The recipients are fake users that you will create, and messages are sent to a mock provider that you will write.

## Functional requirements

### Audience

- The segment rule generated by Claude is validated in the backend; LLM output is not executed directly as SQL.
- No message is sent to a user through a channel for which they have not given permission.

### Content

- Content must respect channel limits: SMS at most 160 characters, email subject at most 80 characters.
- Personalization variables such as `{{first_name}}` are supported.

### Sending

- Asynchronous queue, at most 100 messages per second per channel.
- The same message is not sent to the same person twice. Design the retry strategy yourself.

### Tracking

- Live delivery status, metrics and health check endpoints.

## AI requirements

The most important part of the case. Calling Claude is not enough; we expect you to make its output reliable.

- **Validation:** Claude's output must be structured (JSON) and checked in the backend.
- **Testability:** tests must run with a mock LLM, without a real API key.

## Resources

**Claude API key:** The application must read the key from the `ANTHROPIC_API_KEY` variable in the `.env` file; add a `.env.example` to the repo. You can work with a mock LLM during development; if you want to try the real model, you can get your own API key from the [Claude Console](https://platform.claude.com/).

You will also prepare the following yourself:

- **Fake user data:** a seed of a few thousand users. You decide which fields are needed (such as name, email, phone, city, purchase history, channel permissions).
- **Mock SMS/email provider:** a simple service that imitates a real one. It should occasionally return errors, delays and 429s so that you can genuinely test the retry and rate limit logic.

## Technology

Frontend Vue.js, backend Go. The database, queue and libraries are your choice.

## Deliverables

- GitHub or GitLab repository
- Single-command setup with `docker compose up` (including seed data and the mock provider)
- Tests that run with `make test`
- `README.md`: setup and a short architecture summary
- `DECISIONS.md`: important decisions and the reasons for them
- `ai-sessions/`: your Claude session exports (see below)

> **Scope note:** We would rather you build the core flow solidly than do everything. It is enough to state in the README what you could not finish.

## Bonus (optional)

- Scheduled sending
- A/B variants
- Content based on the user's language
- CI pipeline

## Use of AI tools

You are free, and even expected, to use tools such as Claude Code and Cursor. What matters is that you understand and take ownership of the generated code.

Add the exports of **all working sessions** you have with Claude during the case to the `ai-sessions/` folder in the repo (`/export` in Claude Code, a share link in claude.ai). Remove API keys and personal information before submitting.

> **Why we ask for this:** We do not score the records by how much AI you used. We want to see how you approached the problem and how you verified the AI output.

## Evaluation

| Criterion | Weight |
| --- | --- |
| LLM integration | 25% |
| Architecture and decisions | 20% |
| Backend reliability | 20% |
| Frontend | 20% |
| Testing and code quality | 15% |
