<script setup lang="ts">
import type { DraftTask } from '../composables/useCampaignDraft'
import { everyoneId, unsupportedId } from '../services/briefInterpretation'
import type { Audience, Channel, Condition, Segment } from '../services/campaignTypes'
import { formatCount, formatDateTime } from '../texts/format'
import { texts } from '../texts/tr'
import ChannelChoice from './ChannelChoice.vue'
import ConditionEditor from './ConditionEditor.vue'

defineProps<{
  segment: Segment | null
  audience: Audience | null
  channels: Channel[]
  activeTask: DraftTask | null
  highlightedId?: string | null
}>()
defineEmits<{
  refresh: []
  changeConditions: [conditions: Condition[]]
  changeChannels: [channels: Channel[]]
}>()
const hasUnsavedChanges = defineModel<boolean>('hasUnsavedChanges', { required: true })
</script>

<template>
  <section
    class="audienceCard"
    :aria-label="texts.audience.title"
    :aria-busy="activeTask === 'segment'"
  >
    <h2 class="sectionLabel"><span aria-hidden="true">02</span> {{ texts.audience.title }}</h2>

    <p v-if="activeTask === 'segment'" role="status">{{ texts.audience.generating }}</p>
    <p v-else-if="!segment" class="hint">{{ texts.audience.empty }}</p>

    <template v-else>
      <p v-if="audience" class="matched">
        <strong class="bigNumber">{{ formatCount(audience.matched) }}</strong>
        {{ texts.audience.matched }}
      </p>
      <p v-if="audience?.matched === 0" class="notice">{{ texts.audience.nobodyMatches }}</p>

      <div v-if="segment.clarificationQuestion" class="notice">
        <h3>{{ texts.audience.clarificationTitle }}</h3>
        <p class="question">{{ segment.clarificationQuestion }}</p>
        <p>{{ texts.audience.clarificationHint }}</p>
      </div>

      <div
        v-if="segment.outcome === 'allUsers'"
        :id="everyoneId"
        class="notice allUsers"
        :class="{ isHighlighted: highlightedId === everyoneId }"
      >
        <h3>{{ texts.audience.allUsersTitle }}</h3>
        <p>{{ texts.audience.allUsersHint }}</p>
      </div>
    </template>

    <!-- Stays mounted while a new rule is generated: a failure keeps the unsaved values. -->
    <ConditionEditor
      v-if="segment?.conditions.length"
      v-show="activeTask !== 'segment'"
      v-model:has-unsaved-changes="hasUnsavedChanges"
      :conditions="segment.conditions"
      :active-task="activeTask"
      :highlighted-id="highlightedId"
      @apply="$emit('changeConditions', $event)"
    />

    <template v-if="segment && activeTask !== 'segment'">
      <div
        v-if="segment.unsupportedRequests.length"
        :id="unsupportedId"
        class="notice"
        :class="{ isHighlighted: highlightedId === unsupportedId }"
      >
        <h3>{{ texts.audience.unsupportedTitle }}</h3>
        <ul>
          <li v-for="request in segment.unsupportedRequests" :key="request">{{ request }}</li>
        </ul>
      </div>

      <template v-if="audience">
        <div class="buttonRow">
          <p class="hint">
            {{ texts.audience.calculatedAt(formatDateTime(audience.calculatedAt)) }}
          </p>
          <button
            type="button"
            class="plainButton refreshAudience"
            :disabled="activeTask !== null"
            @click="$emit('refresh')"
          >
            {{ activeTask === 'audience' ? texts.audience.refreshing : texts.audience.refresh }}
          </button>
        </div>
        <ChannelChoice
          :audience="audience"
          :channels="channels"
          :is-busy="activeTask !== null"
          @change-channels="$emit('changeChannels', $event)"
        />
      </template>
    </template>
  </section>
</template>

<style scoped>
.audienceCard {
  display: grid;
  gap: 1.25rem;
  align-content: start;
  min-width: 0;
}

.question {
  font-family: var(--serifFont);
  font-size: 1.375rem;
  line-height: 1.35;
}

.notice {
  scroll-margin-top: 14rem;
}

.isHighlighted {
  background: var(--tintColor);
}

.matched {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 0.875rem;
  align-items: baseline;
  font-size: 1.4375rem;
  font-weight: 700;
}

.refreshAudience {
  font-size: 0.9375rem;
  text-decoration: underline;
  text-underline-offset: 4px;
}
</style>
