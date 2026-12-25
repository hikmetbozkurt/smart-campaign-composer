import { afterEach, describe, expect, it, vi } from 'vitest'

import { fetchSystemStatus } from './systemStatusService'

afterEach(() => vi.unstubAllGlobals())

describe('fetchSystemStatus', () => {
  it.each([
    ['ready', new Response('{"status":"ready"}'), 'ready'],
    [
      'database down',
      new Response('{"status":"databaseUnavailable"}', { status: 503 }),
      'databaseUnavailable',
    ],
    ['proxy error page', new Response('<html></html>', { status: 502 }), 'unreachable'],
    ['unknown status', new Response('{"status":"surprise"}'), 'unreachable'],
  ])('maps %s', async (_name, response, expectedStatus) => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(response))
    expect(await fetchSystemStatus()).toBe(expectedStatus)
  })

  it('maps a network error to unreachable', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('network')))
    expect(await fetchSystemStatus()).toBe('unreachable')
  })
})
