import { requestJson } from './apiClient'
import { buildCampaignPath } from './campaignService'
import type { Delivery, DeliveryFilter, DeliveryPage, Progress } from './trackingTypes'

const reconnectDelayMs = 2_000

export interface ProgressListener {
  showProgress(progress: Progress): void
  reportLostConnection(): void
}

/** Follows the live state until the campaign ends or the returned function is called. */
export function followProgress(campaignId: string, listener: ProgressListener): () => void {
  let source: EventSource
  let reconnectTimer: ReturnType<typeof setTimeout> | undefined

  function connect() {
    source = new EventSource(`${buildCampaignPath(campaignId)}/events`)
    source.addEventListener('progress', (event) => {
      const progress = JSON.parse(event.data) as Progress
      // The server closes the stream after the last event. The browser would connect again.
      if (progress.status === 'completed' || progress.status === 'cancelled') source.close()
      listener.showProgress(progress)
    })
    source.addEventListener('error', () => {
      listener.reportLostConnection()
      // The browser connects again by itself, but gives up after an error page of the proxy.
      if (source.readyState === EventSource.CLOSED) {
        reconnectTimer = setTimeout(connect, reconnectDelayMs)
      }
    })
  }

  connect()
  return () => {
    clearTimeout(reconnectTimer)
    source.close()
  }
}

export function fetchDeliveries(campaignId: string, filter: DeliveryFilter, cursor = '') {
  const query = new URLSearchParams({ ...filter, cursor })
  return requestJson<DeliveryPage>('GET', `${buildCampaignPath(campaignId)}/deliveries?${query}`)
}

export function changeConsent({ userId, channel }: Delivery, isGranted: boolean) {
  return requestJson<object>('PUT', `/api/users/${userId}/consents/${channel}`, { isGranted })
}
