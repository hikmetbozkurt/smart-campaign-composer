import { createConnectionLostError, readApiError, sendRequest } from './apiClient'
import { buildCampaignPath } from './campaignService'
import type { Campaign, ContentField } from './campaignTypes'

export interface ContentListener {
  appendText(field: ContentField, text: string): void
  restart(attempt: number): void
}

const eventSeparator = '\n\n'

/** Follows the server-sent events of docs/api.md, section 6.1, until the campaign is saved. */
export async function generateContent(
  { id, version }: Campaign,
  listener: ContentListener,
): Promise<Campaign> {
  const response = await sendRequest('POST', `${buildCampaignPath(id)}/content`, { version })
  for await (const { name, body } of readEvents(response)) {
    if (name === 'delta') listener.appendText(body.field, body.text)
    if (name === 'restarted') listener.restart(body.attempt)
    if (name === 'completed') return body
    if (name === 'failed') throw readApiError(body)
  }
  // A stream that ends without a result was cut off.
  throw createConnectionLostError()
}

async function* readEvents(response: Response) {
  const reader = response.body!.getReader()
  // One decoder for the whole stream: a Turkish letter can be split between two chunks.
  const decoder = new TextDecoder()
  let unread = ''
  while (true) {
    const { done, value } = await reader.read().catch(() => {
      throw createConnectionLostError()
    })
    if (done) return
    unread += decoder.decode(value, { stream: true })
    const blocks = unread.split(eventSeparator)
    unread = blocks.pop()!
    for (const block of blocks) yield parseEvent(block)
  }
}

function parseEvent(block: string) {
  const lines = block.split('\n')
  const readField = (prefix: string) =>
    lines.find((line) => line.startsWith(prefix))?.slice(prefix.length) ?? ''
  try {
    return { name: readField('event: '), body: JSON.parse(readField('data: ')) }
  } catch {
    throw createConnectionLostError()
  }
}
