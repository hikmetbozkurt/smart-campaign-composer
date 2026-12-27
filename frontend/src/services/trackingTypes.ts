// The live state and the deliveries of docs/api.md, sections 3.2 and 6.2.
import type { CampaignStatus, Channel } from './campaignTypes'

export const deliveryStatuses = [
  'queued',
  'sending',
  'sent',
  'failed',
  'skipped',
  'unknown',
] as const
export type DeliveryStatus = (typeof deliveryStatuses)[number]

export interface ChannelProgress extends Record<DeliveryStatus, number> {
  sentPerSecond: number
  /** Null while the channel may send. */
  pausedUntil: string | null
}

export interface Progress {
  status: CampaignStatus
  channels: Partial<Record<Channel, ChannelProgress>>
}

export interface Delivery {
  id: string
  userId: number
  firstName: string
  lastName: string
  city: string
  channel: Channel
  status: DeliveryStatus
  statusReason: string | null
  attemptCount: number
  hasConsent: boolean
}

export interface DeliveryPage {
  deliveries: Delivery[]
  nextCursor: string | null
}

/** An empty value selects everything. */
export interface DeliveryFilter {
  status: DeliveryStatus | ''
  channel: Channel | ''
}
