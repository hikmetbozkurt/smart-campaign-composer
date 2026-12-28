import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'

import { ApiError, connectionLostCode, versionConflictCode } from '../services/apiClient'
import { readCampaignId, writeCampaignId } from '../services/campaignAddress'
import * as campaignService from '../services/campaignService'
import { generateContent } from '../services/contentStreamService'
import {
  buildApprovedCampaign,
  buildBriefCampaign,
  buildReadyCampaign,
  buildSegmentCampaign,
  cityCondition,
} from '../testing/campaignFixtures'
import { useCampaignDraft } from './useCampaignDraft'

vi.mock('../services/campaignService')
vi.mock('../services/contentStreamService')

const service = vi.mocked(campaignService)
const generateContentMock = vi.mocked(generateContent)

const created = buildBriefCampaign()
const segmented = buildSegmentCampaign()
const ready = buildReadyCampaign()
const connectionLost = new ApiError(connectionLostCode, 'Cevap yok')
const llmUnavailable = new ApiError('llmUnavailable', 'Ulaşılamıyor')

beforeEach(() => {
  writeCampaignId(null)
  service.createCampaign.mockResolvedValue(created)
  service.changeBrief.mockResolvedValue(created)
  service.generateSegment.mockResolvedValue(segmented)
  service.fetchCampaign.mockResolvedValue(ready)
  generateContentMock.mockResolvedValue(ready)
})

afterEach(() => vi.resetAllMocks())

function mountDraft() {
  let draft!: ReturnType<typeof useCampaignDraft>
  mount({
    setup() {
      draft = useCampaignDraft()
      return () => null
    },
  })
  return draft
}

async function openReadyCampaign() {
  writeCampaignId(ready.id)
  const draft = mountDraft()
  await flushPromises()
  return draft
}

it('goes from a brief to a finished draft with one call', async () => {
  const draft = mountDraft()
  await draft.generateDraft(`  ${created.brief} `)

  expect(service.createCampaign).toHaveBeenCalledWith(created.brief)
  expect(service.generateSegment).toHaveBeenCalledWith(created)
  expect(generateContentMock).toHaveBeenCalledWith(segmented, expect.anything())
  expect(draft.campaign.value).toEqual(ready)
  expect(draft.activeTask.value).toBeNull()
  expect(readCampaignId()).toBe(ready.id)
})

it('opens the campaign of the page address', async () => {
  const draft = await openReadyCampaign()
  expect(service.fetchCampaign).toHaveBeenCalledWith(ready.id)
  expect(draft.campaign.value).toEqual(ready)
})

it('shows the texts while they are written and clears them on a restart', async () => {
  let finish!: () => void
  generateContentMock.mockReturnValue(new Promise((resolve) => (finish = () => resolve(ready))))
  const draft = mountDraft()
  const generation = draft.generateDraft(created.brief)
  await flushPromises()
  const listener = generateContentMock.mock.calls[0]![1]

  listener.appendText('smsBody', 'Mer')
  listener.appendText('smsBody', 'haba')
  expect(draft.writingContent.value?.texts.smsBody).toBe('Merhaba')
  listener.restart(2)
  expect(draft.writingContent.value).toMatchObject({ texts: { smsBody: '' }, attempt: 2 })

  finish()
  await generation
  expect(draft.writingContent.value).toBeNull()
})

it('repeats only the segment, then writes the texts, when the segment failed', async () => {
  service.generateSegment.mockRejectedValueOnce(llmUnavailable)
  const draft = mountDraft()
  await draft.generateDraft(created.brief)
  expect(draft.failure.value).toEqual({ task: 'segment', error: llmUnavailable })
  expect(generateContentMock).not.toHaveBeenCalled()

  await draft.retryFailedTask()
  expect(service.createCampaign).toHaveBeenCalledTimes(1)
  expect(draft.failure.value).toBeNull()
  expect(draft.campaign.value).toEqual(ready)
})

it('repeats only the texts when the texts failed', async () => {
  generateContentMock.mockRejectedValueOnce(llmUnavailable)
  const draft = mountDraft()
  await draft.generateDraft(created.brief)
  expect(draft.failure.value?.task).toBe('content')
  expect(draft.campaign.value).toEqual(segmented)

  await draft.retryFailedTask()
  expect(service.generateSegment).toHaveBeenCalledTimes(1)
  expect(draft.campaign.value).toEqual(ready)
})

it('reads the campaign again when the connection breaks, and finds the saved texts', async () => {
  generateContentMock.mockImplementation(async (_draft, listener) => {
    listener.appendText('smsBody', ready.content!.smsBody)
    listener.appendText('emailSubject', ready.content!.emailSubject)
    listener.appendText('emailBody', ready.content!.emailBody)
    throw connectionLost
  })
  const draft = mountDraft()
  await draft.generateDraft(created.brief)
  expect(service.fetchCampaign).toHaveBeenCalledWith(segmented.id)
  expect(draft.failure.value).toBeNull()
  expect(draft.campaign.value).toEqual(ready)
})

