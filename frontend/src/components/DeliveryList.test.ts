import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'

import { createConnectionLostError } from '../services/apiClient'
import { changeConsent, fetchDeliveries } from '../services/trackingService'
import type { DeliveryPage } from '../services/trackingTypes'
import { buildDelivery, buildProgress } from '../testing/campaignFixtures'
import { texts } from '../texts/tr'
import DeliveryList from './DeliveryList.vue'

vi.mock('../services/trackingService')
const fetchMock = vi.mocked(fetchDeliveries)

const queued = buildDelivery()
const firstPage: DeliveryPage = { deliveries: [queued], nextCursor: 'd1' }
const lastPage: DeliveryPage = { deliveries: [buildDelivery({ id: 'd2' })], nextCursor: null }

beforeEach(() => {
  fetchMock.mockImplementation(async (_, __, cursor) => (cursor ? lastPage : firstPage))
})
afterEach(() => vi.resetAllMocks())

async function openList() {
  const list = mount(DeliveryList, { props: { campaignId: 'c1', progress: null } })
  await flushPromises()
  return list
}

function readLastRequest() {
  const [, filter, cursor] = fetchMock.mock.lastCall!
  return { ...filter, cursor }
}

it('goes forward and back, and starts over with a new filter', async () => {
  const list = await openList()
  expect(list.get('.previousPage').attributes('disabled')).toBeDefined()

  await list.get('.nextPage').trigger('click')
  await flushPromises()
  expect(readLastRequest()).toEqual({ status: '', channel: '', cursor: 'd1' })
  expect(list.get('.nextPage').attributes('disabled')).toBeDefined()

  await list.get('.previousPage').trigger('click')
  expect(readLastRequest().cursor).toBeUndefined()
  await flushPromises()

  await list.get('.nextPage').trigger('click')
  await flushPromises()
  await list.get('[name="channel"]').setValue('email')
  expect(readLastRequest()).toEqual({ status: '', channel: 'email', cursor: undefined })
})

it('shows why and after how many attempts a message was not sent', async () => {
  const failed = buildDelivery({
    status: 'failed',
    statusReason: 'attemptsExhausted',
    attemptCount: 5,
  })
  fetchMock.mockResolvedValue({ deliveries: [failed], nextCursor: null })
  const cell = (await openList()).get('[data-status="failed"]')
  expect(cell.text()).toContain(texts.deliveries.reasons.attemptsExhausted)
  expect(cell.text()).toContain(texts.deliveries.attempts(5))
})

it('follows the live state, but never moves the rows of a status', async () => {
  const list = await openList()
  await list.setProps({ progress: buildProgress() })
  await flushPromises()
  expect(fetchMock).toHaveBeenCalledTimes(2)

  await list.get('[name="status"]').setValue('queued')
  await flushPromises()
  expect(fetchMock).toHaveBeenCalledTimes(3)
  await list.setProps({ progress: buildProgress() })
  expect(fetchMock).toHaveBeenCalledTimes(3)
  expect(list.text()).toContain(texts.deliveries.snapshotHint)
})

it('does not miss the last state while an older page is on its way', async () => {
  const list = await openList()
  let answerSlowly!: (page: DeliveryPage) => void
  fetchMock.mockReturnValueOnce(new Promise((resolve) => (answerSlowly = resolve)))
  const sent: DeliveryPage = { deliveries: [buildDelivery({ status: 'sent' })], nextCursor: null }
  await list.setProps({ progress: buildProgress() })
  await list.setProps({ progress: buildProgress({ status: 'completed' }) })
  fetchMock.mockResolvedValue(sent)
  answerSlowly(firstPage)
  await flushPromises()
  expect(list.find('[data-status="sent"]').exists()).toBe(true)
})

it('withdraws the consent of one person on one channel', async () => {
  const list = await openList()
  fetchMock.mockResolvedValue({
    deliveries: [buildDelivery({ hasConsent: false })],
    nextCursor: null,
  })
  const button = list.get('.consent button')
  expect(button.attributes('aria-label')).toBe('İzin: Ayşe Kaya, SMS')
  expect(button.attributes('aria-checked')).toBe('true')
  await button.trigger('click')
  await flushPromises()
  expect(changeConsent).toHaveBeenCalledExactlyOnceWith(queued, false)
  expect(list.get('.consent').text()).toContain(texts.deliveries.noConsent)
})

it('tells when the consent could not be changed', async () => {
  const list = await openList()
  vi.mocked(changeConsent).mockRejectedValue(createConnectionLostError())
  await list.get('.consent button').trigger('click')
  await flushPromises()
  const expectFailure = () => {
    const failure = list.get('[role="alert"]').text()
    expect(failure).toContain('Ayşe Kaya, SMS')
    expect(failure).toContain(texts.connectionLost)
  }
  expectFailure()
  expect(list.get('.consent').text()).toContain(texts.deliveries.hasConsent)

  // The live refresh of the list succeeds, the consent is still not changed.
  await list.setProps({ progress: buildProgress() })
  await flushPromises()
  expect(fetchMock).toHaveBeenCalledTimes(2)
  expectFailure()

  vi.mocked(changeConsent).mockResolvedValue({})
  await list.get('.consent button').trigger('click')
  await flushPromises()
  expect(list.find('[role="alert"]').exists()).toBe(false)
})

it('moves one page when the button is clicked again before the page arrives', async () => {
  fetchMock.mockImplementation(async (_, __, cursor) => ({
    deliveries: [buildDelivery({ id: cursor ? `after ${cursor}` : 'first' })],
    nextCursor: { '': 'd1', d1: 'd2', d2: 'd3' }[cursor ?? ''] ?? null,
  }))
  const list = await openList()
  const clickTwice = async (button: string) => {
    void list.get(button).trigger('click')
    void list.get(button).trigger('click')
    await flushPromises()
  }

  await clickTwice('.nextPage')
  expect(list.text()).toContain(texts.deliveries.page(2))
  expect(readLastRequest().cursor).toBe('d1')

  await clickTwice('.nextPage')
  expect(list.text()).toContain(texts.deliveries.page(3))
  expect(readLastRequest().cursor).toBe('d2')

  await clickTwice('.previousPage')
  expect(list.text()).toContain(texts.deliveries.page(2))
  expect(readLastRequest().cursor).toBe('d1')
})

it('stays on its page when the next one does not arrive', async () => {
  const list = await openList()
  fetchMock.mockRejectedValueOnce(createConnectionLostError())
  await list.get('.nextPage').trigger('click')
  await flushPromises()
  expect(list.get('[role="alert"]').text()).toBe(texts.connectionLost)
  expect(list.text()).toContain(texts.deliveries.page(1))

  await list.get('.nextPage').trigger('click')
  await flushPromises()
  expect(readLastRequest().cursor).toBe('d1')
  expect(list.text()).toContain(texts.deliveries.page(2))
})

it('still opens the next page when a consent is stored in the meantime', async () => {
  const list = await openList()
  let storeConsent!: (answer: object) => void
  vi.mocked(changeConsent).mockReturnValue(new Promise((resolve) => (storeConsent = resolve)))
  await list.get('.consent button').trigger('click')
  fetchMock.mockReturnValueOnce(new Promise(() => {}))
  await list.get('.nextPage').trigger('click')
  storeConsent({})
  await flushPromises()
  expect(readLastRequest().cursor).toBe('d1')
  expect(list.text()).toContain(texts.deliveries.page(2))
})
