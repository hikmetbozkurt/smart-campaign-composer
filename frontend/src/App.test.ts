import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'

import App from './App.vue'
import { ApiError, connectionLostCode } from './services/apiClient'
import { writeCampaignId } from './services/campaignAddress'
import * as campaignService from './services/campaignService'
import { ayse, buildReadyCampaign } from './testing/campaignFixtures'
import { texts } from './texts/tr'

vi.mock('./services/campaignService')
vi.mock('./services/systemInfoService', () => ({
  fetchSystemInfo: () => Promise.resolve({ llmMode: 'mock', llmModel: null }),
}))
vi.mock('./services/systemStatusService', () => ({
  fetchSystemStatus: () => Promise.resolve('ready'),
}))

const service = vi.mocked(campaignService)
const ready = buildReadyCampaign()

beforeEach(() => {
  writeCampaignId(ready.id)
  service.fetchCampaign.mockResolvedValue(ready)
  service.fetchPreviews.mockResolvedValue([ayse])
  service.fetchCities.mockResolvedValue(['Ankara', 'İstanbul'])
})

afterEach(() => {
  writeCampaignId(null)
  vi.resetAllMocks()
})

async function openReadyCampaign() {
  const app = mount(App)
  await flushPromises()
  return { app, approval: app.get('.approvalStatus') }
}

it('does not call the old draft ready after the brief was changed', async () => {
  const { app, approval } = await openReadyCampaign()
  expect(approval.text()).toContain(texts.approval.ready)

  await app.get('#brief').setValue('Bambaşka bir brief')
  expect(approval.text()).not.toContain(texts.approval.ready)
  expect(approval.text()).toContain(texts.approval.unsavedBrief)

  await app.get('.briefForm .resetBrief').trigger('click')
  expect(approval.text()).toContain(texts.approval.ready)
})

it('does not call the old draft ready while a new one is generated', async () => {
  const { app, approval } = await openReadyCampaign()
  service.generateSegment.mockReturnValue(new Promise(() => {}))
  await app.get('.briefForm').trigger('submit')
  expect(approval.text()).not.toContain(texts.approval.ready)
  expect(approval.text()).toContain(texts.approval.busy)
})

it('never sends a brief that the marketer gave up', async () => {
  const { app } = await openReadyCampaign()
  service.changeBrief.mockRejectedValue(new ApiError(connectionLostCode, 'Cevap yok'))
  await app.get('#brief').setValue('Vazgeçilen brief')
  await app.get('.briefForm').trigger('submit')
  await flushPromises()
  expect(app.get('.notice[role="alert"]').text()).toContain('Cevap yok')
  expect(service.changeBrief).toHaveBeenCalledTimes(1)

  await app.get('.briefForm .resetBrief').trigger('click')
  for (const button of app.findAll('.notice[role="alert"] button')) await button.trigger('click')
  await flushPromises()
  expect(service.changeBrief).toHaveBeenCalledTimes(1)
})

it('does not repeat the stored brief while another one is on the screen', async () => {
  const { app } = await openReadyCampaign()
  service.generateSegment.mockRejectedValue(new ApiError('llmUnavailable', 'Ulaşılamıyor'))
  await app.get('.briefForm').trigger('submit')
  await flushPromises()
  expect(app.find('.notice[role="alert"] button').exists()).toBe(true)

  await app.get('#brief').setValue('Başka bir brief')
  expect(app.find('.notice[role="alert"] button').exists()).toBe(false)
})
