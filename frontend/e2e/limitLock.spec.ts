import { expect, test } from '@playwright/test'

import { exampleBriefs, texts } from '../src/texts/tr'
import { CampaignPage } from './campaignPage'

test('the counter and the preview follow the text and agree with the stored result', async ({
  page,
}) => {
  const campaignPage = new CampaignPage(page)
  await campaignPage.generateDraft(exampleBriefs[0].brief)
  await expect(campaignPage.approveButton).toBeEnabled()

  for (const fillerLength of [10, 125]) {
    const filler = 'ş'.repeat(fillerLength)
    await campaignPage.smsField.fill(`{{first_name}} {{last_name}}\n🎉 {{city}} ${filler}`)
    await expect(page.getByText(texts.content.unsaved)).toBeVisible()
    await expect(campaignPage.approveButton).toBeDisabled()
    await expect(campaignPage.smsPreview).toContainText(`🎉 İstanbul ${filler}`)
    const liveNote = await campaignPage.limitNote.innerText()
    const livePreview = await campaignPage.smsPreview.innerText()

    await page.getByRole('button', { name: texts.content.save }).click()
    await expect(page.getByText(texts.content.unsaved)).toBeHidden()
    await expect(campaignPage.limitNote).toHaveText(liveNote)
    await expect(campaignPage.smsPreview).toHaveText(livePreview)
  }
})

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
