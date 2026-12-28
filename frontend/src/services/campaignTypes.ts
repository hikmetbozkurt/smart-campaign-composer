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
  /** The words of the brief that the condition comes from. */
  phrases?: string[]
}

/** The words of the brief that do not lead to a condition. */
export interface BriefPhrases {
  everyone: string[]
  offer: string[]
  tone: string[]
  unsupported: string[]
}

export interface Segment {
  outcome: 'segment' | 'allUsers' | 'needsClarification'
  conditions: Condition[]
  description: string
  unsupportedRequests: string[]
  clarificationQuestion: string | null
  phrases: BriefPhrases
}

export interface Audience {
  matched: number
  sms: number
  email: number
  calculatedAt: string
  /** Null for a draft. */
  removedAtApproval: number | null
  /** Null after the approval. */
  lengthGroups: LengthGroup[] | null
}

/** People whose names and cities have the same numbers of characters, counted for each channel. */
export interface LengthGroup extends Record<Channel, number> {
  firstName: number
  lastName: number
  city: number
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

/** Why an approval was refused: the state of now, not of the preview. */
export type ApprovalBlockedDetails = Pick<Campaign, 'approvalBlockers' | 'limitReport'>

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

export type CampaignStatus = 'draft' | 'scheduled' | 'sending' | 'completed' | 'cancelled'

export interface CampaignSummary {
  id: string
  /** Null until the brief has an audience. */
  name: string | null
  status: CampaignStatus
  brief: string
  createdAt: string
}

export interface Campaign {
  id: string
  /** Null until the brief has an audience. */
  name: string | null
  version: number
  status: CampaignStatus
  brief: string
  segment: Segment | null
  audience: Audience | null
  content: ContentTexts | null
  channels: Channel[]
  limitReport: LimitReport | null
  approvalBlockers: ApprovalBlocker[]
  warnings: CampaignWarning[]
  createdAt: string
  /** Null for a draft. */
  approvedAt: string | null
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
