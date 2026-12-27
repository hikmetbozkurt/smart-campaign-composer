# Claude oturum export'ları

Bu klasörde Claude ile yapılan 17 oturumun 2026-12-27 16:19 (UTC) anına kadarki kaydı var: 13 iş thread'i ve proje sohbetinin 4 oturumu. Kayıtlar oturum geçmişinden bir script ile alındı, elle yazılmadı. Üst klasördeki `claude*.md` dosyaları aynı konuşmaların yalnızca mesajlardan oluşan, elle aktarılmış okunabilir halidir.

Her satır bir JSON nesnesidir:

- `time`: UTC zaman
- `role`: `Admin` (repo sahibi), `Claude`, `Koordinatör` (işi thread'e veren Claude oturumu) veya `tool`
- `text`: mesaj metni
- `tool` ve `input`: Claude'un çalıştırdığı araç veya komut
- `result`: aracın çıktısı

Aynı mesaj hem proje sohbetinde hem ilgili thread'de görünebilir.

**Maskelenenler:** Repo sahibinin adı (`[Admin]`), email, hesap ve oturum kimlikleri, bilgisayar adı, özel case linki (`[maskelendi: ...]`).

**Çıkarılanlar:** Platformun kendi sistem metinleri ve bildirimleri, skill metinleri, kullanım kayıtları, eski mesajların tekrarları, boş düşünme blokları ve ikili veri (`[çıkarıldı: ...]`).
