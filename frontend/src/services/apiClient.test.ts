import { afterEach, expect, it, vi } from 'vitest'

import { connectionLostCode, requestJson } from './apiClient'

afterEach(() => vi.unstubAllGlobals())

function stubAnswer(answer: Promise<Response>) {
  const fetchStub = vi.fn().mockReturnValue(answer)
  vi.stubGlobal('fetch', fetchStub)
  return fetchStub
}

it('sends the body as JSON and returns the answer', async () => {
  const fetchStub = stubAnswer(Promise.resolve(new Response('{"id":"1"}')))
  expect(await requestJson('POST', '/api/campaigns', { brief: 'Merhaba' })).toEqual({ id: '1' })
  expect(fetchStub).toHaveBeenCalledWith(
    '/api/campaigns',
    expect.objectContaining({ method: 'POST', body: '{"brief":"Merhaba"}' }),
  )
})

it('passes on the code and the message of the API', async () => {
  const body = '{"error":{"code":"briefInvalid","message":"Brief boş","details":null}}'
  stubAnswer(Promise.resolve(new Response(body, { status: 422 })))
  await expect(requestJson('POST', '/api/campaigns', {})).rejects.toMatchObject({
    code: 'briefInvalid',
    message: 'Brief boş',
  })
})

it.each([
  ['a network error or timeout', () => Promise.reject(new TypeError('network'))],
  [
    'an error page of the proxy',
    () => Promise.resolve(new Response('<html></html>', { status: 504 })),
  ],
  ['an unreadable answer', () => Promise.resolve(new Response('{"id":'))],
])('reports %s as a lost connection', async (_name, answer) => {
  stubAnswer(answer())
  await expect(requestJson('GET', '/api/campaigns')).rejects.toMatchObject({
    code: connectionLostCode,
  })
})
