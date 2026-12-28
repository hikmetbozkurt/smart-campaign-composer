<script setup lang="ts">
import { computed, ref, watch, watchEffect } from 'vue'

import type { Segment } from '../services/campaignTypes'
import { exampleBriefs, texts } from '../texts/tr'
import AppIcon from './AppIcon.vue'
import InterpretedBrief from './InterpretedBrief.vue'

const props = defineProps<{ storedBrief: string; segment: Segment | null; isBusy: boolean }>()
const emit = defineEmits<{ generate: [brief: string] }>()
const hasUnsavedChanges = defineModel<boolean>('hasUnsavedChanges', { required: true })
const highlightedId = defineModel<string | null>('highlightedId')

const maxBriefCharacters = 1000

const brief = ref(props.storedBrief)
const isEditing = ref(false)

// The backend counts characters, not UTF-16 units: an emoji is one.
const characterCount = computed(() => [...brief.value.trim()].length)
const isTooLong = computed(() => characterCount.value > maxBriefCharacters)
const isUsable = computed(() => characterCount.value > 0 && !isTooLong.value)
/** Without an audience the brief itself is the next step. */
const needsBrief = computed(
  () => !props.isBusy && (!props.segment || props.segment.outcome === 'needsClarification'),
)
const isFormShown = computed(
  () => !props.storedBrief || isEditing.value || hasUnsavedChanges.value || needsBrief.value,
)

function resetBrief() {
  brief.value = props.storedBrief
  isEditing.value = false
}

function submitBrief() {
  if (!isUsable.value || props.isBusy) return
  // An unsaved brief stays in the form until it is stored.
  isEditing.value = false
  emit('generate', brief.value)
}

watch(() => props.storedBrief, resetBrief)
watchEffect(() => (hasUnsavedChanges.value = brief.value.trim() !== props.storedBrief))
</script>

<template>
  <section v-if="!isFormShown" class="briefReading" :aria-label="texts.brief.title">
    <h2 class="sectionLabel"><span aria-hidden="true">01</span> {{ texts.brief.title }}</h2>
    <InterpretedBrief
      v-model:highlighted-id="highlightedId"
      :brief="storedBrief"
      :segment="segment"
      has-targets
    />
    <button
      type="button"
      class="plainButton iconButton editBrief"
      :aria-label="texts.brief.edit"
      :disabled="isBusy"
      @click="isEditing = true"
    >
      <AppIcon name="pen" />
    </button>
  </section>

  <form v-else class="briefForm" :class="{ isStart: !storedBrief }" @submit.prevent="submitBrief">
    <h1 v-if="!storedBrief">
      <label for="brief">{{ texts.brief.label }}</label>
    </h1>
    <h2 v-else class="sectionLabel">
      <span aria-hidden="true">01</span> <label for="brief">{{ texts.brief.title }}</label>
    </h2>
    <div class="fields">
      <textarea
        id="brief"
        v-model="brief"
        rows="3"
        :placeholder="texts.brief.placeholder"
        :readonly="isBusy"
        :aria-invalid="isTooLong"
        aria-describedby="briefCount"
      />
      <div class="submitRow">
        <p v-if="!storedBrief" class="hint explanation">{{ texts.brief.explanation }}</p>
        <p v-else-if="segment" class="hint">{{ texts.brief.regenerateHint }}</p>
        <div class="buttonRow">
          <span id="briefCount" class="hint" :class="{ isTooLong }">
            {{ texts.brief.countCharacters(characterCount, maxBriefCharacters) }}
          </span>
          <button
            v-if="storedBrief && (isEditing || hasUnsavedChanges)"
            type="button"
            class="plainButton resetBrief"
            :disabled="isBusy"
            @click="resetBrief"
          >
            {{ texts.brief.reset }}
          </button>
          <button type="submit" class="primaryButton" :disabled="isBusy || !isUsable">
            {{ segment ? texts.brief.regenerate : texts.brief.generate }}
            <AppIcon name="arrow" />
          </button>
        </div>
      </div>
      <div v-if="!storedBrief" class="examples">
        <h2>{{ texts.brief.examplesTitle }}</h2>
        <button
          v-for="example in exampleBriefs"
          :key="example.name"
          type="button"
          :aria-pressed="brief === example.brief"
          :disabled="isBusy"
          @click="brief = example.brief"
        >
          {{ example.name }}
        </button>
      </div>
    </div>
  </form>
</template>

<style scoped>
.briefReading,
.briefForm {
  display: grid;
  grid-template-columns: 8rem minmax(0, 1fr) auto;
  gap: 0.5rem 2rem;
  padding: 1.625rem var(--pagePadding) 2.125rem;
  border-bottom: 1px solid var(--ruleColor);
}

/* The first line of the brief stands next to its label. */
.interpretedBrief {
  margin-top: -1.25rem;
}

.editBrief {
  margin-top: -0.625rem;
}

.briefForm {
  grid-template-columns: 8rem minmax(0, 1fr);
}

.briefForm.isStart {
  grid-template-columns: minmax(0, 1fr);
  gap: 1.875rem;
  padding-block: clamp(2rem, 5vw, 4.5rem) 2.75rem;
}

.fields {
  display: grid;
  gap: 1rem;
}

.isStart .fields {
  gap: 1.5rem;
}

textarea {
  padding: 0 0 1rem;
  border: 0;
  border-bottom: 3px solid var(--accentColor);
  border-radius: 0;
  background: transparent;
  font-family: var(--serifFont);
  font-size: clamp(1.5rem, 2.4vw, 2.5rem);
  letter-spacing: -0.012em;
  line-height: 1.45;
}

.isStart textarea {
  min-height: 13rem;
  font-size: clamp(1.625rem, 3vw, 2.6875rem);
}

.submitRow {
  display: flex;
  flex-wrap: wrap;
  gap: 1rem 2.5rem;
  align-items: center;
  justify-content: space-between;
}

.submitRow .buttonRow {
  gap: 0.75rem 1.5rem;
  margin-left: auto;
}

.explanation {
  max-width: 62ch;
}

.examples {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  align-items: center;
}

.examples h2 {
  margin-right: 0.25rem;
  font-size: 1rem;
  font-weight: 700;
  letter-spacing: 0;
}

.examples button {
  border-color: transparent;
  background: color-mix(in srgb, var(--accentColor) 12%, transparent);
}

.examples button:hover:enabled {
  background: color-mix(in srgb, var(--accentColor) 22%, transparent);
  color: inherit;
}

.examples button[aria-pressed='true'] {
  border-color: var(--accentColor);
}

.isTooLong {
  color: var(--dangerColor);
  font-weight: 700;
}

@media (max-width: 40rem) {
  .briefReading {
    grid-template-columns: minmax(0, 1fr) auto;
  }

  .interpretedBrief {
    grid-row: 2;
    grid-column: 1 / -1;
  }

  .briefForm {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
