import { expect, test } from '@playwright/test'

import { formatCount } from '../src/texts/format'
import { exampleBriefs, texts } from '../src/texts/tr'
import { CampaignPage } from './campaignPage'
import { MockProvider } from './mockProvider'

// The seed data gives the example brief this audience on every clean installation (README.md).
const smsCount = 591
const emailCount = 676

test('a brief becomes an approved campaign that reaches everybody once', async ({
  page,
  request,
}) => {
  const campaignPage = new CampaignPage(page)
  const mockProvider = new MockProvider(request)

  await campaignPage.generateDraft(exampleBriefs[0].brief)
  await expect(campaignPage.approvalStatus).toContainText(texts.approval.ready)
  await expect(campaignPage.interpretedPhrases).toHaveText([
    /Son 30 günde sepetine ürün ekleyip/,
    /alışveriş yapmayan/,
    /İstanbul/,
    /%30 indirim/,
    /Samimi ama kısa/,
  ])
  await expect(campaignPage.smsField).toHaveValue(/%30/)
  expect(await campaignPage.readReachableCount('sms')).toBe(smsCount)
  expect(await campaignPage.readReachableCount('email')).toBe(emailCount)

  await campaignPage.approveButton.click()
  const { messageCount } = texts.approval
  for (const message of [
    messageCount.sms(formatCount(smsCount)),
    messageCount.email(formatCount(emailCount)),
  ]) {
    await expect(campaignPage.approvalDialog).toContainText(message)
  }
  // A refused, a postponed and an unanswered message: the worker must repeat them without a double.
  await mockProvider.queueFaults(['unavailable', 'rateLimitedSeconds', 'dropAfterAccept'])
  await campaignPage.approvalDialog.getByRole('button', { name: texts.approval.confirm }).click()

  await expect(campaignPage.campaignStatus).toHaveText(texts.campaigns.statuses.sending)
  // No page reload from here on: the live numbers must arrive by themselves.
  await campaignPage.waitUntilCompleted()
  const others = { waiting: 0, failed: 0, skipped: 0, unknown: 0 }
  expect(await campaignPage.readProgressCounts('sms')).toEqual({ ...others, sent: smsCount })
  expect(await campaignPage.readProgressCounts('email')).toEqual({ ...others, sent: emailCount })

  const deliveries = await campaignPage.listDeliveries()
  const messages = await mockProvider.listAcceptedMessages(deliveries.map(({ id }) => id))
  expect(messages).toHaveLength(smsCount + emailCount)
  expect(messages.filter(({ body }) => body.includes('{{'))).toEqual([])
})
