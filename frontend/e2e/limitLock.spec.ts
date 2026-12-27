import { expect, test } from '@playwright/test'

import { exampleBriefs, texts } from '../src/texts/tr'
import { CampaignPage } from './campaignPage'

test('a text above the limit closes the approval until it is shortened', async ({ page }) => {
  const campaignPage = new CampaignPage(page)
  await campaignPage.generateDraft(exampleBriefs[0].brief)
  await expect(campaignPage.approveButton).toBeEnabled()

  // 159 characters fit. The first name of the reader makes it too long.
  await campaignPage.saveSms('a'.repeat(159) + '{{first_name}}')
  await expect(campaignPage.approvalStatus).toContainText(texts.approval.blockers.limitExceeded)
  await expect(campaignPage.approveButton).toBeDisabled()

  await campaignPage.saveSms('Merhaba {{first_name}}')
  await expect(campaignPage.approvalStatus).toContainText(texts.approval.ready)
  await expect(campaignPage.approveButton).toBeEnabled()
})
