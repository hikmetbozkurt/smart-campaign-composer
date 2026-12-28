const campaignParameter = 'campaign'
const viewParameter = 'view'
const sendingsView = 'sendings'

export const startAddress = '/'
export const sendingsAddress = `/?${viewParameter}=${sendingsView}`

/** The list of the approved campaigns, without a form for a new one. */
export function isSendingsAddress() {
  return new URLSearchParams(window.location.search).get(viewParameter) === sendingsView
}

/** The open campaign is in the page address, so a page reload does not lose the draft. */
export function readCampaignId() {
  return new URLSearchParams(window.location.search).get(campaignParameter)
}

export function buildCampaignAddress(campaignId: string) {
  return `?${new URLSearchParams({ [campaignParameter]: campaignId })}`
}

export function writeCampaignId(campaignId: string | null) {
  const address = new URL(window.location.href)
  if (campaignId) address.searchParams.set(campaignParameter, campaignId)
  else address.searchParams.delete(campaignParameter)
  window.history.replaceState(null, '', address)
}
