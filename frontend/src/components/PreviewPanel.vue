<script setup lang="ts">
import { computed, ref } from 'vue'

import type { PreviewStatus } from '../composables/usePreviews'
import type { Channel, Preview } from '../services/campaignTypes'
import { texts } from '../texts/tr'

const props = defineProps<{
  previews: Preview[]
  previewStatus: PreviewStatus
  channels: Channel[]
  isDraftComplete: boolean
  isBusy: boolean
}>()
defineEmits<{ retry: []; reload: [] }>()

const selectedUserId = ref<number | null>(null)
// The selected person can leave the audience.
const selectedPreview = computed(
  () => props.previews.find(({ userId }) => userId === selectedUserId.value) ?? props.previews[0],
)

function explainMissing(channel: Channel) {
  return props.channels.includes(channel)
    ? texts.previews.noConsent[channel]
    : texts.previews.channelClosed[channel]
}
</script>

<template>
  <section class="previewPanel" aria-labelledby="previewTitle">
    <h2 id="previewTitle">{{ texts.previews.title }}</h2>

    <div v-if="previewStatus === 'failed'" role="alert" class="notice">
      <p>{{ texts.previews.failed }}</p>
      <div>
        <button type="button" @click="$emit('retry')">{{ texts.failure.retry }}</button>
      </div>
    </div>
    <div v-else-if="previewStatus === 'outdated'" role="alert" class="notice">
      <p>{{ texts.previews.outdated }}</p>
      <p class="hint">{{ texts.failure.conflictHint }}</p>
      <div>
        <button type="button" :disabled="isBusy" @click="$emit('reload')">
          {{ texts.failure.loadCurrent }}
        </button>
      </div>
    </div>
    <p v-else-if="!isDraftComplete" class="hint">{{ texts.previews.empty }}</p>
    <template v-else-if="selectedPreview">
      <p class="hint">{{ texts.previews.hint }}</p>
      <div class="buttonRow" role="group" :aria-label="texts.previews.recipients">
        <button
          v-for="preview in previews"
          :key="preview.userId"
          type="button"
          :aria-pressed="preview === selectedPreview"
          @click="selectedUserId = preview.userId"
        >
          {{ preview.firstName }} {{ preview.lastName }}, {{ preview.city }}
        </button>
      </div>
      <div class="messages">
        <p v-if="selectedPreview.sms" class="smsBubble">{{ selectedPreview.sms.body }}</p>
        <p v-else class="hint">{{ explainMissing('sms') }}</p>
        <article v-if="selectedPreview.email" class="emailSheet">
          <h3>{{ selectedPreview.email.subject }}</h3>
          <p>{{ selectedPreview.email.body }}</p>
        </article>
        <p v-else class="hint">{{ explainMissing('email') }}</p>
      </div>
    </template>
    <p v-else-if="previewStatus === 'loading'" role="status">{{ texts.previews.loading }}</p>
    <p v-else class="hint">{{ texts.previews.nobodyReachable }}</p>
  </section>
</template>

<style scoped>
.previewPanel {
  display: grid;
  gap: 1rem;
}

button[aria-pressed='true'] {
  border-color: var(--actionColor);
  background: var(--actionColor);
  color: var(--onActionColor);
}

.messages {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 16rem), 1fr));
  gap: 1.5rem;
  align-items: start;
}

.smsBubble,
.emailSheet p {
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.smsBubble {
  padding: 0.75rem 1rem;
  border-radius: 1.125rem 1.125rem 1.125rem 0.25rem;
  background: var(--smsTintColor);
}

.emailSheet {
  border: 1px solid var(--borderColor);
  background: var(--surfaceColor);
}

.emailSheet h3 {
  padding: 0.75rem 1rem;
  background: var(--emailTintColor);
  overflow-wrap: anywhere;
}

.emailSheet p {
  padding: 1rem;
}
</style>
