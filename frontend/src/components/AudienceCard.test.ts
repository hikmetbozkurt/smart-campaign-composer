import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'

import { buildSubsequentId } from '../services/briefInterpretation'
import { fetchCities } from '../services/campaignService'
import type { Segment } from '../services/campaignTypes'
import { buildSegmentCampaign, cartCondition, cityCondition } from '../testing/campaignFixtures'
import { texts } from '../texts/tr'
import AudienceCard from './AudienceCard.vue'

vi.mock('../services/campaignService')

beforeEach(() => {
  vi.mocked(fetchCities).mockResolvedValue(['Ankara', 'İstanbul'])
})
afterEach(() => vi.resetAllMocks())

const { segment, audience, channels } = buildSegmentCampaign()

function mountCard(props = {}) {
  return mount(AudienceCard, {
    props: { segment, audience, channels, activeTask: null, hasUnsavedChanges: false, ...props },
  })
}

function changeSegment(changes: Partial<Segment>) {
  return { segment: { ...segment!, ...changes } }
}

it('shows the rule and the counts, and refreshes them', async () => {
  const card = mountCard()
  expect(card.findAll('li strong').map((name) => name.text())).toEqual([
    'Şehir',
    'Sepete ekledi',
    'Satın almadı',
  ])
  expect(card.get('.matched').text()).toContain('1.140')
  expect(card.get('[data-channel="sms"]').text()).toContain('850')
  expect(card.get('[data-channel="email"]').text()).toContain('1.020')
  expect(card.find('.notice').exists()).toBe(false)

  await card.get('.refreshAudience').trigger('click')
  expect(card.emitted('refresh')).toHaveLength(1)
})

it('shows the loading and the empty state', () => {
  const loading = mountCard({ segment: null, audience: null, activeTask: 'segment' })
  expect(loading.get('[role="status"]').text()).toBe(texts.audience.generating)
  expect(mountCard({ segment: null, audience: null }).text()).toContain(texts.audience.empty)
})

it('warns clearly when everyone is selected', () => {
  const card = mountCard(changeSegment({ outcome: 'allUsers', conditions: [] }))
  expect(card.get('.allUsers').text()).toContain(texts.audience.allUsersTitle)
  expect(card.find('form').exists()).toBe(false)
})

it('shows the question and the unsupported requests', () => {
  const card = mountCard({
    ...changeSegment({
      outcome: 'needsClarification',
      conditions: [],
      description: '',
      clarificationQuestion: 'Hangi şehir?',
      unsupportedRequests: ['Cinsiyete göre seçim'],
    }),
    audience: null,
  })
  expect(card.text()).toContain('Hangi şehir?')
  expect(card.text()).toContain('Cinsiyete göre seçim')
  expect(card.find('.matched').exists()).toBe(false)
})

it('says so when nobody matches', () => {
  const card = mountCard({ audience: { ...audience!, matched: 0, sms: 0, email: 0 } })
  expect(card.text()).toContain(texts.audience.nobodyMatches)
})

it('changes the value of a condition and sends the rest as it came', async () => {
  const card = mountCard()
  await flushPromises()
  await card.get('select').setValue('Ankara')
  await card.get('input[type="number"]').setValue('10')
  expect(card.emitted('update:hasUnsavedChanges')).toEqual([[true]])

  await card.get('form').trigger('submit')
  expect(card.emitted('changeConditions')).toEqual([
    [
      [
        { ...cityCondition, values: ['İstanbul', 'Ankara'] },
        { ...cartCondition, days: 10 },
      ],
    ],
  ])
})

it('removes a condition but never the last one', async () => {
  const card = mountCard()
  await card.get('.removeCondition').trigger('click')
  expect(card.findAll('.removeCondition')).toHaveLength(1)
  expect(card.get('.removeCondition').attributes()).toHaveProperty('disabled')

  await card.get('form').trigger('submit')
  expect(card.emitted('changeConditions')).toEqual([[[cartCondition]]])
})

it('puts the stored conditions back on request', async () => {
  const card = mountCard()
  await card.get('.removeCondition').trigger('click')
  await card.get('form .buttonRow button[type="button"]').trigger('click')
  expect(card.findAll('.removeCondition')).toHaveLength(2)
  expect(card.emitted('update:hasUnsavedChanges')).toEqual([[true], [false]])
})

it('closes a channel but never the last one', async () => {
  const card = mountCard()
  await card.get('[data-channel="email"] input').trigger('click')
  expect(card.emitted('changeChannels')).toEqual([[['sms']]])

  await card.setProps({ channels: ['sms'] })
  expect(card.get('[data-channel="sms"] input').attributes()).toHaveProperty('disabled')
  await card.get('[data-channel="email"] input').trigger('click')
  expect(card.emitted('changeChannels')![1]).toEqual([['sms', 'email']])
})

it('shows which condition belongs to the phrase under the pointer', () => {
  const card = mountCard({ highlightedId: buildSubsequentId(cartCondition.id) })
  expect(card.get('li.isHighlighted').text()).toContain('Satın almadı')
})
