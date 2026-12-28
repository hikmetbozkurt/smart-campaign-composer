import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'

import App from './App.vue'
import { ApiError, approvalBlockedCode, connectionLostCode } from './services/apiClient'
import { sendingsAddress, writeCampaignId } from './services/campaignAddress'
import * as campaignService from './services/campaignService'
import * as trackingService from './services/trackingService'
import {
  ayse,
  buildApprovedCampaign,
  buildDelivery,
  buildProgress,
  buildReadyCampaign,
} from './testing/campaignFixtures'
import { stubDialog } from './testing/stubDialog'
import { texts } from './texts/tr'

vi.mock('./services/campaignService')
vi.mock('./services/trackingService')
vi.mock('./services/systemInfoService', () => ({
  fetchSystemInfo: () => Promise.resolve({ llmMode: 'mock', llmModel: null }),
}))
vi.mock('./services/systemStatusService', () => ({
  fetchSystemStatus: () => Promise.resolve('ready'),
}))

const service = vi.mocked(campaignService)
const ready = buildReadyCampaign()

beforeEach(() => {
  stubDialog()
  writeCampaignId(ready.id)
  service.fetchCampaign.mockResolvedValue(ready)
  service.fetchPreviews.mockResolvedValue([ayse])
  service.fetchCampaigns.mockResolvedValue([])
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

  await app.get('.editBrief').trigger('click')
  await app.get('#brief').setValue('Bambaşka bir brief')
  expect(approval.text()).not.toContain(texts.approval.ready)
  expect(approval.text()).toContain(texts.approval.unsavedBrief)

  await app.get('.briefForm .resetBrief').trigger('click')
  expect(approval.text()).toContain(texts.approval.ready)
})

it('does not call the old draft ready while a new one is generated', async () => {
  const { app, approval } = await openReadyCampaign()
  service.generateSegment.mockReturnValue(new Promise(() => {}))
  await app.get('.editBrief').trigger('click')
  await app.get('.briefForm').trigger('submit')
  expect(approval.text()).not.toContain(texts.approval.ready)
  expect(approval.text()).toContain(texts.approval.busy)
})

it('never sends a brief that the marketer gave up', async () => {
  const { app } = await openReadyCampaign()
  service.changeBrief.mockRejectedValue(new ApiError(connectionLostCode, 'Cevap yok'))
  await app.get('.editBrief').trigger('click')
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
  await app.get('.editBrief').trigger('click')
  await app.get('.briefForm').trigger('submit')
  await flushPromises()
  expect(app.find('.notice[role="alert"] button').exists()).toBe(true)

  await app.get('.editBrief').trigger('click')
  await app.get('#brief').setValue('Başka bir brief')
  expect(app.find('.notice[role="alert"] button').exists()).toBe(false)
})

it('asks before the approval and then follows the sending', async () => {
  let listener!: trackingService.ProgressListener
  vi.mocked(trackingService.followProgress).mockImplementation((_, given) => {
    listener = given
    return () => {}
  })
  vi.mocked(trackingService.fetchDeliveries).mockResolvedValue({
    deliveries: [buildDelivery()],
    nextCursor: null,
  })
  service.approveCampaign.mockResolvedValue(buildApprovedCampaign())
  const { app, approval } = await openReadyCampaign()

  await approval.get('.primaryButton').trigger('click')
  const dialog = app.get('dialog')
  expect(dialog.attributes('open')).toBeDefined()
  expect(dialog.text()).toContain(texts.approval.messageCount.sms('850'))
  expect(dialog.text()).toContain(texts.approval.messageCount.email('1.020'))
  expect(service.approveCampaign).not.toHaveBeenCalled()

  await dialog.get('.primaryButton').trigger('click')
  await flushPromises()
  expect(service.approveCampaign).toHaveBeenCalledExactlyOnceWith(ready)
  expect(app.find('.briefForm').exists()).toBe(false)
  expect(app.find('.messageEditor').exists()).toBe(false)
  expect(app.text()).not.toContain(texts.approval.ready)
  expect(app.get('.removedAtApproval').text()).toBe(texts.tracking.removedAtApproval('3'))
  expect(app.get('.campaignStatus').text()).toBe(texts.campaigns.statuses.sending)

  listener.showProgress(buildProgress({ status: 'completed' }))
  await flushPromises()
  expect(app.get('.campaignStatus').text()).toBe(texts.campaigns.statuses.completed)
})

