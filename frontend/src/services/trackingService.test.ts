import { afterEach, beforeEach, expect, it, vi } from 'vitest'

import { buildDelivery, buildProgress } from '../testing/campaignFixtures'
import { changeConsent, fetchDeliveries, followProgress } from './trackingService'
import type { Progress } from './trackingTypes'

/** A connection whose events the test sends. jsdom has no EventSource. */
class FakeEventSource extends EventTarget {
  static readonly CONNECTING = 0
  static readonly OPEN = 1
  static readonly CLOSED = 2
  static opened: FakeEventSource[] = []
  readyState = FakeEventSource.OPEN

  constructor(readonly url: string) {
    super()
    FakeEventSource.opened.push(this)
  }

  close() {
    this.readyState = FakeEventSource.CLOSED
  }

  sendProgress(progress: Progress) {
    this.dispatchEvent(new MessageEvent('progress', { data: JSON.stringify(progress) }))
  }

  fail(readyState: number) {
    this.readyState = readyState
    this.dispatchEvent(new Event('error'))
  }
}

const listener = { showProgress: vi.fn(), reportLostConnection: vi.fn() }
let stopFollowing: () => void

beforeEach(() => {
  vi.useFakeTimers()
  vi.stubGlobal('EventSource', FakeEventSource)
  FakeEventSource.opened = []
  stopFollowing = followProgress('c1', listener)
})

afterEach(() => {
  stopFollowing()
  vi.useRealTimers()
  vi.unstubAllGlobals()
  vi.resetAllMocks()
})

it('passes the live state on and closes the connection at the end', () => {
  const [source] = FakeEventSource.opened
  expect(source.url).toBe('/api/campaigns/c1/events')
  source.sendProgress(buildProgress())
  expect(source.readyState).toBe(FakeEventSource.OPEN)

  const completed = buildProgress({ status: 'completed' })
  source.sendProgress(completed)
  expect(listener.showProgress).toHaveBeenLastCalledWith(completed)
  expect(source.readyState).toBe(FakeEventSource.CLOSED)
  vi.runAllTimers()
  expect(FakeEventSource.opened).toHaveLength(1)
})

it('leaves a dropped connection to the browser', () => {
  FakeEventSource.opened[0].fail(FakeEventSource.CONNECTING)
  expect(listener.reportLostConnection).toHaveBeenCalledTimes(1)
  vi.runAllTimers()
  expect(FakeEventSource.opened).toHaveLength(1)
})

it('connects again when the browser has given up', () => {
  FakeEventSource.opened[0].fail(FakeEventSource.CLOSED)
  vi.runAllTimers()
  expect(FakeEventSource.opened).toHaveLength(2)
  FakeEventSource.opened[1].sendProgress(buildProgress())
  expect(listener.showProgress).toHaveBeenCalledTimes(1)
})

it('does not connect again after the marketer has left', () => {
  FakeEventSource.opened[0].fail(FakeEventSource.CLOSED)
  stopFollowing()
  vi.runAllTimers()
  expect(FakeEventSource.opened).toHaveLength(1)
})

it('sends the filter, the cursor and the consent', async () => {
  const fetchMock = vi.fn(async () => new Response('{}'))
  vi.stubGlobal('fetch', fetchMock)
  await fetchDeliveries('c1', { status: 'failed', channel: '' }, 'd9')
  await changeConsent(buildDelivery(), false)
  expect(fetchMock.mock.calls).toEqual([
    ['/api/campaigns/c1/deliveries?status=failed&channel=&cursor=d9', expect.anything()],
    [
      '/api/users/42/consents/sms',
      expect.objectContaining({ method: 'PUT', body: '{"isGranted":false}' }),
    ],
  ])
})
