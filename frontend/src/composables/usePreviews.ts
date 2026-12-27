import { ref, shallowRef, watch, type Ref } from 'vue'

import { ApiError } from '../services/apiClient'
import { fetchCampaign, fetchPreviews } from '../services/campaignService'
import type { Campaign, Preview } from '../services/campaignTypes'

export type PreviewStatus = 'loading' | 'loaded' | 'outdated' | 'failed'

/** Keeps the personalized examples in step with the campaign. */
export function usePreviews(campaign: Ref<Campaign | null>) {
  const previews = shallowRef<Preview[]>([])
  const previewStatus = ref<PreviewStatus>('loaded')

  async function loadPreviews() {
    const requested = campaign.value
    // The old messages no longer belong to the campaign on the screen.
    previews.value = []
    if (!requested?.content || !requested.audience) {
      previewStatus.value = 'loaded'
      return
    }
    previewStatus.value = 'loading'
    try {
      const loaded = await fetchPreviews(requested.id)
      // The previews carry no version. It only grows: if it is still ours afterwards, they are too.
      const { version } = await fetchCampaign(requested.id)
      // The campaign on the screen changed while waiting: a newer request decides.
      if (campaign.value !== requested) return
      const isCurrent = version === requested.version
      previews.value = isCurrent ? loaded : []
      previewStatus.value = isCurrent ? 'loaded' : 'outdated'
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      if (campaign.value === requested) previewStatus.value = 'failed'
    }
  }

  watch(campaign, loadPreviews, { immediate: true })

  return { previews, previewStatus, loadPreviews }
}
