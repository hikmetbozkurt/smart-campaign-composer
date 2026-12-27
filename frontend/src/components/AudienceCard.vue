<script setup lang="ts">
import type { DraftTask } from '../composables/useCampaignDraft'
import { channels, type Audience, type Condition, type Segment } from '../services/campaignTypes'
import { formatCount, formatDateTime } from '../texts/format'
import { texts } from '../texts/tr'
import ConditionEditor from './ConditionEditor.vue'

defineProps<{
  segment: Segment | null
  audience: Audience | null
  activeTask: DraftTask | null
}>()
defineEmits<{ refresh: []; changeConditions: [conditions: Condition[]] }>()
const hasUnsavedChanges = defineModel<boolean>('hasUnsavedChanges', { required: true })
</script>

<template>
  <section
    class="audienceCard"
    aria-labelledby="audienceTitle"
    :aria-busy="activeTask === 'segment'"
  >
    <h2 id="audienceTitle">{{ texts.audience.title }}</h2>

    <p v-if="activeTask === 'segment'" role="status">{{ texts.audience.generating }}</p>
    <p v-else-if="!segment" class="hint">{{ texts.audience.empty }}</p>

    <template v-else>
      <div v-if="segment.clarificationQuestion" class="notice">
        <h3>{{ texts.audience.clarificationTitle }}</h3>
        <p class="question">{{ segment.clarificationQuestion }}</p>
        <p>{{ texts.audience.clarificationHint }}</p>
      </div>

      <div v-if="segment.outcome === 'allUsers'" class="notice allUsers">
        <h3>{{ texts.audience.allUsersTitle }}</h3>
        <p>{{ texts.audience.allUsersHint }}</p>
      </div>

      <p v-if="segment.description" class="ruleDescription">{{ segment.description }}</p>

      <div v-if="segment.unsupportedRequests.length" class="notice">
        <h3>{{ texts.audience.unsupportedTitle }}</h3>
        <ul>
          <li v-for="request in segment.unsupportedRequests" :key="request">{{ request }}</li>
        </ul>
      </div>

      <template v-if="audience">
        <p class="matched">
          <strong>{{ formatCount(audience.matched) }}</strong> {{ texts.audience.matched }}
        </p>
        <dl class="channelCounts">
          <div v-for="channel in channels" :key="channel" :data-channel="channel">
            <dt>{{ texts.audience.reachable[channel] }}</dt>
            <dd>{{ formatCount(audience[channel]) }}</dd>
          </div>
        </dl>
        <p v-if="audience.matched === 0" class="notice">{{ texts.audience.nobodyMatches }}</p>
        <div class="buttonRow">
          <button type="button" :disabled="activeTask !== null" @click="$emit('refresh')">
            {{ activeTask === 'audience' ? texts.audience.refreshing : texts.audience.refresh }}
          </button>
          <p class="hint">
            {{ texts.audience.calculatedAt(formatDateTime(audience.calculatedAt)) }}
          </p>
        </div>
      </template>
    </template>

    <!-- Stays mounted while a new rule is generated: a failure keeps the unsaved values. -->
    <ConditionEditor
      v-if="segment?.conditions.length"
      v-show="activeTask !== 'segment'"
      v-model:has-unsaved-changes="hasUnsavedChanges"
      :conditions="segment.conditions"
      :active-task="activeTask"
      @apply="$emit('changeConditions', $event)"
    />
  </section>
</template>

<style scoped>
.audienceCard {
  display: grid;
  gap: 1rem;
}

.ruleDescription,
.question {
  font-family: var(--wordsFont);
  font-size: 1.1875rem;
}

.allUsers {
  border: 2px solid var(--warningColor);
}

.matched strong {
  font-size: 2rem;
  font-variant-numeric: tabular-nums;
  line-height: 1;
}
</style>
