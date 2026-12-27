const campaignParameter = 'campaign'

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
