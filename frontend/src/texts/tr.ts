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

  approval: {
    title: 'Onay durumu',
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
