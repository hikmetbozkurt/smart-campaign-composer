import { expect, test } from '@playwright/test'

import { texts } from '../src/texts/tr'
import { CampaignPage } from './campaignPage'

test('an unclear brief gets a question instead of a guess', async ({ page }) => {
  const campaignPage = new CampaignPage(page)
  await campaignPage.generateDraft('Güzel bir kampanya hazırla')

  await expect(campaignPage.audienceCard).toContainText(texts.audience.clarificationTitle)
  await expect(campaignPage.audienceCard.locator('.question')).toHaveText(/kimlere/)
  await expect(campaignPage.audienceCard).not.toContainText(texts.audience.matched)
  await expect(page.getByText(texts.content.waiting)).toBeVisible()
  await expect(campaignPage.approvalStatus).toContainText(
    texts.approval.blockers.clarificationNeeded,
  )
  await expect(campaignPage.approveButton).toBeDisabled()
})
