import { computed, reactive, ref, shallowRef, watch, type Ref } from 'vue'

import { ApiError } from '../services/apiClient'
import { changeConsent, fetchDeliveries } from '../services/trackingService'
import type { Delivery, DeliveryFilter, DeliveryPage, Progress } from '../services/trackingTypes'

export interface ConsentFailure {
  delivery: Delivery
  message: string
}

/** One page of the deliveries of a campaign, kept in step with its live state. */
export function useDeliveries(campaignId: string, progress: Ref<Progress | null>) {
  const filter = reactive<DeliveryFilter>({ status: '', channel: '' })
  // The cursors of the pages between the first one and the page on the screen.
  const cursors = ref<string[]>([])
  const page = shallowRef<DeliveryPage | null>(null)
  const failureMessage = ref('')
  // Apart from the failure of the list: the next refresh of the list must not hide it.
  const consentFailure = shallowRef<ConsentFailure | null>(null)
  const changingDeliveryId = ref<string | null>(null)
  const pageNumber = computed(() => cursors.value.length + 1)

  // The same for the page that was asked for last. It becomes the page on the screen when it arrives,
  // so a second click in the meantime asks for the same page again.
  let requestedCursors: string[] = []
  let lastRequest = 0
  let isLoading = false
  let isRefreshDue = false

  async function loadPage() {
    const request = ++lastRequest
    isLoading = true
    isRefreshDue = false
    const wantedCursors = requestedCursors
    try {
      const loaded = await fetchDeliveries(campaignId, filter, wantedCursors.at(-1))
      // Another page was asked for in the meantime.
      if (request !== lastRequest) return
      cursors.value = wantedCursors
      page.value = loaded
      failureMessage.value = ''
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      if (request === lastRequest) failureMessage.value = error.message
    } finally {
      if (request === lastRequest) isLoading = false
    }
    // The last event of a campaign must not be missed: nothing follows it.
    if (isRefreshDue && !isLoading) await loadPage()
  }

  /** With a status filter the rows would move under the pointer, so that list waits for the marketer. */
  function refreshWithProgress() {
    if (filter.status) return
    if (isLoading) isRefreshDue = true
    else void loadPage()
  }

  function openNextPage() {
    if (!page.value?.nextCursor) return
    requestedCursors = [...cursors.value, page.value.nextCursor]
    return loadPage()
  }

  function openPreviousPage() {
    requestedCursors = cursors.value.slice(0, -1)
    return loadPage()
  }

  async function toggleConsent(delivery: Delivery) {
    if (changingDeliveryId.value) return
    changingDeliveryId.value = delivery.id
    consentFailure.value = null
    try {
      await changeConsent(delivery, !delivery.hasConsent)
      await loadPage()
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      consentFailure.value = { delivery, message: error.message }
    } finally {
      changingDeliveryId.value = null
    }
  }

  watch(filter, () => {
    requestedCursors = []
    cursors.value = []
    page.value = null
    void loadPage()
  })
  watch(progress, refreshWithProgress)
  void loadPage()

  return {
    filter,
    page,
    pageNumber,
    failureMessage,
    consentFailure,
    changingDeliveryId,
    loadPage,
    openNextPage,
    openPreviousPage,
    toggleConsent,
  }
}
