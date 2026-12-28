import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'

import { buildSegmentCampaign } from '../testing/campaignFixtures'
import { exampleBriefs, texts } from '../texts/tr'
import BriefForm from './BriefForm.vue'

function mountForm(props = {}) {
  return mount(BriefForm, {
    props: {
      storedBrief: '',
      segment: null,
      isBusy: false,
      hasUnsavedChanges: false,
      ...props,
    },
  })
}

it('fills in an example and sends it', async () => {
  const form = mountForm()
  const submitButton = form.get('button[type="submit"]')
  expect(submitButton.attributes()).toHaveProperty('disabled')

  await form.get('.examples button').trigger('click')
  await form.trigger('submit')
  expect(form.emitted('generate')).toEqual([[exampleBriefs[0]!.brief]])
})

it('counts an emoji as one character and stops a brief that is too long', async () => {
  const form = mountForm()
  await form.get('textarea').setValue('🎉'.repeat(1000))
  expect(form.get('button[type="submit"]').attributes()).not.toHaveProperty('disabled')

  await form.get('textarea').setValue('a'.repeat(1001))
  await form.trigger('submit')
  expect(form.emitted('generate')).toBeUndefined()
  expect(form.get('#briefCount').classes()).toContain('isTooLong')
})

it('is locked while something runs', async () => {
  const form = mountForm({ storedBrief: 'Merhaba', isBusy: true })
  await form.trigger('submit')
  expect(form.emitted('generate')).toBeUndefined()
})

it('shows how the brief was read, and offers new answers for it', async () => {
  const { segment, brief } = buildSegmentCampaign()
  const form = mountForm({ storedBrief: brief, segment })
  expect(form.find('textarea').exists()).toBe(false)
  expect(form.get('.interpretedBrief a').text()).toContain('kitle: sepete ekledi')

  await form.get('.editBrief').trigger('click')
  expect(form.get('button[type="submit"]').text()).toBe(texts.brief.regenerate)
  expect(form.find('.examples').exists()).toBe(false)
})

it('asks for the brief again while it is unclear', () => {
  const segment = {
    ...buildSegmentCampaign().segment!,
    outcome: 'needsClarification' as const,
    conditions: [],
  }
  expect(mountForm({ storedBrief: 'Yaz', segment }).find('textarea').exists()).toBe(true)
})
