import { expect, test } from '@playwright/test'

import { exampleBriefs, texts } from '../src/texts/tr'
import { CampaignPage } from './campaignPage'
import { MockProvider } from './mockProvider'

test('a consent withdrawn after the approval stops the waiting message', async ({
  page,
  request,
}) => {
  const campaignPage = new CampaignPage(page)
  const mockProvider = new MockProvider(request)
  await campaignPage.generateDraft(exampleBriefs[1].brief)
  await expect(campaignPage.approvalStatus).toContainText(texts.approval.ready)

  // Nothing is accepted while the provider refuses, so the chosen message is surely still waiting.
  await mockProvider.queueFaults(Array(20).fill('rateLimitedSeconds'))
  await campaignPage.approve()
  await campaignPage.filterDeliveries('queued')
  const consentChange = page.waitForResponse(/\/api\/users\/\d+\/consents\//)
  // The list has the order of the queue. The last row is far from its turn, so no request was made for it yet.
  await campaignPage.deliveryRows
    .last()
    .getByRole('button', { name: texts.deliveries.withdraw })
    .click()
  const [, userId, channel] = (await consentChange).url().match(/users\/(\d+)\/consents\/(\w+)/)!

  await campaignPage.waitUntilCompleted()
  await campaignPage.filterDeliveries('skipped')
  await expect(campaignPage.deliveryRows).toHaveCount(1)
  await expect(campaignPage.deliveryRows).toContainText(texts.deliveries.reasons.consentWithdrawn)

  const deliveries = await campaignPage.listDeliveries()
  const skipped = deliveries.filter(({ status }) => status === 'skipped')
  expect(skipped).toMatchObject([{ userId: Number(userId), channel }])
  const { skipped: skippedCount } = await campaignPage.readProgressCounts(skipped[0].channel)
  expect(skippedCount).toBe(1)

  const others = deliveries.filter(({ status }) => status !== 'skipped').map(({ id }) => id)
  expect(await mockProvider.listAcceptedMessages(deliveries.map(({ id }) => id))).toHaveLength(
    others.length,
  )
  // Not only refused: no request for the withdrawn person ever arrived.
  const requestedIds = new Set(await mockProvider.listRequestedIds())
  expect(deliveries.map(({ id }) => id).filter((id) => requestedIds.has(id))).toEqual(others)
})
