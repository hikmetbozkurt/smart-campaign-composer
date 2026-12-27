# Claude oturum export'ları

Bu klasörde Claude ile yapılan 25 oturumun 2026-12-27 23:19 (UTC) anına kadarki kaydı var: 19 iş thread'i ve proje sohbetinin 6 oturumu. Kayıtlar oturum geçmişinden bir script ile alındı, elle yazılmadı. Üst klasördeki `claude*.md` dosyaları 2026-12-27 16:12 (UTC) anına kadarki konuşmaların yalnızca mesajlardan oluşan, elle aktarılmış okunabilir halidir.

Kayıtlar iki seferde alındı. İlk seferde 2026-12-27 16:19 (UTC) anında kesilen üç oturumun devamı `-devam.jsonl` dosyalarındadır. `proje-sohbeti-1b`, 1 ile 2 arasındaki proje sohbeti oturumudur.

Her satır bir JSON nesnesidir:

- `time`: UTC zaman
- `role`: `Admin` (repo sahibi), `Claude`, `Koordinatör` (işi thread'e veren Claude oturumu) veya `tool`
- `text`: mesaj metni
- `tool` ve `input`: Claude'un çalıştırdığı araç veya komut
- `result`: aracın çıktısı

Aynı mesaj hem proje sohbetinde hem ilgili thread'de görünebilir.

**Maskelenenler:** Repo sahibinin adı (`[Admin]`), email, hesap ve oturum kimlikleri, bilgisayar adı, özel case linki (`[maskelendi: ...]`).

**Çıkarılanlar:** Platformun kendi sistem metinleri ve bildirimleri, skill metinleri, kullanım kayıtları, eski mesajların tekrarları, düşünme blokları ve ikili veri (`[çıkarıldı: ...]`).
