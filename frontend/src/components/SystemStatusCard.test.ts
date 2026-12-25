import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'

import { fetchSystemStatus } from '../services/systemStatusService'
import { texts } from '../texts/tr'
import SystemStatusCard from './SystemStatusCard.vue'

vi.mock('../services/systemStatusService')

afterEach(() => vi.resetAllMocks())

it('shows the check, its failure and the recovery', async () => {
  vi.mocked(fetchSystemStatus).mockResolvedValueOnce('unreachable').mockResolvedValueOnce('ready')
  const card = mount(SystemStatusCard)
  const statusLine = card.get('[role="status"]')

  expect(statusLine.text()).toBe(texts.systemStatus.checking)
  await flushPromises()
  expect(statusLine.text()).toBe(texts.systemStatus.unreachable)

  await card.get('button').trigger('click')
  await flushPromises()
  expect(statusLine.text()).toBe(texts.systemStatus.ready)
})
