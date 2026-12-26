package seed

// The lists include long names on purpose: they push personalized messages over the channel limits.
var (
	firstNames = []string{
		"Ayşe", "Mehmet", "Fatma", "Mustafa", "Zeynep", "Ahmet", "Elif", "Ali", "Merve", "Hüseyin",
		"Esra", "Emre", "Büşra", "Can", "İrem", "Burak", "Şeyma", "Oğuz", "Gül", "Çağrı",
		"Defne", "Ömer", "Nazlı", "Kerem", "Ece", "Yusuf", "Selin", "Umut", "Derya", "Işıl",
		"Abdurrahman", "Muhammed Mustafa", "Fatma Zehra", "Ayşe Nur", "Gülşah", "Tuğçe", "Barış", "Ufuk", "Su", "Nurettin Alparslan",
	}
	lastNames = []string{
		"Yılmaz", "Kaya", "Demir", "Çelik", "Şahin", "Yıldız", "Yıldırım", "Öztürk", "Aydın", "Özdemir",
		"Arslan", "Doğan", "Kılıç", "Aslan", "Çetin", "Kara", "Koç", "Kurt", "Özkan", "Şimşek",
		"Polat", "Korkmaz", "Çakır", "Erdoğan", "Ateş", "Güneş", "Aksoy", "Bulut", "Işık", "Karaosmanoğlu",
	}
	// A repeated city gets a larger share of the users.
	cities = []string{
		"İstanbul", "İstanbul", "İstanbul", "İstanbul", "İstanbul", "İstanbul",
		"Ankara", "Ankara", "Ankara", "İzmir", "İzmir",
		"Bursa", "Antalya", "Adana", "Konya", "Gaziantep", "Kayseri", "Eskişehir", "Trabzon", "Diyarbakır",
	}
)
