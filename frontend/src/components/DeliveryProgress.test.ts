import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'

import { buildChannelProgress, buildProgress } from '../testing/campaignFixtures'
import { texts } from '../texts/tr'
import DeliveryProgress from './DeliveryProgress.vue'

it('shows every count of the open channels', () => {
  const dashboard = mount(DeliveryProgress, {
    props: { progress: buildProgress(), isConnectionLost: false },
  })
  expect(dashboard.findAll('article')).toHaveLength(1)
  const counts = dashboard.findAll('dd').map((count) => count.text())
  expect(counts).toEqual(['410', '420', '2', '6', '1'])
  expect(dashboard.text()).toContain(`429 ${texts.tracking.total('839')}`)
  expect(dashboard.get('.pace').text()).toBe(texts.tracking.rate('88'))
  expect(dashboard.get('[role="progressbar"]').attributes()).toMatchObject({
    'aria-valuenow': '429',
    'aria-valuemax': '839',
  })
})

it('shows a pause instead of the rate, and neither at the end', async () => {
  const pausedUntil = '2026-12-25T14:06:00Z'
  const dashboard = mount(DeliveryProgress, {
    props: {
      progress: buildProgress({ channels: { email: buildChannelProgress({ pausedUntil }) } }),
      isConnectionLost: false,
    },
  })
  expect(dashboard.get('.pace').text()).toContain('429')

  const finished = buildChannelProgress({ pausedUntil, queued: 0, sending: 0 })
  await dashboard.setProps({ progress: buildProgress({ channels: { email: finished } }) })
  expect(dashboard.get('.pace').text()).toBe('')
})

it('keeps the last numbers while the connection is lost', () => {
  const dashboard = mount(DeliveryProgress, {
    props: { progress: buildProgress(), isConnectionLost: true },
  })
  expect(dashboard.get('[role="status"]').text()).toBe(texts.tracking.connectionLost)
  expect(dashboard.get('[data-count="sent"]').text()).toContain('420')
})
