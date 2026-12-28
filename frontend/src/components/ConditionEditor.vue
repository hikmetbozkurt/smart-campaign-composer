<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'

import type { DraftTask } from '../composables/useCampaignDraft'
import { buildConditionId, buildSubsequentId } from '../services/briefInterpretation'
import type { Condition } from '../services/campaignTypes'
import {
  describeCondition,
  describeSubsequent,
  nameCondition,
  readValueWords,
} from '../services/conditionTexts'
import { texts } from '../texts/tr'
import AppIcon from './AppIcon.vue'
import CityPicker from './CityPicker.vue'

const props = defineProps<{
  conditions: Condition[]
  activeTask: DraftTask | null
  highlightedId?: string | null
}>()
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
    <ul>
      <template v-for="(draft, index) in drafts" :key="draft.id">
        <li
          :id="buildConditionId(draft.id)"
          :class="{ isHighlighted: highlightedId === buildConditionId(draft.id) }"
        >
          <strong>{{ nameCondition(draft) }}</strong>
          <CityPicker
            v-if="draft.values"
            v-model="draft.values"
            :label="nameCondition(draft)"
            :is-locked="activeTask !== null"
          />
          <label v-else class="value">
            <span class="screenReaderOnly">{{ nameCondition(draft) }}</span>
            {{ readValueWords(draft).before }}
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
              class="wideInput"
              required
              min="0"
              :step="draft.field === 'purchaseCount' ? 1 : 'any'"
              :readonly="activeTask !== null"
            />
            {{ readValueWords(draft).after }}
          </label>
          <button
            type="button"
            class="plainButton iconButton removeCondition"
            :disabled="isLastCondition || activeTask !== null"
            :title="isLastCondition ? texts.conditions.lastCondition : undefined"
            :aria-label="texts.conditions.removeCondition(describeCondition(draft))"
            @click="drafts.splice(index, 1)"
          >
            <AppIcon name="remove" />
          </button>
        </li>
        <li
          v-if="describeSubsequent(draft)"
          :id="buildSubsequentId(draft.id)"
          class="subsequent"
          :class="{ isHighlighted: highlightedId === buildSubsequentId(draft.id) }"
        >
          <strong>{{ describeSubsequent(draft)?.name }}</strong>
          <span class="value">{{ describeSubsequent(draft)?.value }}</span>
        </li>
      </template>
    </ul>
    <p class="hint">{{ texts.conditions.hint }}</p>
    <div v-if="hasUnsavedChanges" class="buttonRow">
      <button type="submit" class="primaryButton" :disabled="activeTask !== null">
        {{ activeTask === 'conditions' ? texts.conditions.applying : texts.conditions.apply }}
      </button>
      <button
        type="button"
        class="plainButton"
        :disabled="activeTask !== null"
        @click="resetDrafts"
      >
        {{ texts.conditions.reset }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.conditionEditor {
  display: grid;
  gap: 0.75rem;
}

ul {
  padding: 0;
  list-style: none;
}

/* A tree: every condition is a branch of the same audience. */
li {
  position: relative;
  display: flex;
  gap: 0.75rem;
  align-items: center;
  min-height: 3.625rem;
  margin-left: 3.625rem;
  padding-left: 0.5rem;
  border-bottom: 1px solid var(--lineColor);
  scroll-margin-top: 14rem;
}

li:last-child {
  border-bottom: 0;
}

li::before,
li::after {
  position: absolute;
  left: -2.5rem;
  content: '';
}

li::before {
  top: 0;
  /* Over the line between two rows too. */
  height: calc(100% + 1px);
  border-left: 1px solid var(--ruleColor);
}

li:last-child::before {
  height: 50%;
}

li::after {
  top: 50%;
  width: 2rem;
  border-top: 1px solid var(--ruleColor);
}

li.isHighlighted {
  background: var(--tintColor);
}

strong {
  flex: 0 1 9rem;
}

.value {
  flex: 1;
  min-width: 0;
}

input[type='number'] {
  width: 3.25rem;
  height: 2.125rem;
  padding: 0;
  border: 0;
  border-bottom: 1px solid var(--ruleColor);
  border-radius: 0;
  background: transparent;
  text-align: center;
}

input.wideInput {
  width: 6rem;
}

.removeCondition {
  color: var(--mutedColor);
}
</style>
