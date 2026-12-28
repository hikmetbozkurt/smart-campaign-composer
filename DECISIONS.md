# Kararlar

Admin'in onayladığı önemli teknik kararlar. Mimarinin bütünü `docs/architecture.md` içindedir.

## 1. Veritabanı, kuyruk ve hız sınırı: yalnızca PostgreSQL

**Tarih:** 24 Aralık 2026

**Karar:** Kampanya verisi, gönderim kuyruğu ve worker'ların ortak hız sınırı aynı PostgreSQL veritabanında durur. Sürüm 18'dir. Ayrı bir kuyruk veya önbellek servisi yoktur.

**Neden:**

- Onay ve gönderim satırları tek transaction'da yazılır. "Onaylandı ama kuyruğa girmedi" durumu oluşamaz.
- Unique kısıt ve satır kilidi, çift onayı ve iki worker'ın aynı işi almasını engeller.
- Hedef, kanal başına saniyede 100 mesajdır. Bu yük için ikinci bir sistem gerekmez.

**Değerlendirilen alternatifler:**

- **PostgreSQL + Redis:** Daha yüksek hız kaldırır. Ancak iki sistem arasında tutarlılık için ek kod ve bir servis daha gerektirir.
- **RabbitMQ:** Aynı tutarlılık sorununu taşır; gönderim durumu yine PostgreSQL'de tutulur.
- **River (PostgreSQL üzerinde Go kuyruğu):** Kuyruğu hazır verir. Gönderim durumu, lease ve ortak hız sınırı yine bizim kodumuzda kalır.

**Bedeli:** Çok yüksek hızda veritabanı darboğaz olur. O noktada kuyruk ayrı bir sisteme taşınır, gönderim kaydı PostgreSQL'de kalır.

## 2. SMS 160 karakter: değişkenler yerine konduktan sonra sayılır

**Tarih:** 24 Aralık 2026

**Karar:** SMS uzunluğu, `{{first_name}}` gibi değişkenler gerçek değerle değiştirildikten sonra ve kitledeki en uzun sonuca göre ölçülür. Kontrol backend'de, içerik üretilirken, düzenlenirken ve onayda yapılır.

**Neden:** Limit, alıcının gördüğü metin içindir. Böylece hiçbir alıcıya 160 karakteri aşan SMS gitmez.

**Değerlendirilen alternatif:** Şablonu olduğu gibi saymak. Daha basittir, ama uzun isimlerde gerçek mesaj sınırı aşabilir.

**Bedeli:** Kitledeki tek bir uzun isim, metne kalan yeri herkes için azaltır.

## 3. Frontend dili: TypeScript

**Tarih:** 24 Aralık 2026

**Karar:** Vue uygulaması TypeScript ile yazılır.

**Neden:** API yanıtlarının ve canlı event'lerin tipleri derlemede kontrol edilir; alan adı ve tip hataları tarayıcıya ulaşmadan görülür.

**Değerlendirilen alternatif:** JavaScript. Daha az kurulum ister, ama bu hatalar ancak çalışırken ortaya çıkar.

**Bedeli:** Tip tanımları yazılır ve derlemeye tip kontrolü adımı eklenir. Go ile ortak tip üretimi yoktur; tipler API sözleşmesiyle elle uyumlu tutulur.

## 4. Terk edilmiş sepet: event sırasına göre belirlenir

**Tarih:** 25 Aralık 2026

**Karar:** Kişi, son 30 gün içindeki en son sepete eklemesinden sonra satın alma yapmadıysa "sepeti terk etmiş" sayılır. Kural, önceden tanımlı `latestWithoutSubsequentEvent` operatörüyle ifade edilir. Aynı andaki event'lerde artan event `id` sırayı belirler.

**Neden:** 20 gün önce alışveriş yapıp 5 gün önce yeniden sepete ürün ekleyen kişi de hatırlatmanın hedefidir.

**Değerlendirilen alternatifler:**

- **"Son 30 günde sepete ekleme var, satın alma yok":** Daha basittir, ama yukarıdaki kişiyi kaçırır.
- **Kullanıcı satırında yalnızca son sepet ve son satın alma tarihi:** Sorgu kolaylaşır, ama aynı andaki iki event'in sırası bilinemez.

