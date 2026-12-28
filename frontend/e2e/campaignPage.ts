import { expect, type Locator, type Page } from '@playwright/test'

import type { Channel } from '../src/services/campaignTypes'
import type { Delivery, DeliveryPage, DeliveryStatus } from '../src/services/trackingTypes'
import { texts } from '../src/texts/tr'

/** What a marketer does and sees on the screen. */
export class CampaignPage {
  constructor(readonly page: Page) {}

  get audienceCard() {
    return this.page.getByRole('region', { name: texts.audience.title, exact: true })
  }

  /** The underlined words of the brief. */
  get interpretedPhrases() {
    return this.page.locator('.interpretedBrief a')
  }

  get smsField() {
    return this.page.getByLabel(texts.content.fields.smsBody, { exact: true })
  }

  get limitNote() {
    return this.page.locator('.limitNote')
  }

  get smsPreview() {
    return this.page.locator('.smsBubble')
  }

  get approvalStatus() {
    return this.page.getByRole('region', { name: texts.approval.title })
  }

  get approveButton() {
    return this.approvalStatus.getByRole('button', { name: texts.approval.open, exact: true })
  }

  get approvalDialog() {
    return this.page.getByRole('dialog')
  }

  get campaignStatus() {
    return this.page.locator('.campaignStatus')
  }

  get deliveryList() {
    return this.page.getByRole('region', { name: texts.deliveries.title })
  }

  get deliveryRows() {
    return this.deliveryList.locator('tbody tr')
  }

  async generateDraft(brief: string) {
    await this.page.goto('/')
    await expect(this.page.getByText(texts.llm.mock)).toBeVisible()
    await this.page.getByLabel(texts.brief.label).fill(brief)
    await this.page.getByRole('button', { name: texts.brief.generate, exact: true }).click()
  }

  async saveSms(smsBody: string) {
    await this.smsField.fill(smsBody)
    await this.page.getByRole('button', { name: texts.content.save }).click()
  }

  async approve() {
    await this.approveButton.click()
    await this.approvalDialog.getByRole('button', { name: texts.approval.confirm }).click()
  }

  async filterDeliveries(status: DeliveryStatus) {
    await this.deliveryList.getByLabel(texts.deliveries.statusFilter).selectOption(status)
  }

  async waitUntilCompleted() {
    await expect(this.campaignStatus).toHaveText(texts.campaigns.statuses.completed, {
      timeout: 60_000,
    })
  }

  async readReachableCount(channel: Channel) {
    return readCount(this.audienceCard.locator(`[data-channel=${channel}] .reachableCount`))
  }

  async readProgressCounts(channel: Channel) {
    const card = this.page.locator(`article[data-channel=${channel}]`)
    const names = Object.keys(texts.tracking.counts) as (keyof typeof texts.tracking.counts)[]
    const counts = names.map(async (name) => [
      name,
      await readCount(card.locator(`[data-count=${name}] dd`)),
    ])
    return Object.fromEntries(await Promise.all(counts)) as Record<(typeof names)[number], number>
  }

  /** All pages of the list. The screen shows no ids, so this reads the API behind it. */
  async listDeliveries() {
    const campaignId = new URL(this.page.url()).searchParams.get('campaign')
    const deliveries: Delivery[] = []
    let cursor: string | null = ''
    while (cursor !== null) {
      const response = await this.page.request.get(`/api/campaigns/${campaignId}/deliveries`, {
        params: { cursor },
      })
      expect(response.ok()).toBe(true)
      const page = (await response.json()) as DeliveryPage
      deliveries.push(...page.deliveries)
      cursor = page.nextCursor
    }
    return deliveries
  }
}

async function readCount(locator: Locator) {
  // The texts show 1.267 for 1267.
  return Number((await locator.innerText()).replaceAll('.', ''))
}
