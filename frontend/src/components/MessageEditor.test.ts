import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'

import { createEmptyTexts, type ContentField } from '../services/campaignTypes'
import { buildReadyCampaign, contentTexts } from '../testing/campaignFixtures'
import { texts } from '../texts/tr'
import MessageEditor from './MessageEditor.vue'

const { content, channels, limitReport } = buildReadyCampaign()

function mountEditor(props = {}) {
  return mount(MessageEditor, {
    props: {
      content,
      writingContent: null,
      channels,
      limitReport,
      hasAudience: true,
      activeTask: null,
      hasUnsavedChanges: false,
      ...props,
    },
  })
}

function readField(editor: ReturnType<typeof mountEditor>, field: ContentField) {
  return editor.get<HTMLTextAreaElement>(`#${field}`).element.value
}

it('waits for the audience', () => {
  const editor = mountEditor({ content: null, limitReport: null, hasAudience: false })
  expect(editor.text()).toContain(texts.content.waiting)
  expect(editor.find('textarea').exists()).toBe(false)
})

it('shows the texts while they are written', async () => {
  const writingContent = { texts: { ...createEmptyTexts(), smsBody: 'Merh' }, attempt: 1 }
  const editor = mountEditor({ writingContent, activeTask: 'content' })
  expect(readField(editor, 'smsBody')).toBe('Merh')
  expect(readField(editor, 'emailBody')).toBe('')
  expect(editor.get('[role="status"]').text()).toBe(texts.content.writing)
  expect(editor.get('#smsBody').attributes()).toHaveProperty('readonly')

  await editor.setProps({ writingContent: { texts: createEmptyTexts(), attempt: 2 } })
  expect(editor.get('[role="status"]').text()).toBe(texts.content.rewriting(2))
})

it('saves edited texts and tells that they are unsaved until then', async () => {
  const editor = mountEditor()
  expect(editor.find('button[type="submit"]').exists()).toBe(false)
  await editor.get('#smsBody').setValue('Selam!')
  expect(editor.emitted('update:hasUnsavedChanges')).toEqual([[true]])

  await editor.setProps({ hasUnsavedChanges: true })
  await editor.trigger('submit')
  expect(editor.emitted('save')).toEqual([[{ ...contentTexts, smsBody: 'Selam!' }]])

  await editor.setProps({ content: { ...contentTexts, smsBody: 'Selam!' } })
  expect(editor.emitted('update:hasUnsavedChanges')).toEqual([[true], [false]])
})

it('keeps unsaved texts when something else in the campaign changes', async () => {
  const editor = mountEditor()
  await editor.get('#smsBody').setValue('Selam!')
  await editor.setProps({ content: { ...contentTexts }, channels: ['sms'] })
  expect(readField(editor, 'smsBody')).toBe('Selam!')
})

it('lets the marketer write the texts by hand when there are none', async () => {
  const editor = mountEditor({ content: null, limitReport: null })
  await editor.get('#smsBody').setValue('Selam!')
  expect(editor.emitted('update:hasUnsavedChanges')).toEqual([[true]])
})

it('closes a channel but never the last one', async () => {
  const editor = mountEditor()
  await editor.get('[data-channel="email"] input').trigger('click')
  expect(editor.emitted('changeChannels')).toEqual([[['sms']]])

  await editor.setProps({ channels: ['sms'] })
  expect(editor.get('[data-channel="sms"] input').attributes()).toHaveProperty('disabled')
  await editor.get('[data-channel="email"] input').trigger('click')
  expect(editor.emitted('changeChannels')![1]).toEqual([['sms', 'email']])
})

it('tells how many people get a text over the limit', () => {
  const sms = { limit: 160, checked: 1850, exceeding: 12, longest: 174, excess: 14 }
  const editor = mountEditor({ limitReport: { ...limitReport, sms } })
  const smsNote = editor.get('[data-channel="sms"] .limitNote').text()
  expect(smsNote).toContain(texts.content.limitExceeded('12', '1.850', 174, 160))
  expect(smsNote).toContain(texts.content.limitExcess(14))
  expect(editor.get('[data-channel="email"] .limitNote').text()).toBe(
    texts.content.limitFits(16, 80),
  )
})