**Bedeli:** Event geçmişi ayrı tabloda tutulur ve sorgu biraz karmaşıklaşır.

## 5. Karakter limiti aşılırsa kampanya onaylanamaz

**Tarih:** 25 Aralık 2026

**Karar:** Tek bir uygun alıcıda bile kişiselleştirme sonrası limit aşılırsa backend onayı reddeder ve hiçbir gönderim satırı oluşturmaz. Pazarlamacı kaç alıcının, kaç karakter aştığını görür ve metni kendisi düzeltir.

**Neden:** Gidecek metne ve kitleye insan karar verir. Sessiz bir düzeltme, onaylanan şeyle gönderilen şeyi farklılaştırır.

**Değerlendirilen alternatifler:**

- **Otomatik kısaltma:** Anlamı bozabilir.
- **Aşan alıcıları dışlamak:** Kitle, pazarlamacı fark etmeden küçülür.
- **Claude'a otomatik yeniden yazdırmak:** Pazarlamacının gördüğü metin kendiliğinden değişir.

**Bedeli:** Tek bir uzun isim bütün kampanyayı bekletebilir.

## 6. Segment düzeltme: koşulun değeri değişir, koşul silinir

**Tarih:** 25 Aralık 2026

**Karar:** Pazarlamacı, Claude'un ürettiği koşulların değerini arayüzden değiştirebilir ve koşul silebilir. Koşul ekleyemez; bunun için brief'i değiştirip yeniden üretir. Son koşul silinemez.

**Neden:** Yanlış gün veya şehir, yeni AI çağrısı olmadan ve sonucu değiştirme riski olmadan düzelir. İnsan denetimi güçlenir.

**Değerlendirilen alternatifler:**

- **Yalnızca brief ile yeniden üretim:** En az iş, ama küçük bir düzeltme bile yeni çağrı ister ve doğru koşulları da değiştirebilir.
- **Koşul da eklenebilen tam görsel editör:** Daha güçlüdür, ama daha çok ekran ve test gerektirir.
- **Ham JSON düzenleme:** Pazarlamacı için uygun değildir.

**Bedeli:** Backend, elle değişen kuralı da LLM çıktısı gibi doğrulamalıdır.

## 7. Kanal seçimi: ikisi de açık gelir, onaydan önce kapatılabilir

**Tarih:** 25 Aralık 2026

**Karar:** Her kampanyada SMS ve email açık gelir. Pazarlamacı onaydan önce birini kapatabilir; en az biri açık kalır. Kapalı kanal için limit kontrolü yapılmaz ve gönderim satırı oluşmaz.

**Neden:** "Sadece SMS gönder" diyen bir brief karşılanır. Varsayılan akış değişmez.

**Değerlendirilen alternatif:** Her kampanyayı iki kanaldan göndermek. Daha yalındır, ama tek kanallık kampanya yapılamaz.

**Bedeli:** Kampanyaya bir alan, arayüze iki anahtar eklenir.

## 8. Bonus kapsamı: CI ve zamanlanmış gönderim

**Tarih:** 25 Aralık 2026

**Karar:** GitHub Actions her push'ta `make test` çalıştırır. Zamanlanmış gönderim, çekirdek akış bittikten sonra eklenir. A/B varyantları ve dile göre içerik yapılmaz.

**Neden:** CI, projenin temiz bir ortamda çalıştığını kanıtlar. Zamanlama için kuyrukta gereken alan zaten vardır; ayrı bir zamanlayıcı servis gerekmez.

**Değerlendirilen alternatifler:**

- **Yalnızca CI:** Daha az iş, ama kuyruğun hazır sunduğu bir özellik kullanılmaz.
- **Bonus yapmamak:** Bütün zaman çekirdeğe kalır, temiz ortam kanıtı elle yapılır.

**Bedeli:** Tarih seçimi, iptal ve ek testler gerekir.

## 9. Kütüphaneler

**Tarih:** 25 Aralık 2026

**Karar:** Go'da `pgx`, `goose`, `anthropic-sdk-go` ve Prometheus istemcisi; HTTP sunucusu için standart kütüphane. Frontend'de Vue 3, Vite, Vitest ve Playwright.

