// The campaign of docs/api.md, section 3.

export const channels = ['sms', 'email'] as const
export type Channel = (typeof channels)[number]

export interface Condition {
  id: string
  field?: string
  event?: string
  operator: string
  subsequentEvent?: string
  values?: string[]
  value?: number
  days?: number
}

export interface Segment {
  outcome: 'segment' | 'allUsers' | 'needsClarification'
  conditions: Condition[]
  description: string
  unsupportedRequests: string[]
  clarificationQuestion: string | null
}

export interface Audience {
  matched: number
  sms: number
  email: number
  calculatedAt: string
}

export interface ContentTexts {
  smsBody: string
  emailSubject: string
  emailBody: string
}
export type ContentField = keyof ContentTexts

export interface LimitCheck {
  limit: number
  checked: number
  exceeding: number
  longest: number
  excess: number
}

export interface LimitReport {
  sms?: LimitCheck
  emailSubject?: LimitCheck
}

export type ApprovalBlocker =
  'segmentMissing' | 'clarificationNeeded' | 'audienceEmpty' | 'contentMissing' | 'limitExceeded'

export interface ContentWarning {
  code: 'numberNotInBrief' | 'linkNotInBrief'
  field: ContentField
  values: string[]
}

export interface SimilarCampaignWarning {
  code: 'recentSimilarCampaign'
  campaignId: string
  approvedAt: string
}

export type CampaignWarning = ContentWarning | SimilarCampaignWarning

export interface Campaign {
  id: string
  version: number
  status: string
  brief: string
  segment: Segment | null
  audience: Audience | null
  content: ContentTexts | null
  channels: Channel[]
  limitReport: LimitReport | null
  approvalBlockers: ApprovalBlocker[]
  warnings: CampaignWarning[]
  createdAt: string
}

export interface Preview {
  userId: number
  firstName: string
  lastName: string
  city: string
  sms: { body: string } | null
  email: { subject: string; body: string } | null
}

export function createEmptyTexts(): ContentTexts {
  return { smsBody: '', emailSubject: '', emailBody: '' }
}
