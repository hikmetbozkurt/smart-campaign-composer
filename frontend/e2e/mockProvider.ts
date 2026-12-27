import { expect, type APIRequestContext } from '@playwright/test'

import { readSetting } from './settings'

type Fault = 'unavailable' | 'rateLimitedSeconds' | 'dropAfterAccept'

interface AcceptedMessage {
  /** The id of the delivery. */
  idempotencyKey: string
  body: string
}

/** The test endpoints of docs/api.md, section 8. */
export class MockProvider {
  private readonly url = readSetting('MOCK_PROVIDER_URL')

  constructor(private readonly request: APIRequestContext) {}

  /** The next messages get these faults, one each. Until then none of them is accepted without a fault. */
  async queueFaults(faults: Fault[]) {
    for (const fault of faults) {
      const response = await this.request.post(`${this.url}/test/faults`, { data: { fault } })
      expect(response.status()).toBe(204)
    }
  }

  /** The delivery ids of all requests that arrived, also of the refused ones. */
  async listRequestedIds(): Promise<string[]> {
    const response = await this.request.get(`${this.url}/test/requests`)
    expect(response.ok()).toBe(true)
    return ((await response.json()) as { idempotencyKeys: string[] }).idempotencyKeys
  }

  async listAcceptedMessages(deliveryIds: string[]): Promise<AcceptedMessage[]> {
    const response = await this.request.get(`${this.url}/test/messages`)
    expect(response.ok()).toBe(true)
    const { messages } = (await response.json()) as { messages: AcceptedMessage[] }
    return messages.filter((message) => deliveryIds.includes(message.idempotencyKey))
  }
}