it('shows the lost connection when nothing was saved', async () => {
  generateContentMock.mockRejectedValue(connectionLost)
  service.fetchCampaign.mockResolvedValue(segmented)
  const draft = mountDraft()
  await draft.generateDraft(created.brief)
  expect(draft.failure.value).toEqual({ task: 'content', error: connectionLost })
})

it('does not take the texts of another tab for its own when the connection breaks', async () => {
  const draft = await openReadyCampaign()
  generateContentMock.mockImplementation(async (_draft, listener) => {
    listener.appendText('smsBody', 'Yarım')
    throw connectionLost
  })
  service.fetchCampaign.mockResolvedValue(buildReadyCampaign({ version: ready.version + 1 }))
  await draft.regenerateContent()
  expect(draft.failure.value?.error.code).toBe(versionConflictCode)
  expect(draft.campaign.value).toEqual(ready)
})

it('finds the first segment after a lost answer and goes on', async () => {
  service.generateSegment.mockRejectedValue(connectionLost)
  service.fetchCampaign.mockResolvedValue(segmented)
  const draft = mountDraft()
  await draft.generateDraft(created.brief)
  expect(generateContentMock).toHaveBeenCalledWith(segmented, expect.anything())
  expect(draft.campaign.value).toEqual(ready)
})

it('does not write over the texts of another tab after a lost new segment', async () => {
  const draft = await openReadyCampaign()
  service.generateSegment.mockRejectedValue(connectionLost)
  service.fetchCampaign.mockResolvedValue(buildReadyCampaign({ version: ready.version + 1 }))
  await draft.generateDraft(ready.brief)
  expect(generateContentMock).not.toHaveBeenCalled()
  expect(draft.failure.value?.error.code).toBe(versionConflictCode)
  expect(draft.campaign.value).toEqual(ready)
})

it('does not write texts while the brief needs clarification', async () => {
  const unclear = buildSegmentCampaign({
    segment: {
      ...segmented.segment!,
      outcome: 'needsClarification',
      conditions: [],
      clarificationQuestion: 'Kimlere?',
    },
    audience: null,
  })
  service.generateSegment.mockResolvedValue(unclear)
  const draft = mountDraft()
  await draft.generateDraft(created.brief)
  expect(draft.campaign.value).toEqual(unclear)
  expect(generateContentMock).not.toHaveBeenCalled()
})

it('changes the brief of an open campaign instead of creating another one', async () => {
  const draft = await openReadyCampaign()
  await draft.generateDraft('Yeni brief')
  expect(service.changeBrief).toHaveBeenCalledWith(ready, 'Yeni brief')
  expect(service.createCampaign).not.toHaveBeenCalled()
})

it('asks for new answers when the brief did not change', async () => {
  const draft = await openReadyCampaign()
  await draft.generateDraft(ready.brief)
  expect(service.changeBrief).not.toHaveBeenCalled()
  expect(service.generateSegment).toHaveBeenCalledWith(ready)
})

it('keeps the campaign when an edit is rejected, and loads the current one on request', async () => {
  const draft = await openReadyCampaign()
  const conflict = new ApiError('versionConflict', 'Değişti')
  service.changeConditions.mockRejectedValue(conflict)
  await draft.changeConditions([cityCondition])
  expect(draft.failure.value).toEqual({ task: 'conditions', error: conflict })
  expect(draft.campaign.value).toEqual(ready)

  const current = buildReadyCampaign({ version: 9 })
  service.fetchCampaign.mockResolvedValue(current)
  await draft.reloadCampaign()
  expect(draft.failure.value).toBeNull()
  expect(draft.campaign.value).toEqual(current)
})

it('ignores a second action while one is running', async () => {
  const draft = await openReadyCampaign()
  service.refreshAudience.mockReturnValue(new Promise(() => {}))
  draft.refreshAudience()
  await draft.changeChannels(['sms'])
  expect(service.changeChannels).not.toHaveBeenCalled()
  expect(draft.activeTask.value).toBe('audience')
})

it('changes the name', async () => {
  const draft = await openReadyCampaign()
  service.changeName.mockResolvedValue(buildReadyCampaign({ name: 'Bahar' }))
  await draft.changeName('Bahar')
  expect(service.changeName).toHaveBeenCalledWith(ready, 'Bahar')
  expect(draft.campaign.value?.name).toBe('Bahar')
})

it('asks again when the answer to the approval is lost', async () => {
  const approved = buildApprovedCampaign()
  service.approveCampaign.mockRejectedValueOnce(connectionLost).mockResolvedValueOnce(approved)
  const draft = await openReadyCampaign()
  await draft.approveCampaign()
  expect(draft.campaign.value).toEqual(approved)
  expect(draft.failure.value).toBeNull()
})

it('does not repeat a refused approval', async () => {
  service.approveCampaign.mockRejectedValue(new ApiError(versionConflictCode, 'Değişti'))
  const draft = await openReadyCampaign()
  await draft.approveCampaign()
  expect(service.approveCampaign).toHaveBeenCalledTimes(1)
  expect(draft.failure.value?.task).toBe('approval')
  expect(draft.campaign.value?.status).toBe('draft')
})
