import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'

import { fetchSystemInfo } from '../services/systemInfoService'
import { texts } from '../texts/tr'
import LlmBadge from './LlmBadge.vue'

vi.mock('../services/systemInfoService')

afterEach(() => vi.resetAllMocks())

it.each([
  ['mock', { llmMode: 'mock' as const, llmModel: null }, texts.llm.mock],
  ['Claude', { llmMode: 'claude' as const, llmModel: 'model-1' }, texts.llm.claude('model-1')],
])('tells that %s is running', async (_name, systemInfo, expectedText) => {
  vi.mocked(fetchSystemInfo).mockResolvedValue(systemInfo)
  const badge = mount(LlmBadge)
  expect(badge.text()).toBe(texts.llm.loading)
  await flushPromises()
  expect(badge.text()).toBe(expectedText)
})

it('tells that the mode is unknown', async () => {
  vi.mocked(fetchSystemInfo).mockRejectedValue(new Error('lost'))
  const badge = mount(LlmBadge)
  await flushPromises()
  expect(badge.text()).toBe(texts.llm.unavailable)
})
