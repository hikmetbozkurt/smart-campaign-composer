<script setup lang="ts">
import { computed } from 'vue'

import { useCities } from '../composables/useCities'
import { texts } from '../texts/tr'

defineProps<{ label: string; isLocked: boolean }>()
const chosenCities = defineModel<string[]>({ required: true })

const { cities, cityListStatus, loadCities } = useCities()
const otherCities = computed(() =>
  cities.value.filter((city) => !chosenCities.value.includes(city)),
)

function addCity(event: Event) {
  const select = event.target as HTMLSelectElement
  chosenCities.value = [...chosenCities.value, select.value]
  // Back to the first entry, ready for the next city.
  select.value = ''
}

function removeCity(removed: string) {
  chosenCities.value = chosenCities.value.filter((city) => city !== removed)
}
</script>

<template>
  <div class="cityPicker" role="group" :aria-label="label">
    <button
      v-for="city in chosenCities"
      :key="city"
      type="button"
      class="plainButton chosenCity"
      :disabled="isLocked || chosenCities.length === 1"
      :title="chosenCities.length === 1 ? texts.cities.lastCity : undefined"
      :aria-label="texts.cities.remove(city)"
      @click="removeCity(city)"
    >
      {{ city }} <span v-if="chosenCities.length > 1" aria-hidden="true">×</span>
    </button>
    <template v-if="cityListStatus === 'failed'">
      <span role="alert">{{ texts.cities.failed }}</span>
      <button type="button" class="plainButton" @click="loadCities">
        {{ texts.failure.retry }}
      </button>
    </template>
    <select
      v-else-if="cityListStatus === 'loading' || otherCities.length"
      :aria-label="texts.cities.addTo(label)"
      :disabled="isLocked || cityListStatus === 'loading'"
      @change="addCity"
    >
      <option value="">
        {{ cityListStatus === 'loading' ? texts.cities.loading : texts.cities.add }}
      </option>
      <option v-for="city in otherCities" :key="city" :value="city">{{ city }}</option>
    </select>
  </div>
</template>

<style scoped>
.cityPicker {
  display: flex;
  flex: 1;
  flex-wrap: wrap;
  gap: 0 1rem;
  align-items: center;
  min-width: 0;
}

/* The last city is a plain value, not a button that is out of order. */
.chosenCity:disabled {
  opacity: 1;
  cursor: default;
}

.chosenCity {
  gap: 0.375rem;
}

select {
  width: 8rem;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--mutedColor);
  font-size: 0.9375rem;
}

select > option {
  background: var(--surfaceColor);
  color: var(--textColor);
}
</style>
