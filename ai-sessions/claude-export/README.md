# Claude oturum export'ları

Bu klasörde Claude ile yapılan 28 oturumun 2026-12-28 02:16 (UTC) anına kadarki kaydı var: 22 iş thread'i ve proje sohbetinin 6 oturumu. Kayıtlar oturum geçmişinden bir script ile alındı, elle yazılmadı. Üst klasördeki `claude*.md` dosyaları 2026-12-27 16:12 (UTC) anına kadarki konuşmaların yalnızca mesajlardan oluşan, elle aktarılmış okunabilir halidir.

Kayıtlar dört seferde alındı. Bir seferde kesilen oturumun sonraki kısmı `-devam`, `-devam-2` ve `-devam-3` ekli dosyalardadır. `proje-sohbeti-1b`, 1 ile 2 arasındaki proje sohbeti oturumudur.

Üst klasördeki `astra-1.jsonl` bu export'un parçası değildir. GPT (Astra) sohbetinin son bölümünün elle kopyalanmış metninden dönüştürüldü: yalnızca mesajlar var, zamanlar kopyadaki dakika bilgisinden UTC'ye çevrildi, son mesajın zamanı kopyada yoktu.

Her satır bir JSON nesnesidir:

- `time`: UTC zaman
- `role`: `Admin` (repo sahibi), `Claude`, `Koordinatör` (işi thread'e veren Claude oturumu) veya `tool`
- `text`: mesaj metni
- `tool` ve `input`: Claude'un çalıştırdığı araç veya komut
- `result`: aracın çıktısı

Aynı mesaj hem proje sohbetinde hem ilgili thread'de görünebilir.

**Maskelenenler:** Repo sahibinin adı (`[Admin]`), email, hesap ve oturum kimlikleri, bilgisayar adı, özel case linki (`[maskelendi: ...]`).

**Çıkarılanlar:** Platformun kendi sistem metinleri ve bildirimleri, skill metinleri, kullanım kayıtları, eski mesajların tekrarları, düşünme blokları ve ikili veri (`[çıkarıldı: ...]`).
