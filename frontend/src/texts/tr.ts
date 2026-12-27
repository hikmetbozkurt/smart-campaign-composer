export const texts = {
  locale: 'tr-TR',
  appTitle: 'Smart Campaign Composer',
  appDescription: 'Kampanya isteğini yaz; kitle ve mesaj önerilsin, kararı sen ver.',
  newCampaign: 'Yeni kampanya',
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
    label: 'Kime, ne göndermek istiyorsun?',
    placeholder: 'Örneğin: Son 30 günde sepetine ürün ekleyip almayanlara %20 indirim hatırlat.',
    examplesTitle: 'Örnek bir brief ile başla',
    generate: 'Kitleyi ve metinleri üret',
    regenerate: 'Kitleyi ve metinleri yeniden üret',
    regenerateHint: 'Şu anki kitle ve metinlerin yerine yenileri gelir.',
    reset: 'Önceki brief’e dön',
    countCharacters: (count: number, limit: number) => `${count} / ${limit} karakter`,
  },

  audience: {
    title: 'Kitle',
    generating: 'Brief okunuyor, kitle hesaplanıyor…',
    empty: 'Henüz kitle yok. Brief’ten üretince burada görünür.',
    matched: 'kişi kurala uyuyor',
    reachable: { sms: 'SMS izni olan', email: 'Email izni olan' },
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
    title: 'Koşulları düzelt',
    hint: 'Hepsine birden uyan kişiler seçilir. Yeni koşul için brief’i değiştir.',
    remove: 'Sil',
    removeCondition: (condition: string) => `Koşulu sil: ${condition}`,
    lastCondition: 'Son koşul silinemez.',
    apply: 'Uygula',
    applying: 'Uygulanıyor…',
    reset: 'Vazgeç',
    // The text before and after the value, by field or event and operator.
    sentences: {
      'city.in': ['Şehir:', ''],
      'city.notIn': ['Şu şehirler hariç:', ''],
      'cartAdded.withinDays': ['Son', 'günde sepete ekledi'],
      'cartAdded.notWithinDays': ['Son', 'günde sepete eklemedi'],
      'cartAdded.latestWithoutSubsequentEvent': [
        'Son',
        'günde sepete ekledi, sonrasında satın almadı',
      ],
      'purchase.withinDays': ['Son', 'günde satın aldı'],
      'purchase.notWithinDays': ['Son', 'günde satın almadı'],
      'purchaseCount.atLeast': ['En az', 'kez satın aldı'],
      'purchaseCount.atMost': ['En fazla', 'kez satın aldı'],
      'totalSpent.atLeast': ['Toplam harcaması en az', 'TL'],
      'totalSpent.atMost': ['Toplam harcaması en fazla', 'TL'],
      'registeredAt.withinDays': ['Son', 'günde kayıt oldu'],
      'registeredAt.notWithinDays': ['Kaydı', 'günden eski'],
    } as Record<string, [before: string, after: string]>,
  },

  cities: {
    add: 'Şehir ekle…',
    addTo: (condition: string) => `${condition} şehir ekle`,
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
    variablesHint: 'Kişiye göre değişenler: {{first_name}}, {{last_name}}, {{city}}',
    fields: { smsBody: 'SMS metni', emailSubject: 'Email konusu', emailBody: 'Email metni' },
    channelNames: { sms: 'SMS', email: 'Email' },
    channelClosed: 'Kapalı. Bu kanaldan mesaj gitmez.',
    lastChannel: 'En az bir kanal açık kalmalı.',
    save: 'Metinleri kaydet',
    saving: 'Kaydediliyor…',
    reset: 'Vazgeç',
    unsaved: 'Kaydedilmemiş değişiklik var. Limit ve önizleme son kayda göre.',
    generate: 'Metinleri üret',
    regenerate: 'Metinleri yeniden üret',
    limitFits: (longest: number, limit: number) =>
      `En uzun hali ${longest} / ${limit} karakter, herkese sığıyor.`,
    limitExceeded: (exceeding: string, checked: string, longest: number, limit: number) =>
      `${checked} kişiden ${exceeding} kişide limit aşılıyor. En uzun hali ${longest} / ${limit} karakter.`,
    limitExcess: (excess: number) => `${excess} karakter kısalt.`,
  },

  previews: {
    title: 'Önizleme',
    hint: 'Kitleden gerçek alıcılarla, gidecek haliyle.',
    recipients: 'Örnek alıcılar',
    empty: 'Kitle ve metinler hazır olunca örnek alıcılar burada görünür.',
    nobodyReachable: 'Açık kanallardan ulaşılabilen kimse yok.',
    loading: 'Örnekler hazırlanıyor…',
    failed: 'Örnekler alınamadı.',
    outdated: 'Kampanya başka bir yerde değişti. Önizleme bu ekrandaki metne ait değil.',
    noConsent: { sms: 'Bu kişinin SMS izni yok.', email: 'Bu kişinin email izni yok.' },
    channelClosed: { sms: 'SMS kanalı kapalı.', email: 'Email kanalı kapalı.' },
  },

  campaigns: {
    title: 'Önceki kampanyalar',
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
    open: 'Onayla',
    approving: 'Onaylanıyor…',
    dialogTitle: 'Kampanya gönderilsin mi?',
    dialogHint:
      'Onaydan sonra gönderim hemen başlar. Kampanya değiştirilemez, gönderim durdurulamaz.',
    narrowingHint: 'İzni veya uygunluğu bu arada biten kişiler onayda çıkar, sayı azalabilir.',
    messageCount: (count: string) => `${count} mesaj`,
    channelClosed: 'Kapalı',
    confirm: 'Onayla ve gönder',
    cancel: 'Vazgeç',
    refreshHint: 'Kitle önizlemeden sonra değişmiş olabilir. Kitleyi yenileyip tekrar bak.',
    ready: 'Taslak onaya hazır.',
    blocked: 'Taslak henüz onaylanamaz:',
    busy: 'İşlem sürüyor, bitmesini bekle.',
    unsavedBrief: 'Brief değişti, taslak eski brief’e göre. Yeniden üret veya önceki brief’e dön.',
    unsaved: 'Kaydedilmemiş değişiklik var. Önce kaydet veya vazgeç.',
    blockers: {
      segmentMissing: 'Kitle henüz üretilmedi.',
      clarificationNeeded: 'Brief netleşmeli: kitle kartındaki soruyu cevapla.',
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
    finished: (finished: string, total: string) => `${finished} / ${total} mesaj sonuçlandı`,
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
    columns: { person: 'Kişi', channel: 'Kanal', status: 'Durum', consent: 'İzin' },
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
    withdraw: 'İzni kapat',
    grant: 'İzni aç',
    changeConsent: (action: string, personAndChannel: string) => `${action}: ${personAndChannel}`,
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