it('no longer calls the draft ready after the approval was refused', async () => {
  const { app, approval } = await openReadyCampaign()
  service.approveCampaign.mockRejectedValue(
    new ApiError(approvalBlockedCode, 'Onaylanamadı', {
      approvalBlockers: ['audienceEmpty'],
      limitReport: null,
    }),
  )
  await approval.get('.primaryButton').trigger('click')
  await app.get('dialog .primaryButton').trigger('click')
  await flushPromises()
  expect(approval.text()).not.toContain(texts.approval.ready)
  expect(approval.text()).toContain(texts.approval.blockers.audienceEmpty)
  expect(approval.get('.primaryButton').attributes('disabled')).toBeDefined()
  expect(app.get('.notice[role="alert"]').text()).toContain(texts.approval.refreshHint)

  service.refreshAudience.mockResolvedValue(ready)
  const buttons = app.findAll('button')
  await buttons.find((button) => button.text() === texts.audience.refresh)!.trigger('click')
  await flushPromises()
  expect(approval.text()).toContain(texts.approval.ready)
})

it('lists the campaigns only while none is open', async () => {
  service.fetchCampaigns.mockResolvedValue([
    {
      id: 'c 1',
      name: null,
      status: 'completed',
      brief: 'Eski brief',
      createdAt: '2026-12-25T14:00:00Z',
    },
  ])
  await openReadyCampaign()
  expect(service.fetchCampaigns).not.toHaveBeenCalled()

  writeCampaignId(null)
  const app = mount(App)
  await flushPromises()
  const list = app.get('.campaignList')
  expect(list.get('a').attributes('href')).toBe('?campaign=c+1')
  expect(list.text()).toContain(texts.campaigns.statuses.completed)
})

it('shows only the approved campaigns, and no form, among the sendings', async () => {
  const summary = { name: 'Bahar', brief: 'Brief', createdAt: '2026-12-25T14:00:00Z' }
  service.fetchCampaigns.mockResolvedValue([
    { ...summary, id: 'c1', status: 'draft' },
    { ...summary, id: 'c2', status: 'sending' },
  ])
  window.history.replaceState(null, '', sendingsAddress)
  const app = mount(App)
  await flushPromises()
  expect(app.findAll('.campaignList a').map((link) => link.attributes('href'))).toEqual([
    '?campaign=c2',
  ])
  expect(app.find('.briefForm').exists()).toBe(false)
  window.history.replaceState(null, '', '/')
})

it('renames the campaign and keeps a refused name on the screen', async () => {
  const { app } = await openReadyCampaign()
  await app.get('.campaignTitle button').trigger('click')
  await app.get('.campaignTitle input').setValue('Bahar')
  service.changeName.mockRejectedValueOnce(new ApiError(connectionLostCode, 'Cevap yok'))
  await app.get('.campaignTitle').trigger('submit')
  await flushPromises()
  expect(app.get('.notice[role="alert"]').text()).toContain('Cevap yok')
  expect(app.get<HTMLInputElement>('.campaignTitle input').element.value).toBe('Bahar')

  service.changeName.mockResolvedValue(buildReadyCampaign({ name: 'Bahar' }))
  await app.get('.campaignTitle').trigger('submit')
  await flushPromises()
  expect(app.get('h1').text()).toBe('Bahar')
})

it('starts light and remembers the dark theme', async () => {
  const { app } = await openReadyCampaign()
  expect(document.documentElement.dataset.theme).toBe('light')
  await app.get('.themeToggle').trigger('click')
  expect(document.documentElement.dataset.theme).toBe('dark')
  await openReadyCampaign()
  expect(document.documentElement.dataset.theme).toBe('dark')
  localStorage.clear()
})
