import type { Campaign, Condition, ContentTexts, Preview } from '../services/campaignTypes'
import type { ChannelProgress, Delivery, Progress } from '../services/trackingTypes'

export const cityCondition: Condition = {
  id: 'c1',
  field: 'city',
  operator: 'in',
  values: ['İstanbul'],
  phrases: ['İstanbul'],
}

export const cartCondition: Condition = {
  id: 'c2',
  event: 'cartAdded',
  operator: 'latestWithoutSubsequentEvent',
  subsequentEvent: 'purchase',
  days: 30,
  phrases: ['Sepetini unutanlara'],
}

export const contentTexts: ContentTexts = {
  smsBody: 'Merhaba {{first_name}}!',
  emailSubject: 'Sepetin bekliyor',
  emailBody: 'Merhaba {{first_name}},\n\nGörüşürüz!',
}

export const ayse: Preview = {
  userId: 42,
  firstName: 'Ayşe',
  lastName: 'Kaya',
  city: 'İstanbul',
  sms: { body: 'Merhaba Ayşe!' },
  email: { subject: 'Sepetin bekliyor', body: 'Merhaba Ayşe,\n\nGörüşürüz!' },
}

/** A campaign that has only its brief. */
export function buildBriefCampaign(changes: Partial<Campaign> = {}): Campaign {
  return {
    id: '0b0f6c1e-5f0e-4d57-9f0a-3f1f7f0f2a11',
    version: 1,
    name: null,
    status: 'draft',
    brief: 'Sepetini unutanlara yaz',
    segment: null,
    audience: null,
    content: null,
    channels: ['sms', 'email'],
    limitReport: null,
    approvalBlockers: ['segmentMissing', 'contentMissing'],
    warnings: [],
    createdAt: '2026-12-25T14:00:00Z',
    approvedAt: null,
    ...changes,
  }
}

export function buildSegmentCampaign(changes: Partial<Campaign> = {}): Campaign {
  return buildBriefCampaign({
    version: 2,
    name: 'Sepet hatırlatması',
    segment: {
      outcome: 'segment',
      conditions: [cityCondition, cartCondition],
      description: 'Şehir: İstanbul.',
      unsupportedRequests: [],
      clarificationQuestion: null,
      phrases: { everyone: [], offer: [], tone: [], unsupported: [] },
    },
    audience: {
      matched: 1140,
      sms: 850,
      email: 1020,
      calculatedAt: '2026-12-25T14:01:00Z',
      removedAtApproval: null,
      lengthGroups: [
        { firstName: 4, lastName: 4, city: 8, sms: 838, email: 1010 },
        { firstName: 18, lastName: 13, city: 8, sms: 12, email: 10 },
      ],
    },
    approvalBlockers: ['contentMissing'],
    ...changes,
  })
}

export function buildReadyCampaign(changes: Partial<Campaign> = {}): Campaign {
  return buildSegmentCampaign({
    version: 3,
    content: contentTexts,
    limitReport: {
      sms: { limit: 160, checked: 850, exceeding: 0, longest: 30, excess: 0 },
      emailSubject: { limit: 80, checked: 1020, exceeding: 0, longest: 16, excess: 0 },
    },
    approvalBlockers: [],
    ...changes,
  })
}

export function buildApprovedCampaign(): Campaign {
  const ready = buildReadyCampaign()
  return {
    ...ready,
    status: 'sending',
    approvedAt: '2026-12-25T14:05:00Z',
    audience: { ...ready.audience!, removedAtApproval: 3, lengthGroups: null },
  }
}

export function buildChannelProgress(changes: Partial<ChannelProgress> = {}): ChannelProgress {
  return {
    queued: 400,
    sending: 10,
    sent: 420,
    failed: 2,
    skipped: 6,
    unknown: 1,
    sentPerSecond: 88,
    pausedUntil: null,
    ...changes,
  }
}

export function buildProgress(changes: Partial<Progress> = {}): Progress {
  return { status: 'sending', channels: { sms: buildChannelProgress() }, ...changes }
}

export function buildDelivery(changes: Partial<Delivery> = {}): Delivery {
  return {
    id: 'd1',
    userId: 42,
    firstName: 'Ayşe',
    lastName: 'Kaya',
    city: 'İstanbul',
    channel: 'sms',
    status: 'queued',
    statusReason: null,
    attemptCount: 0,
    hasConsent: true,
    ...changes,
  }
}
