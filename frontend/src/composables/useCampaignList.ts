import { onMounted, ref, shallowRef } from 'vue'

import { fetchCampaigns } from '../services/campaignService'
import type { CampaignSummary } from '../services/campaignTypes'

export function useCampaignList() {
  const campaigns = shallowRef<CampaignSummary[]>([])
  const campaignListStatus = ref<'loading' | 'loaded' | 'failed'>('loading')

  async function loadCampaigns() {
    campaignListStatus.value = 'loading'
    const loaded = await fetchCampaigns().catch(() => null)
    campaigns.value = loaded ?? []
    campaignListStatus.value = loaded ? 'loaded' : 'failed'
  }

  onMounted(loadCampaigns)

  return { campaigns, campaignListStatus, loadCampaigns }
}
