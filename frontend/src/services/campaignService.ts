import { requestJson } from './apiClient'
import type {
  Campaign,
  CampaignSummary,
  Channel,
  Condition,
  ContentTexts,
  Preview,
} from './campaignTypes'

const campaignsPath = '/api/campaigns'
// As long as nginx waits: the api gives up on the LLM earlier and explains why.
const segmentTimeoutMs = 130_000

export function buildCampaignPath(campaignId: string) {
  return `${campaignsPath}/${encodeURIComponent(campaignId)}`
}

/** The only cities that a condition can have. */
export function fetchCities() {
  return requestJson<string[]>('GET', '/api/cities')
}

export function createCampaign(brief: string) {
  return requestJson<Campaign>('POST', campaignsPath, { brief })
}

/** The newest first. */
export function fetchCampaigns() {
  return requestJson<CampaignSummary[]>('GET', campaignsPath)
}

export function fetchCampaign(campaignId: string) {
  return requestJson<Campaign>('GET', buildCampaignPath(campaignId))
}

export function fetchPreviews(campaignId: string) {
  return requestJson<Preview[]>('GET', `${buildCampaignPath(campaignId)}/previews`)
}

export function changeBrief({ id, version }: Campaign, brief: string) {
  return requestJson<Campaign>('PUT', `${buildCampaignPath(id)}/brief`, { version, brief })
}

export function changeName({ id, version }: Campaign, name: string) {
  return requestJson<Campaign>('PUT', `${buildCampaignPath(id)}/name`, { version, name })
}

export function generateSegment({ id, version }: Campaign) {
  const path = `${buildCampaignPath(id)}/segment`
  return requestJson<Campaign>('POST', path, { version }, segmentTimeoutMs)
}

export function changeConditions({ id, version }: Campaign, conditions: Condition[]) {
  return requestJson<Campaign>('PATCH', `${buildCampaignPath(id)}/segment`, { version, conditions })
}

export function refreshAudience({ id, version }: Campaign) {
  return requestJson<Campaign>('POST', `${buildCampaignPath(id)}/audience`, { version })
}

export function changeContent({ id, version }: Campaign, contentTexts: ContentTexts) {
  return requestJson<Campaign>('PUT', `${buildCampaignPath(id)}/content`, {
    version,
    ...contentTexts,
  })
}

export function changeChannels({ id, version }: Campaign, channels: Channel[]) {
  return requestJson<Campaign>('PUT', `${buildCampaignPath(id)}/channels`, { version, channels })
}

/** Repeating it is safe: an approved campaign is returned as it is. */
export function approveCampaign({ id, version }: Campaign) {
  return requestJson<Campaign>('POST', `${buildCampaignPath(id)}/approval`, { version })
}
