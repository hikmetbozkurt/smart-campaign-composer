export const texts = {
  locale: 'tr-TR',
  appTitle: 'Composer',
  menu: {
    label: 'Ana menü',
    campaigns: 'Kampanyalar',
    sendings: 'Gönderimler',
    position: 'Konum',
    draft: 'Taslak',
  },
  themes: { light: 'Açık tema', dark: 'Koyu tema' },
  loadingCampaign: 'Kampanya açılıyor…',
  changedWhileDisconnected:
    'Bağlantı koptu ve kampanya bu sırada değişti. Devam etmeden önce güncel hali yükle.',
  connectionLost: 'Sunucudan cevap alınamadı. Bağlantını kontrol edip tekrar dene.',

  systemStatusTitle: 'Sistem durumu',
  checkAgain: 'Yeniden kontrol et',
  systemStatus: {
    checking: 'Kontrol ediliyor…',
    ready: 'Sistem hazır',
    databaseUnavailable: 'Sunucu çalışıyor, veritabanına ulaşılamıyor',
    unreachable: 'Sunucuya ulaşılamıyor',
  },

  llm: {
    loading: 'Yapay zeka bilgisi alınıyor…',
    unavailable: 'Yapay zeka bilgisi alınamadı',
    mock: 'Mock LLM (demo)',
    claude: (model: string | null) => `Claude (${model ?? 'model bilinmiyor'})`,
  },

  failure: {
    retry: 'Tekrar dene',
    loadCurrent: 'Güncel hali yükle',
    conflictHint: 'Güncel hali yükleyince kaydetmediğin değişiklikler silinebilir.',
  },

  brief: {
    title: 'Brief',
    edit: 'Brief’i düzenle',
    explanation:
      'Claude brief’i okur, anladığı ifadelerin altını çizer. Kitleyi ve metinleri sen onaylamadan hiçbir şey gönderilmez.',
    // How the brief was read, under the words that are underlined.
    marks: {
      everyone: 'kitle: herkes',
      offer: 'mesajda',
      tone: 'üslup',
      unsupported: 'kurala çevrilemedi',
      condition: (name: string) => `kitle: ${name.toLocaleLowerCase('tr-TR')}`,
    },
    label: 'Kime, ne göndermek istiyorsun?',
    placeholder: 'Örneğin: Son 30 günde sepetine ürün ekleyip almayanlara %20 indirim hatırlat.',
    examplesTitle: 'Örnekle başla:',
    generate: 'Kitleyi ve metinleri üret',
    regenerate: 'Kitleyi ve metinleri yeniden üret',
    regenerateHint: 'Şu anki kitle ve metinlerin yerine yenileri gelir.',
    reset: 'Vazgeç',
    countCharacters: (count: number, limit: number) => `${count} / ${limit}`,
  },

  name: {
    label: 'Kampanya adı',
    unnamed: 'Adsız kampanya',
    edit: 'Kampanya adını değiştir',
    save: 'Adı kaydet',
    reset: 'Vazgeç',
  },

  audience: {
    title: 'Hedef kitle',
    generating: 'Brief okunuyor, kitle hesaplanıyor…',
    empty: 'Henüz kitle yok. Brief’ten üretince burada görünür.',
    matched: 'kişi eşleşti',
    calculatedAt: (time: string) => `${time} itibarıyla`,
    refresh: 'Kitleyi yenile',
    refreshing: 'Yenileniyor…',
    nobodyMatches: 'Bu kurala uyan kimse yok. Koşulu gevşet veya brief’i değiştir.',
    allUsersTitle: 'Bu kampanya herkese gidecek',
    allUsersHint: 'Kuralda hiçbir koşul yok. Bunu istemiyorsan brief’e kimlere gideceğini yaz.',
    unsupportedTitle: 'Bunlar kurala çevrilemedi, kitleyi etkilemiyor:',
    clarificationTitle: 'Brief’i netleştirmen gerekiyor',
    clarificationHint: 'Cevabı brief’e ekle ve yeniden üret.',
  },

  conditions: {
    hint: 'Hepsine birden uyan kişiler seçilir. Yeni koşul için brief’i değiştir.',
    removeCondition: (condition: string) => `Koşulu sil: ${condition}`,
    lastCondition: 'Son koşul silinemez.',
    apply: 'Uygula',
    applying: 'Uygulanıyor…',
    reset: 'Vazgeç',
    names: {
      'city.in': 'Şehir',
      'city.notIn': 'Şehir hariç',
      'cartAdded.withinDays': 'Sepete ekledi',
      'cartAdded.notWithinDays': 'Sepete eklemedi',
      'cartAdded.latestWithoutSubsequentEvent': 'Sepete ekledi',
      'purchase.withinDays': 'Satın aldı',
      'purchase.notWithinDays': 'Satın almadı',
      'purchaseCount.atLeast': 'Alışveriş sayısı',
      'purchaseCount.atMost': 'Alışveriş sayısı',
      'totalSpent.atLeast': 'Toplam harcama',
      'totalSpent.atMost': 'Toplam harcama',
      'registeredAt.withinDays': 'Kayıt oldu',
      'registeredAt.notWithinDays': 'Kayıt tarihi',
    } as Record<string, string>,
    // The text before and after the value, by operator.
    values: {
      withinDays: ['Son', 'gün'],
      notWithinDays: ['Son', 'gün'],
      latestWithoutSubsequentEvent: ['Son', 'gün'],
      atLeast: ['En az', ''],
      atMost: ['En fazla', ''],
      'registeredAt.notWithinDays': ['', 'günden eski'],
    } as Record<string, [before: string, after: string]>,
    units: { purchaseCount: 'kez', totalSpent: 'TL' } as Record<string, string>,
    subsequent: { purchase: { name: 'Satın almadı', value: 'Sepete ekledikten sonra' } } as Record<
      string,
      { name: string; value: string }
    >,
  },

  channels: {
    title: 'Kanal izinleri',
    hint: 'İşaretli kanallardan gönderilir.',
    lastChannel: 'İşaretli kanallardan gönderilir. En az bir kanal açık kalmalı.',
  },

  cities: {
    add: 'Şehir ekle…',
    addTo: (condition: string) => `${condition}: şehir ekle`,
    remove: (city: string) => `Şehri çıkar: ${city}`,
    lastCity: 'En az bir şehir kalmalı.',
    loading: 'Şehirler yükleniyor…',
    failed: 'Şehir listesi alınamadı.',
  },

  content: {
    title: 'Mesajlar',
    waiting: 'Kitle hazır olunca metinler burada yazılır.',
    writing: 'Metinler yazılıyor…',
    rewriting: (attempt: number) =>
      `Gelen cevap geçersizdi, metinler yeniden yazılıyor (${attempt}. deneme)…`,
    addVariable: 'Değişken ekle',
    variables: [
      { label: 'Ad', variable: '{{first_name}}' },
      { label: 'Soyad', variable: '{{last_name}}' },
      { label: 'Şehir', variable: '{{city}}' },
    ],
    fields: { smsBody: 'SMS metni', emailSubject: 'E-posta konusu', emailBody: 'E-posta metni' },
    channelNames: { sms: 'SMS', email: 'E-posta' },
    channelChoice: 'Kanal',
    channelClosed: 'Bu kanal kapalı, mesaj gitmez.',
    closedFlag: 'kapalı',
    limitFlag: 'limit aşıldı',
    save: 'Metinleri kaydet',
    saving: 'Kaydediliyor…',
    reset: 'Vazgeç',
    unsaved: 'Kaydedilmemiş değişiklik var. Sayaç ve önizleme yazdığın metne göre.',
    generate: 'Metinleri üret',
    regenerate: 'Yeniden üret',
    limitCount: (longest: number, limit: number) => `${longest} / ${limit}`,
    limitFits: (longest: number) => `En uzun hali ${longest} karakter, herkese sığıyor.`,
    limitExceeded: (exceeding: string, checked: string) =>
      `${checked} kişiden ${exceeding} kişide limit aşılıyor.`,
    bodyFits: 'Değişkenler doldurulmadan sayılır.',
    bodyExceeded: 'Metin bu uzunlukta kaydedilemez.',
    limitExcess: (excess: number) => `${excess} karakter kısalt.`,
  },

  previews: {
    title: 'Önizleme',
    recipients: 'Örnek alıcı',
    empty: 'Kitle ve metinler hazır olunca örnek alıcılar burada görünür.',
    nobodyReachable: 'Açık kanallardan ulaşılabilen kimse yok.',
    loading: 'Örnekler hazırlanıyor…',
    failed: 'Örnekler alınamadı.',
    outdated: 'Kampanya başka bir yerde değişti. Önizleme bu ekrandaki metne ait değil.',
    noConsent: { sms: 'Bu kişinin SMS izni yok.', email: 'Bu kişinin e-posta izni yok.' },
    channelClosed: { sms: 'SMS kanalı kapalı.', email: 'E-posta kanalı kapalı.' },
  },

  campaigns: {
    title: 'Önceki kampanyalar',
    sendingsTitle: 'Gönderimler',
    noSendings: 'Henüz onaylanmış kampanya yok.',
    loading: 'Kampanyalar yükleniyor…',
    empty: 'Henüz kampanya yok.',
    failed: 'Kampanyalar alınamadı.',
    statuses: {
      draft: 'Taslak',
      scheduled: 'Zamanlandı',
      sending: 'Gönderiliyor',
      completed: 'Tamamlandı',
      cancelled: 'İptal edildi',
    },
  },

  approval: {
    title: 'Onay durumu',
    step: 'Onay',
    open: 'Onaya geç',
    saved: 'Kaydedildi',
    approving: 'Onaylanıyor…',
    dialogTitle: (messages: string[]) => `${messages.join(', ')} gidecek. Gönderilsin mi?`,
    dialogWarning: 'Onaydan sonra gönderim hemen başlar.',
    dialogHint: 'Kampanya değiştirilemez, gönderim durdurulamaz.',
    narrowingHint: 'İzni veya uygunluğu bu arada biten kişiler onayda çıkar, sayı azalabilir.',
    messageCount: {
      sms: (count: string) => `${count} kişiye SMS`,
      email: (count: string) => `${count} kişiye e-posta`,
    },
    confirm: 'Onayla ve gönder',
    cancel: 'Taslağa dön',
    refreshHint: 'Kitle önizlemeden sonra değişmiş olabilir. Kitleyi yenileyip tekrar bak.',
    ready: 'Taslak onaya hazır.',
    blocked: 'Henüz onaya geçilemez.',
    busy: 'İşlem sürüyor, bitmesini bekle.',
    unsavedBrief: 'Brief değişti, taslak eski brief’e göre. Yeniden üret veya vazgeç.',
    unsaved: 'Kaydedilmemiş değişiklik var. Önce kaydet veya vazgeç.',
    blockers: {
      segmentMissing: 'Kitle henüz üretilmedi.',
      clarificationNeeded: 'Brief netleşmeli: hedef kitle bölümündeki soruyu cevapla.',
      audienceEmpty: 'Açık kanallardan ulaşılabilen kimse yok.',
      contentMissing: 'Metinler henüz yok.',
      limitExceeded: 'Bazı alıcılarda karakter limiti aşılıyor. Metni kısalt.',
    },
    warningsTitle: 'Onaydan önce bak',
    similarCampaign: (approvedAt: string) =>
      `Aynı kitle kuralı ve metinle bir kampanya zaten onaylandı (${approvedAt}).`,
    warnings: {
      numberNotInBrief: (field: string, values: string) =>
        `${field}: brief’te geçmeyen sayı var (${values}).`,
      linkNotInBrief: (field: string, values: string) =>
        `${field}: brief’te geçmeyen link var (${values}).`,
    },
  },

  tracking: {
    title: 'Gönderim',
    approvedAt: (time: string) => `${time} tarihinde onaylandı. Artık değiştirilemez.`,
    removedAtApproval: (count: string) =>
      `Önizlemeden sonra izni veya uygunluğu bittiği için çıkan kişi: ${count}`,
    connecting: 'Canlı durum bekleniyor…',
    connectionLost: 'Bağlantı koptu, yeniden bağlanılıyor. Sayılar son bilinen haldir.',
    total: (total: string) => `/ ${total} mesaj sonuçlandı`,
    counts: {
      waiting: 'Bekleyen',
      sent: 'Giden',
      failed: 'Başarısız',
      skipped: 'Atlanan (izin yok)',
      unknown: 'Belirsiz',
    },
    unknownHint: 'Belirsiz: cevap alınamadı, mesaj gitmiş olabilir.',
    rate: (count: string) => `Saniyede ${count} mesaj`,
    paused: (time: string) => `Hız sınırı (429): kanal ${time} saatine kadar bekliyor`,
  },

  deliveries: {
    title: 'Gönderim listesi',
    statusFilter: 'Durum',
    channelFilter: 'Kanal',
    all: 'Hepsi',
    snapshotHint: 'Durum seçiliyken liste kendiliğinden yenilenmez.',
    refresh: 'Listeyi yenile',
    loading: 'Liste yükleniyor…',
    empty: 'Bu seçime uyan gönderim yok.',
    columns: { person: 'Kişi', status: 'Durum', channel: 'Kanal', consent: 'İzin' },
    statuses: {
      queued: 'Bekliyor',
      sending: 'Gönderiliyor',
      sent: 'Gitti',
      failed: 'Başarısız',
      skipped: 'Atlandı',
      unknown: 'Belirsiz',
    },
    reasons: {
      consentWithdrawn: 'izin geri çekildi',
      attemptsExhausted: 'deneme hakkı bitti',
      deadlineExceeded: 'süre doldu',
      rejected: 'provider reddetti',
    } as Record<string, string>,
    attempts: (count: number) => `${count} deneme`,
    hasConsent: 'Var',
    noConsent: 'Yok',
    consentOf: (personAndChannel: string) => `İzin: ${personAndChannel}`,
    consentFailed: (personAndChannel: string) => `İzin değiştirilemedi: ${personAndChannel}`,
    consentHint: 'İzni kapatılan kişinin bekleyen mesajı sırası gelince atlanır, gönderilmez.',
    previous: 'Önceki',
    next: 'Sonraki',
    page: (page: number) => `Sayfa ${page}`,
  },
}

export const exampleBriefs = [
  {
    name: 'Terk edilmiş sepet',
    brief:
      'Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul’daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.',
  },
  {
    name: 'Geri kazanım',
    brief:
      'Son 90 günde alışveriş yapmamış Ankara ve İzmir’deki müşterilere %15 indirim gönder. Onları özlediğimizi söyle.',
  },
  {
    name: 'Teşekkür',
    brief: 'Son 7 günde alışveriş yapanlara kısa bir teşekkür mesajı gönder.',
  },
  {
    name: 'Herkese duyuru',
    brief: 'Bütün kullanıcılara yeni sezonun başladığını duyuran sıcak bir mesaj gönder.',
  },
]
