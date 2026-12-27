import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { shallowRef } from 'vue'

import { createConnectionLostError } from '../services/apiClient'
import { fetchCampaign, fetchPreviews } from '../services/campaignService'
import type { Campaign, Preview } from '../services/campaignTypes'
import { ayse, buildReadyCampaign, buildSegmentCampaign } from '../testing/campaignFixtures'
import { usePreviews } from './usePreviews'

vi.mock('../services/campaignService')

beforeEach(() => {
  vi.mocked(fetchCampaign).mockResolvedValue(buildReadyCampaign())
})
afterEach(() => vi.resetAllMocks())

it('asks for examples only when there are texts', async () => {
  vi.mocked(fetchPreviews).mockResolvedValue([ayse])
  const campaign = shallowRef<Campaign | null>(buildSegmentCampaign())
  const { previews, previewStatus } = usePreviews(campaign)
  expect(fetchPreviews).not.toHaveBeenCalled()

  campaign.value = buildReadyCampaign()
  await flushPromises()
  expect(previews.value).toEqual([ayse])
  expect(previewStatus.value).toBe('loaded')
})

it('hides the old messages while the new ones load', async () => {
  vi.mocked(fetchPreviews)
    .mockResolvedValueOnce([ayse])
    .mockReturnValueOnce(new Promise(() => {}))
  const campaign = shallowRef<Campaign | null>(buildReadyCampaign())
  const { previews, previewStatus } = usePreviews(campaign)
  await flushPromises()
  campaign.value = buildReadyCampaign({ version: 4 })
  await flushPromises()
  expect(previewStatus.value).toBe('loading')
  expect(previews.value).toEqual([])
})

it('does not show the messages of a newer version from another tab', async () => {
  vi.mocked(fetchPreviews).mockResolvedValue([ayse])
  vi.mocked(fetchCampaign).mockResolvedValue(buildReadyCampaign({ version: 4 }))
  const { previews, previewStatus } = usePreviews(shallowRef(buildReadyCampaign()))
  await flushPromises()
  expect(previews.value).toEqual([])
  expect(previewStatus.value).toBe('outdated')
})

it('ignores a late answer for an older version', async () => {
  let answerFirst!: (previews: Preview[]) => void
  vi.mocked(fetchPreviews)
    .mockReturnValueOnce(new Promise((resolve) => (answerFirst = resolve)))
    .mockResolvedValueOnce([ayse])
  const campaign = shallowRef<Campaign | null>(buildReadyCampaign())
  const { previews } = usePreviews(campaign)
  vi.mocked(fetchCampaign).mockResolvedValue(buildReadyCampaign({ version: 4 }))
  campaign.value = buildReadyCampaign({ version: 4 })
  await flushPromises()
  answerFirst([])
  await flushPromises()
  expect(previews.value).toEqual([ayse])
})

it('reports a failure and can load again', async () => {
  vi.mocked(fetchPreviews)
    .mockRejectedValueOnce(createConnectionLostError())
    .mockResolvedValueOnce([ayse])
  const { previews, previewStatus, loadPreviews } = usePreviews(shallowRef(buildReadyCampaign()))
  await flushPromises()
  expect(previewStatus.value).toBe('failed')
  await loadPreviews()
  expect(previews.value).toEqual([ayse])
})
