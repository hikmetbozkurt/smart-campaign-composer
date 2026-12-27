import { onMounted, onUnmounted, ref, shallowRef } from 'vue'

import { followProgress } from '../services/trackingService'
import type { Progress } from '../services/trackingTypes'

/** The live state of one approved campaign. After a lost connection the last known state stays. */
export function useCampaignProgress(campaignId: string) {
  const progress = shallowRef<Progress | null>(null)
  const isConnectionLost = ref(false)
  let stopFollowing = () => {}

  onMounted(() => {
    stopFollowing = followProgress(campaignId, {
      showProgress(current) {
        progress.value = current
        isConnectionLost.value = false
      },
      reportLostConnection() {
        isConnectionLost.value = true
      },
    })
  })
  onUnmounted(() => stopFollowing())

  return { progress, isConnectionLost }
}
