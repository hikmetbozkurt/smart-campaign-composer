import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'

import { texts } from '../texts/tr'
import ApprovalStatus from './ApprovalStatus.vue'

it('is ready only without blockers and unsaved changes', async () => {
  const status = mount(ApprovalStatus, {
    props: {
      blockers: [],
      warnings: [],
      isBusy: false,
      hasUnsavedBrief: false,
      hasUnsavedChanges: false,
    },
  })
  expect(status.text()).toContain(texts.approval.ready)

  await status.setProps({ hasUnsavedChanges: true })
  expect(status.text()).not.toContain(texts.approval.ready)
  expect(status.text()).toContain(texts.approval.unsaved)

  await status.setProps({ blockers: ['limitExceeded'], hasUnsavedChanges: false })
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
      isBusy: false,
      hasUnsavedBrief: false,
      hasUnsavedChanges: false,
    },
  })
  expect(status.text()).toContain(texts.approval.ready)
  expect(status.get('.notice').text()).toContain('(50)')
  expect(status.get('.notice').text()).toContain('zaten onaylandı (25 Ara 2026')
})
