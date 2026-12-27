import { afterEach, expect, it, vi } from 'vitest'

import { buildReadyCampaign, buildSegmentCampaign } from '../testing/campaignFixtures'
import { connectionLostCode } from './apiClient'
import { generateContent } from './contentStreamService'

afterEach(() => vi.unstubAllGlobals())

const saved = buildReadyCampaign()

function formatEvent(name: string, body: object) {
  return `event: ${name}\ndata: ${JSON.stringify(body)}\n\n`
}

function follow(streamText: string, { chunkBytes = Infinity, isBroken = false } = {}) {
  const bytes = new TextEncoder().encode(streamText)
  let sent = 0
  const body = new ReadableStream({
    pull(controller) {
      if (sent < bytes.length) {
        controller.enqueue(bytes.slice(sent, sent + chunkBytes))
        sent += chunkBytes
      } else if (isBroken) controller.error(new TypeError('network'))
      else controller.close()
    },
  })
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(body)))
  const listener = { appendText: vi.fn(), restart: vi.fn() }
  return { listener, result: generateContent(buildSegmentCampaign(), listener) }
}

it('reads events and Turkish letters that are split between chunks', async () => {
  const { listener, result } = follow(
    formatEvent('delta', { field: 'smsBody', text: 'Işıl, şans' }) +
      formatEvent('restarted', { attempt: 2 }) +
      formatEvent('delta', { field: 'smsBody', text: 'Çağrı' }) +
      formatEvent('completed', saved),
    { chunkBytes: 1 },
  )
  expect(await result).toEqual(saved)
  expect(listener.appendText.mock.calls).toEqual([
    ['smsBody', 'Işıl, şans'],
    ['smsBody', 'Çağrı'],
  ])
  expect(listener.restart).toHaveBeenCalledExactlyOnceWith(2)
})

it('throws the error of a failed event', async () => {
  const failed = { error: { code: 'llmUnavailable', message: 'Ulaşılamıyor', details: null } }
  const { result } = follow(formatEvent('failed', failed))
  await expect(result).rejects.toMatchObject({ code: 'llmUnavailable', message: 'Ulaşılamıyor' })
})

it.each([
  ['ends without a result', false],
  ['breaks', true],
])('reports a stream that %s as a lost connection', async (_name, isBroken) => {
  const { result } = follow(formatEvent('delta', { field: 'smsBody', text: 'Mer' }), { isBroken })
  await expect(result).rejects.toMatchObject({ code: connectionLostCode })
})