**Neden:** Her biri tek bir ihtiyacı karşılar: veritabanı, migration, Claude, metrik, test. Liste kısa kaldıkça bakım yükü azalır.

**Değerlendirilen alternatifler:**

- **Go web framework'ü (Gin, Echo):** Standart kütüphanenin yönlendirmesi bu API için yeterlidir.
- **ORM:** Kuyruk ve hız sınırı sorguları PostgreSQL'e özgüdür, SQL'in açıkça görünmesi gerekir.
- **Pinia:** Ekranlar arasında paylaşılan durum azdır, composable'lar yeter.
- **Vue Router:** Başta listedeydi, kurulmadı. Az sayıdaki ekranı sayfa adresindeki `?campaign=` ve `?view=` parametreleri seçer.

**Bedeli:** Sorgular ve satır eşlemeleri elle yazılır.

## 10. Benzer kampanya, sayı ve link: uyarı verilir, onay engellenmez

**Tarih:** 25 Aralık 2026

**Karar:** Son 24 saatte aynı kural ve metinle onaylanmış kampanya varsa veya metinde brief'te geçmeyen bir sayı ya da link varsa pazarlamacı uyarılır. Onay kilitlenmez.

**Neden:** Bu kontroller yaklaşıktır ve haklı durumları da işaretler. "Yüzde otuz" yazan brief için "%30" doğrudur; aynı kampanyayı bilerek yeniden göndermek de geçerlidir.

**Değerlendirilen alternatifler:**

- **Engellemek:** Yanlış alarm, doğru kampanyayı durdurur.
- **Hiç uyarmamak:** Yanlış indirim oranını yalnızca insan dikkati yakalar.

**Bedeli:** Uyarıyı görmezden gelen kişi hatalı kampanyayı gönderebilir.

## 11. Aynı brief için kayıtlı cevap kullanılır

**Tarih:** 25 Aralık 2026

**Karar:** Doğrulanmış LLM cevabı PostgreSQL'de 7 gün saklanır. Brief, model, effort, prompt sürümü ve şema sürümü birebir aynıysa yeni çağrı yapılmaz. Kayıtlı içerik de canlı cevapla aynı SSE akışıyla döner. "Yeniden üret" kaydı atlar.

**Neden:** Tekrarlanan brief için token harcanmaz ve cevap hemen gelir.

**Değerlendirilen alternatifler:**

- **Anlamca benzer brief'leri eşleştirmek:** Daha çok tasarruf eder, ama "30 gün" ile "60 gün" isteyen iki brief aynı kitleyi alabilir.
- **Bellekte saklamak:** Tablo gerekmez, ama süreç yeniden başlayınca kaybolur.

**Bedeli:** Bir tablo ve süresi dolan kayıtların temizliği eklenir.

## 12. Kitle önizlemede kaydedilir, onayda yalnızca daralır

**Tarih:** 25 Aralık 2026

**Karar:** Segment hesaplanınca seçilen kişiler kaydedilir. Onayda bu listeden hâlâ kurala uyan ve izni olanlar kalır, yeni kişi eklenmez. Pazarlamacı isterse kitleyi yeniler ve yeni sayıyı görerek onaylar.

**Neden:** İnsan, görmediği bir kişiye mesaj gitmesini onaylamış olmaz. İznini çeken veya satın alma yapan kişi de listede kalmaz.

**Değerlendirilen alternatifler:**

- **Onayda baştan hesaplamak:** Önizlemede olmayan kişiler kampanyaya girebilir.
- **Listeyi aynen dondurmak:** Arada satın alma yapan kişi hatırlatma alır.

**Bedeli:** Taslak başına kitle kadar satır saklanır. Önizlemeden sonra uygun hale gelen kişi, kitle yenilenmezse kampanyayı kaçırır.

## 13. Varsayılan model: Claude Haiku 5.5

**Tarih:** 25 Aralık 2026

**Karar:** Varsayılan model `claude-haiku-5-5`. Model adı config'ten gelir.

**Neden:** Şu anki Claude modelleri içinde en hızlısı ve en ucuzudur. Metnin akması ve denemeler için uygundur.

**Değerlendirilen alternatifler:**

