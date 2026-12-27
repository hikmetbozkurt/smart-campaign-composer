<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'

import type { DraftTask } from '../composables/useCampaignDraft'
import type { Condition } from '../services/campaignTypes'
import { texts } from '../texts/tr'
import CityPicker from './CityPicker.vue'

const props = defineProps<{ conditions: Condition[]; activeTask: DraftTask | null }>()
const emit = defineEmits<{ apply: [conditions: Condition[]] }>()
const hasUnsavedChanges = defineModel<boolean>('hasUnsavedChanges', { required: true })

const minDays = 1
const maxDays = 365

const drafts = ref<Condition[]>([])
const storedConditions = computed(() => JSON.stringify(props.conditions))
const isLastCondition = computed(() => drafts.value.length === 1)

function resetDrafts() {
  drafts.value = JSON.parse(storedConditions.value)
}

function readSentence({ field, event, operator }: Condition) {
  const sentence = texts.conditions.sentences[`${field ?? event}.${operator}`]
  const [before, after] = sentence ?? [operator, '']
  return { before, after }
}

function describeCondition(condition: Condition) {
  const { before, after } = readSentence(condition)
  const value = condition.values?.join(', ') ?? condition.days ?? condition.value
  return `${before} ${value} ${after}`.trim()
}

watch(storedConditions, resetDrafts, { immediate: true })
watch(
  () => JSON.stringify(drafts.value) !== storedConditions.value,
  (isChanged) => (hasUnsavedChanges.value = isChanged),
  { immediate: true },
)
onUnmounted(() => (hasUnsavedChanges.value = false))
</script>

<template>
  <form class="conditionEditor" @submit.prevent="emit('apply', drafts)">
    <h3>{{ texts.conditions.title }}</h3>
    <p class="hint">{{ texts.conditions.hint }}</p>
    <ul>
      <li v-for="(draft, index) in drafts" :key="draft.id">
        <CityPicker
          v-if="draft.values"
          v-model="draft.values"
          :label="readSentence(draft).before"
          :is-locked="activeTask !== null"
        />
        <label v-else>
          {{ readSentence(draft).before }}
          <input
            v-if="draft.days !== undefined"
            v-model="draft.days"
            type="number"
            required
            :min="minDays"
            :max="maxDays"
            :readonly="activeTask !== null"
          />
          <input
            v-else
            v-model="draft.value"
            type="number"
            required
            min="0"
            :step="draft.field === 'purchaseCount' ? 1 : 'any'"
            :readonly="activeTask !== null"
          />
          {{ readSentence(draft).after }}
        </label>
        <button
          type="button"
          :disabled="isLastCondition || activeTask !== null"
          :aria-label="texts.conditions.removeCondition(describeCondition(draft))"
          @click="drafts.splice(index, 1)"
        >
          {{ texts.conditions.remove }}
        </button>
      </li>
    </ul>
    <p v-if="isLastCondition" class="hint">{{ texts.conditions.lastCondition }}</p>
    <div v-if="hasUnsavedChanges" class="buttonRow">
      <button type="submit" class="primaryButton" :disabled="activeTask !== null">
        {{ activeTask === 'conditions' ? texts.conditions.applying : texts.conditions.apply }}
      </button>
      <button type="button" :disabled="activeTask !== null" @click="resetDrafts">
        {{ texts.conditions.reset }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.conditionEditor {
  display: grid;
  gap: 0.5rem;
  padding-top: 1rem;
  border-top: 1px solid var(--borderColor);
}

ul {
  padding: 0;
  list-style: none;
}

li {
  display: flex;
  gap: 0.75rem;
  align-items: center;
  justify-content: space-between;
  padding: 0.375rem 0;
}

label {
  flex: 1;
  min-width: 0;
}

input[type='number'] {
  width: 6rem;
  margin: 0 0.25rem;
}
</style>
