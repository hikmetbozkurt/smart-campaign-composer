import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'

import { fetchCities } from '../services/campaignService'
import { texts } from '../texts/tr'
import CityPicker from './CityPicker.vue'

vi.mock('../services/campaignService')

afterEach(() => vi.resetAllMocks())

function mountPicker(modelValue: string[]) {
  return mount(CityPicker, { props: { modelValue, label: 'Şehir:', isLocked: false } })
}

it('offers the other cities in the order of the Turkish alphabet', async () => {
  vi.mocked(fetchCities).mockResolvedValue(['Ankara', 'Trabzon', 'İzmir', 'Çorum', 'Denizli'])
  const picker = mountPicker(['Ankara'])
  expect(picker.get('select').text()).toBe(texts.cities.loading)
  await flushPromises()
  expect(picker.findAll('option').map((option) => option.text())).toEqual([
    texts.cities.add,
    'Çorum',
    'Denizli',
    'İzmir',
    'Trabzon',
  ])

  await picker.get('select').setValue('İzmir')
  expect(picker.emitted('update:modelValue')).toEqual([[['Ankara', 'İzmir']]])
})

it('removes a city but never the last one', async () => {
  vi.mocked(fetchCities).mockResolvedValue(['Ankara', 'İzmir'])
  const picker = mountPicker(['Ankara', 'İzmir'])
  await picker.get('.chosenCity').trigger('click')
  expect(picker.emitted('update:modelValue')).toEqual([[['İzmir']]])

  await picker.setProps({ modelValue: ['İzmir'] })
  expect(picker.get('.chosenCity').attributes()).toHaveProperty('disabled')
})

it('keeps the chosen cities when the list fails, and loads it again', async () => {
  vi.mocked(fetchCities)
    .mockRejectedValueOnce(new Error('lost'))
    .mockResolvedValueOnce(['Ankara', 'İzmir'])
  const picker = mountPicker(['Ankara'])
  await flushPromises()
  expect(picker.get('[role="alert"]').text()).toBe(texts.cities.failed)
  expect(picker.get('.chosenCity').text()).toContain('Ankara')

  await picker.findAll('button')[1]!.trigger('click')
  await flushPromises()
  expect(picker.findAll('option')).toHaveLength(2)
})
