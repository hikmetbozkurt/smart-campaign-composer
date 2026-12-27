import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'

import { ayse } from '../testing/campaignFixtures'
import { texts } from '../texts/tr'
import PreviewPanel from './PreviewPanel.vue'

const can = { ...ayse, userId: 43, firstName: 'Can', sms: { body: 'Merhaba Can!' }, email: null }

function mountPanel(props = {}) {
  return mount(PreviewPanel, {
    props: {
      previews: [ayse, can],
      previewStatus: 'loaded',
      channels: ['sms', 'email'],
      isDraftComplete: true,
      isBusy: false,
      ...props,
    },
  })
}

it('shows the texts of the chosen recipient', async () => {
  const panel = mountPanel()
  expect(panel.get('.smsBubble').text()).toBe('Merhaba Ayşe!')
  expect(panel.get('.emailSheet').text()).toContain('Sepetin bekliyor')

  await panel.findAll('button')[1]!.trigger('click')
  expect(panel.get('.smsBubble').text()).toBe('Merhaba Can!')
  expect(panel.text()).toContain(texts.previews.noConsent.email)

  await panel.setProps({ channels: ['sms'] })
  expect(panel.text()).toContain(texts.previews.channelClosed.email)
})

it('shows a text with HTML as plain text', () => {
  const body = '<img src=x onerror=alert(1)>'
  const panel = mountPanel({ previews: [{ ...ayse, sms: { body } }] })
  expect(panel.get('.smsBubble').text()).toBe(body)
  expect(panel.find('img').exists()).toBe(false)
})

it.each([
  ['draft not complete', { isDraftComplete: false }, texts.previews.empty],
  ['loading', { previewStatus: 'loading' as const }, texts.previews.loading],
  ['nobody reachable', {}, texts.previews.nobodyReachable],
])('explains the empty panel: %s', (_name, props, expectedText) => {
  expect(mountPanel({ previews: [], ...props }).text()).toContain(expectedText)
})

it('offers another try after a failure', async () => {
  const panel = mountPanel({ previews: [], previewStatus: 'failed' })
  await panel.get('[role="alert"] button').trigger('click')
  expect(panel.emitted('retry')).toHaveLength(1)
})

it('offers the current campaign when another tab has changed it', async () => {
  const panel = mountPanel({ previews: [], previewStatus: 'outdated' })
  expect(panel.text()).toContain(texts.previews.outdated)
  await panel.get('[role="alert"] button').trigger('click')
  expect(panel.emitted('reload')).toHaveLength(1)
})
