<script setup lang="ts">
import { computed, ref, watch, watchEffect } from 'vue'

import { exampleBriefs, texts } from '../texts/tr'

const props = defineProps<{ storedBrief: string; hasSegment: boolean; isBusy: boolean }>()
const emit = defineEmits<{ generate: [brief: string] }>()
const hasUnsavedChanges = defineModel<boolean>('hasUnsavedChanges', { required: true })

const maxBriefCharacters = 1000

const brief = ref(props.storedBrief)
watch(
  () => props.storedBrief,
  (storedBrief) => (brief.value = storedBrief),
)

// The backend counts characters, not UTF-16 units: an emoji is one.
const characterCount = computed(() => [...brief.value.trim()].length)
const isTooLong = computed(() => characterCount.value > maxBriefCharacters)
const isUsable = computed(() => characterCount.value > 0 && !isTooLong.value)

watchEffect(() => (hasUnsavedChanges.value = brief.value.trim() !== props.storedBrief))

function submitBrief() {
  if (isUsable.value && !props.isBusy) emit('generate', brief.value)
}
</script>

<template>
  <form class="briefForm" @submit.prevent="submitBrief">
    <h2>
      <label for="brief">{{ texts.brief.label }}</label>
    </h2>
    <textarea
      id="brief"
      v-model="brief"
      rows="5"
      :placeholder="texts.brief.placeholder"
      :readonly="isBusy"
      :aria-invalid="isTooLong"
      aria-describedby="briefCount"
    />
    <p id="briefCount" class="hint" :class="{ isTooLong }">
      {{ texts.brief.countCharacters(characterCount, maxBriefCharacters) }}
    </p>

    <div v-if="!storedBrief" class="examples">
      <h3>{{ texts.brief.examplesTitle }}</h3>
      <div class="buttonRow">
        <button
          v-for="example in exampleBriefs"
          :key="example.name"
          type="button"
          :disabled="isBusy"
          @click="brief = example.brief"
        >
          {{ example.name }}
        </button>
      </div>
    </div>

    <div class="buttonRow">
      <button type="submit" class="primaryButton" :disabled="isBusy || !isUsable">
        {{ hasSegment ? texts.brief.regenerate : texts.brief.generate }}
      </button>
      <button
        v-if="storedBrief && hasUnsavedChanges"
        type="button"
        class="resetBrief"
        :disabled="isBusy"
        @click="brief = storedBrief"
      >
        {{ texts.brief.reset }}
      </button>
      <p v-if="hasSegment" class="hint">{{ texts.brief.regenerateHint }}</p>
    </div>
  </form>
</template>

<style scoped>
.briefForm {
  display: grid;
  gap: 0.75rem;
}

textarea {
  min-height: 8rem;
  padding: 1rem;
  font-family: var(--wordsFont);
  font-size: 1.1875rem;
}

.examples {
  display: grid;
  gap: 0.5rem;
  margin-bottom: 0.5rem;
}

.isTooLong {
  color: var(--dangerColor);
  font-weight: 600;
}
</style>
