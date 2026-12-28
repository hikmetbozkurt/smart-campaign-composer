import { mount } from '@vue/test-utils'
import { beforeEach, expect, it } from 'vitest'

import { buildReadyCampaign } from '../testing/campaignFixtures'
import { stubDialog } from '../testing/stubDialog'
import { texts } from '../texts/tr'
import ApprovalStatus from './ApprovalStatus.vue'

beforeEach(stubDialog)

it('is ready only without blockers and unsaved changes', async () => {
  const status = mount(ApprovalStatus, {
    props: {
      blockers: [],
      warnings: [],
      audience: buildReadyCampaign().audience,
      channels: ['sms'],
      isBusy: false,
      isApproving: false,
      hasUnsavedBrief: false,
      hasUnsavedConditions: false,
      hasUnsavedTexts: false,
      messageFormId: 'form',
    },
  })
  expect(status.text()).toContain(texts.approval.ready)

  expect(status.get('.primaryButton').attributes('disabled')).toBeUndefined()

  await status.setProps({ hasUnsavedTexts: true })
  expect(status.get('.primaryButton').attributes('disabled')).toBeDefined()
  expect(status.text()).not.toContain(texts.approval.ready)
  expect(status.text()).toContain(texts.approval.unsaved)
  expect(status.findAll('[form="form"]').map((button) => button.attributes('type'))).toEqual([
    'reset',
    'submit',
  ])

  await status.setProps({ blockers: ['limitExceeded'], hasUnsavedTexts: false })
  expect(status.text()).toContain(texts.approval.blockers.limitExceeded)
})

it('shows warnings without blocking', () => {
  const status = mount(ApprovalStatus, {
    props: {
      blockers: [],
      warnings: [
        { code: 'numberNotInBrief', field: 'smsBody', values: ['50'] },
        { code: 'recentSimilarCampaign', campaignId: 'c', approvedAt: '2026-12-25T14:00:00Z' },
      ],
      audience: buildReadyCampaign().audience,
      channels: ['sms'],
      isBusy: false,
      isApproving: false,
      hasUnsavedBrief: false,
      hasUnsavedConditions: false,
      hasUnsavedTexts: false,
      messageFormId: 'form',
    },
  })
  expect(status.text()).toContain(texts.approval.ready)
  expect(status.get('.notice').text()).toContain('(50)')
  expect(status.get('.notice').text()).toContain('zaten onaylandı (25 Ara 2026')
  expect(status.get('dialog .notice').text()).toContain('zaten onaylandı (25 Ara 2026')
})

it('approves only after the second question', async () => {
  const status = mount(ApprovalStatus, {
    props: {
      blockers: [],
      warnings: [],
      audience: buildReadyCampaign().audience,
      channels: ['sms'],
      isBusy: false,
      isApproving: false,
      hasUnsavedBrief: false,
      hasUnsavedConditions: false,
      hasUnsavedTexts: false,
      messageFormId: 'form',
    },
  })
  await status.get('.primaryButton').trigger('click')
  const [cancel, confirm] = status.findAll('dialog button')
  expect(status.get('dialog h2').text()).toBe(
    texts.approval.dialogTitle([texts.approval.messageCount.sms('850')]),
  )

  await cancel.trigger('click')
  expect(status.get('dialog').attributes('open')).toBeUndefined()
  expect(status.emitted('approve')).toBeUndefined()

  await confirm.trigger('click')
  expect(status.emitted('approve')).toHaveLength(1)
})