- **Claude Sonnet 5.6:** Token başına yaklaşık 20 kat pahalıdır. Haiku eval hedeflerini tutturamazsa ilk adaydır.
- **Claude Opus 5.6:** Token başına yaklaşık 40 kat pahalıdır ve 30 günlük veri saklama ister.

**Bedeli:** Zor brief'lerde kural doğruluğu daha düşük olabilir. Bunu eval seti ölçer.

## 14. Ulaşmayan istek ile sonucu bilinmeyen istek ayrılır

**Tarih:** 25 Aralık 2026

**Karar:** Provider'a bağlantı hiç kurulamadıysa mesajın gitmediği kesindir; haklar bitince durum `failed` olur. Bağlantı kurulduktan sonraki kopma, timeout ve 5xx belirsizdir; çözülmezse durum `unknown` olur.

**Neden:** Dashboard ve metrikler doğru kalır. `unknown` yalnızca gerçekten gitmiş olabilecek mesajları gösterir.

**Değerlendirilen alternatif:** Bütün ağ hatalarını belirsiz saymak. Daha basittir, ama provider kapalıyken bütün mesajlar "gitmiş olabilir" görünür.

**Bedeli:** Hata sınıflandırması bağlantı anını izlemek zorundadır.

## 15. Frontend linter ve formatter: ESLint ve Prettier

**Tarih:** 25 Aralık 2026

**Karar:** Frontend kodu ESLint ve Prettier ile kontrol edilir, ikisi de `make test` içindedir. Go tarafında `gofmt` ve `go vet` kullanılır.

**Neden:** Kod kuralları formatter ve linter istiyor. İkisi de Vue ve TypeScript destekler.

**Değerlendirilen alternatif:** Yalnızca `vue-tsc`. Tip hatasını yakalar, biçimi ve hatalı kalıpları yakalamaz.

**Bedeli:** Yalnızca geliştirmede kullanılan birkaç paket eklenir.

## 16. İskelet üç servisle başlar

**Tarih:** 25 Aralık 2026

**Karar:** İlk adımda yalnızca `postgres`, `api` ve `web` kurulur. `setup`, `mockprovider` ve `worker` kendi işleriyle birlikte eklenir.

**Neden:** Tarayıcıdan veritabanına kadar olan yol gerçekten çalışır ve test edilir. Boş servis ve boş kod oluşmaz.

**Değerlendirilen alternatif:** Altı servisi birden kurmak. Yapı baştan tam görünür, ama üçü boş durur.

**Bedeli:** Compose dosyası sonraki adımlarda büyür.

## 17. Claude'un yorumu brief'in üzerinde gösterilir

**Tarih:** 28 Aralık 2026

**Karar:** Claude, her koşulu ve mesaj isteğini brief'in hangi sözünden çıkardığını yapılandırılmış çıktıda yazar (`phrases`). Backend yalnızca brief'te harfi harfine geçen sözleri tutar, arayüz bunların altını çizer. Claude kampanyaya kısa bir ad da önerir; ad düzenlenebilir ve `campaigns.name` alanında durur.

**Neden:** Pazarlamacı, brief'inin nasıl anlaşıldığını kendi metninde görür; yanlış yorum onaydan önce fark edilir. Sözler backend'de doğrulandığı için Claude'un uydurduğu bir söz ekrana çıkmaz.

**Değerlendirilen alternatifler:**

- **Arayüzde kelime eşleştirmek:** API değişmez, ama Claude'un yorumunu değil bizim tahminimizi gösterir.
- **Claude'dan başlangıç ve bitiş konumu istemek:** Model karakterleri güvenilir sayamaz.
- **Uymayan sözde cevabı yeniden istemek:** Doğru bir kural, yalnızca gösterim için ikinci kez ücret öder.

**Bedeli:** Segment cevabı biraz uzar. Brief'te olmayan söz sessizce atıldığı için bir koşul altı çizgisiz kalabilir; koşul yine hedef kitle bölümünde görünür.

## 18. Arayüz tasarımı: açık tema, serif ve sans-serif, gömülü yazı tipleri

**Tarih:** 28 Aralık 2026

