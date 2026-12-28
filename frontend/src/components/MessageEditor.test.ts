import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'

import { createEmptyTexts, type ContentField } from '../services/campaignTypes'
import { buildReadyCampaign, contentTexts } from '../testing/campaignFixtures'
import { texts } from '../texts/tr'
import MessageEditor from './MessageEditor.vue'

const { content, channels, limitReport, audience } = buildReadyCampaign()

function mountEditor(props = {}) {
  return mount(MessageEditor, {
    props: {
      formId: 'form',
      shownChannel: 'sms',
      content,
      writingContent: null,
      channels,
      limitReport,
      audience,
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
  const editor = mountEditor({ content: null, limitReport: null, audience: null })
  expect(editor.text()).toContain(texts.content.waiting)
  expect(editor.find('textarea').exists()).toBe(false)
})

it('shows the texts while they are written', async () => {
  const writingContent = { texts: { ...createEmptyTexts(), smsBody: 'Merh' }, attempt: 1 }
  const editor = mountEditor({ writingContent, activeTask: 'content' })
  expect(readField(editor, 'smsBody')).toBe('Merh')
  expect(editor.get('[role="status"]').text()).toBe(texts.content.writing)
  expect(editor.get('#smsBody').attributes()).toHaveProperty('readonly')

  await editor.setProps({ writingContent: { texts: createEmptyTexts(), attempt: 2 } })
  expect(editor.get('[role="status"]').text()).toBe(texts.content.rewriting(2))
})

it('saves edited texts and tells that they are unsaved until then', async () => {
  const editor = mountEditor()
  await editor.get('#smsBody').setValue('Selam!')
  expect(editor.emitted('update:hasUnsavedChanges')).toEqual([[true]])

  await editor.setProps({ hasUnsavedChanges: true })
  await editor.trigger('submit')
  expect(editor.emitted('save')).toEqual([[{ ...contentTexts, smsBody: 'Selam!' }]])

  await editor.setProps({ content: { ...contentTexts, smsBody: 'Selam!' } })
  expect(editor.emitted('update:hasUnsavedChanges')).toEqual([[true], [false]])

  await editor.get('#smsBody').setValue('Vazgeçtim')
  await editor.trigger('reset')
  expect(readField(editor, 'smsBody')).toBe('Selam!')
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

it('opens the channel of an empty text instead of saving', async () => {
  const editor = mountEditor({ content: { ...contentTexts, emailBody: '' } })
  await editor.trigger('submit')
  expect(editor.emitted('save')).toBeUndefined()
  expect(editor.emitted('update:shownChannel')).toEqual([['email']])
})

it('writes a variable at the cursor', async () => {
  const editor = mountEditor()
  const field = editor.get<HTMLTextAreaElement>('#smsBody')
  await field.setValue('Merhaba !')
  field.element.setSelectionRange(8, 8)
  await editor.get('.variables button').trigger('click')
  expect(field.element.value).toBe('Merhaba {{first_name}}!')
  expect(editor.get('.variableField mark').text()).toBe('{{first_name}}')

  await editor.setProps({ shownChannel: 'email' })
  await editor.get('.variables button').trigger('click')
  expect(readField(editor, 'emailBody')).toContain('{{first_name}}')
  expect(readField(editor, 'emailSubject')).toBe(contentTexts.emailSubject)
})

it('counts the characters of the longest text while the marketer types', async () => {
  const editor = mountEditor()
  // 141 characters: an emoji is one. The longest first name makes it 159, one more letter 160.
  await editor.get('#smsBody').setValue(`{{first_name}}\n🎉${'ş'.repeat(139)}`)
  expect(editor.get('.limitNote').text()).toContain(texts.content.limitCount(159, 160))
  await editor.get('#smsBody').setValue(`{{first_name}}\n🎉${'ş'.repeat(141)}`)
  expect(editor.get('.limitNote').text()).toContain(texts.content.limitExceeded('12', '850'))
  expect(editor.get('.tabs').text()).toContain(texts.content.limitFlag)

  await editor.setProps({ shownChannel: 'email' })
  await editor.get('#emailBody').setValue('{{city}}!')
  const [subjectNote, bodyNote] = editor.findAll('.limitNote').map((note) => note.text())
  expect(subjectNote).toContain(texts.content.limitCount(16, 80))
  expect(bodyNote).toContain(texts.content.limitCount(9, 5000))
  await editor.get('#emailBody').setValue('a'.repeat(5001))
  expect(editor.findAll('.limitNote')[1]!.text()).toContain(texts.content.bodyExceeded)
})

it('never glues a variable to the words around it', async () => {
  const editor = mountEditor()
  const field = editor.get<HTMLTextAreaElement>('#smsBody')
  const [firstName, lastName, city] = editor.findAll('.variables button')
  await field.setValue('Bekleriz.')
  field.element.setSelectionRange(9, 9)
  for (const button of [lastName!, city!, firstName!]) await button.trigger('click')
  expect(field.element.value).toBe('Bekleriz. {{last_name}} {{city}} {{first_name}}')

  await field.setValue('Selam dostum')
  field.element.setSelectionRange(6, 6)
  await firstName!.trigger('click')
  expect(field.element.value).toBe('Selam {{first_name}} dostum')
})

it('tells how many people get a text over the limit', async () => {
  const sms = { limit: 160, checked: 1850, exceeding: 12, longest: 174, excess: 14 }
  const editor = mountEditor({ limitReport: { ...limitReport, sms } })
  const smsNote = editor.get('.limitNote').text()
  expect(smsNote).toContain(texts.content.limitExceeded('12', '1.850'))
  expect(smsNote).toContain(texts.content.limitExcess(14))
  expect(smsNote).toContain(texts.content.limitCount(174, 160))
  expect(editor.get('.tabs').text()).toContain(texts.content.limitFlag)

  await editor.setProps({ shownChannel: 'email', channels: ['sms'] })
  expect(editor.get('.limitNote').text()).toContain(texts.content.limitFits(16))
  expect(editor.get('.tabs').text()).toContain(texts.content.closedFlag)
  expect(editor.text()).toContain(texts.content.channelClosed)
})
