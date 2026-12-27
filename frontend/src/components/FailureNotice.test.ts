import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'

import type { DraftTask } from '../composables/useCampaignDraft'
import { ApiError } from '../services/apiClient'
import FailureNotice from './FailureNotice.vue'

function mountNotice(task: DraftTask, code: string, hasUnsavedBrief = false) {
  return mount(FailureNotice, {
    props: { hasUnsavedBrief, failure: { task, error: new ApiError(code, 'Bir şey oldu') } },
  })
}

it('shows the message and repeats a failed generation', async () => {
  const notice = mountNotice('content', 'llmUnavailable')
  expect(notice.get('[role="alert"]').text()).toContain('Bir şey oldu')
  await notice.get('button').trigger('click')
  expect(notice.emitted('retry')).toHaveLength(1)
})

it('loads the current campaign after a conflict instead of repeating', async () => {
  const notice = mountNotice('content', 'versionConflict')
  await notice.get('button').trigger('click')
  expect(notice.emitted('reload')).toHaveLength(1)
  expect(notice.emitted('retry')).toBeUndefined()
})

it('has no button when the marketer sends the text again from its form', () => {
  expect(mountNotice('brief', 'connectionLost').find('button').exists()).toBe(false)
  expect(mountNotice('conditions', 'conditionInvalid').find('button').exists()).toBe(false)
})
