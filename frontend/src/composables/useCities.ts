import { onMounted, ref, shallowRef } from 'vue'

import { fetchCities } from '../services/campaignService'
import { texts } from '../texts/tr'

export type CityListStatus = 'loading' | 'loaded' | 'failed'

export function useCities() {
  const cities = shallowRef<string[]>([])
  const cityListStatus = ref<CityListStatus>('loading')

  async function loadCities() {
    cityListStatus.value = 'loading'
    const loaded = await fetchCities().catch(() => null)
    // The database does not sort İ, Ş and Ç like the Turkish alphabet.
    cities.value = loaded?.sort((a, b) => a.localeCompare(b, texts.locale)) ?? []
    cityListStatus.value = loaded ? 'loaded' : 'failed'
  }

  onMounted(loadCities)

  return { cities, cityListStatus, loadCities }
}