**Karar:** Kırık beyaz, siyah ve turuncu renkler; brief için Source Serif 4, arayüz için Schibsted Grotesk, bölüm numaraları için IBM Plex Mono. Açık tema varsayılandır, koyu tema başlıktan seçilir ve tarayıcıda saklanır. Kitle, kanal izinleri, metin ve önizleme aynı ekrandadır. Yazı tipleri `@fontsource` paketleriyle uygulamanın içinden gelir.

**Neden:** En önemli bilgi brief'in nasıl anlaşıldığıdır; renk ve serif yazı dikkati oraya çeker. Gömülü yazı tipi dış sunucuya istek atmaz ve internetsiz ortamda da çalışır.

**Değerlendirilen alternatifler:**

- **Google Fonts bağlantısı:** Paket eklenmez, ama her ziyaretçi dış sunucuya bağlanır.
- **Sistem yazı tipleri:** Hiç dosya inmez, görünüm bilgisayara göre değişir.
- **Hazır bileşen kütüphanesi:** Daha hızlı kurulur, standart dashboard görünümü verir.

**Bedeli:** Üç paket eklenir (lisans OFL-1.1). Tarayıcı yalnızca gereken yazı dosyalarını indirir, Türkçe sayfada birkaç yüz KB.

## 19. SMS satır sonu içerebilir

**Tarih:** 28 Aralık 2026

**Karar:** SMS de email gibi selamlama, mesaj ve kapanıştan oluşur, aralarında boş satır vardır. Satır sonu yalnızca email konusunda yasaktır. Her satır sonu 160 karaktere sayılır.

**Neden:** Bitişik tek satır zor okunur, iki kanal aynı kampanyada farklı görünür.

**Değerlendirilen alternatif:** SMS'i tek satır tutmak. En az karakteri harcar, ama okunması zordur.

**Bedeli:** Boş satırlar ve kapanış yaklaşık 20 karakter alır. Sığmazsa Claude kapanışı yazmaz; pazarlamacı da silebilir.

## 20. Karakter sayacı ve önizleme yazarken tarayıcıda hesaplanır

**Tarih:** 28 Aralık 2026

**Karar:** Kampanya yanıtı `audience.lengthGroups` alanını taşır: ad, soyad ve şehir uzunluğu aynı olan kişilerin kanal başına sayısı. Tarayıcı her tuşta en uzun mesajı ve limiti aşan kişi sayısını bundan bulur. Kaydedilen metni backend yeniden kontrol eder, onaya yalnızca o karar verir.

**Neden:** Sayaç anında ve bütün alıcılar için doğru olmalıdır. En uzun ad ile en uzun soyad farklı kişilerde olabilir, bu yüzden değişken başına tek bir en uzun değer yetmez.

**Değerlendirilen alternatifler:**

- **Her tuşta backend'e sormak:** Tek hesap yeri kalır, ama sayaç gecikir ve gereksiz istek oluşur.
- **Bütün alıcıları tarayıcıya göndermek:** Kişisel veriyi gereksiz yere taşır.

**Bedeli:** Sayma kuralı ve limitler iki yerde durur. Uçtan uca test, canlı sonucun kayıttan sonraki sonuçla aynı olduğunu kontrol eder.

## 21. Yabancı site engeli ve günlük Claude sınırı

**Tarih:** 28 Aralık 2026

**Karar:** `api`, `ALLOWED_HOSTS` dışındaki adları ve başka siteden gelen istekleri reddeder. Claude'a 24 saatte en fazla 100 istek gider (`LLM_DAILY_REQUEST_LIMIT`).

**Neden:** Giriş olmadığı için açık bir web sayfası, tarayıcı üzerinden kampanya onaylatabilir veya para harcatabilirdi. Sınır, hata veya kötüye kullanımda zararı küçük tutar.

**Değerlendirilen alternatifler:**

- **Giriş ve CSRF token'ı:** Case giriş istemiyor; Go'nun hazır kontrolü yeterli.
- **Sayacı veritabanında tutmak:** Yeniden başlatmaya dayanır, ama yeni tablo gerekir. Kesin sınırı zaten Claude Console koyar.

**Bedeli:** Uygulama başka bir adla açılacaksa `ALLOWED_HOSTS` değişmelidir. `api` yeniden başlarsa sayaç sıfırlanır.
