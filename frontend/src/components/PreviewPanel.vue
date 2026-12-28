<script setup lang="ts">
import { computed, ref } from 'vue'

import type { PreviewStatus } from '../composables/usePreviews'
import type { Channel, ContentTexts, Preview } from '../services/campaignTypes'
import { personalizePreview } from '../services/liveTexts'
import { texts } from '../texts/tr'

const props = defineProps<{
  previews: Preview[]
  previewStatus: PreviewStatus
  channels: Channel[]
  shownChannels: readonly Channel[]
  /** The texts being written. Without them the previews show their own, frozen at the approval. */
  draftTexts?: ContentTexts
  isDraftComplete: boolean
  isBusy: boolean
}>()
defineEmits<{ retry: []; reload: [] }>()

const selectedUserId = ref<number>()
// The selected person can leave the audience.
const selectedPreview = computed(() => {
  const { previews, draftTexts } = props
  const preview = previews.find(({ userId }) => userId === selectedUserId.value) ?? previews[0]
  return preview && draftTexts ? personalizePreview(preview, draftTexts) : preview
})

function explainMissing(channel: Channel) {
  return props.channels.includes(channel)
    ? texts.previews.noConsent[channel]
    : texts.previews.channelClosed[channel]
}
</script>

<template>
  <section class="previewPanel" aria-labelledby="previewTitle">
    <div class="titleRow">
      <h3 id="previewTitle">{{ texts.previews.title }}</h3>
      <select
        v-if="selectedPreview"
        :aria-label="texts.previews.recipients"
        :value="selectedPreview.userId"
        @change="selectedUserId = Number(($event.target as HTMLSelectElement).value)"
      >
        <option v-for="preview in previews" :key="preview.userId" :value="preview.userId">
          {{ preview.firstName }} {{ preview.lastName }}, {{ preview.city }}
        </option>
      </select>
    </div>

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
      <template v-if="shownChannels.includes('sms')">
        <p v-if="selectedPreview.sms" class="smsBubble">{{ selectedPreview.sms.body }}</p>
        <p v-else class="hint">{{ explainMissing('sms') }}</p>
      </template>
      <template v-if="shownChannels.includes('email')">
        <article v-if="selectedPreview.email" class="emailSheet">
          <h4>{{ selectedPreview.email.subject }}</h4>
          <p>{{ selectedPreview.email.body }}</p>
        </article>
        <p v-else class="hint">{{ explainMissing('email') }}</p>
      </template>
    </template>
    <p v-else-if="previewStatus === 'loading'" role="status">{{ texts.previews.loading }}</p>
    <p v-else class="hint">{{ texts.previews.nobodyReachable }}</p>
  </section>
</template>

<style scoped>
.previewPanel {
  display: grid;
  gap: 1rem;
  min-width: 0;
}

.titleRow {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1.75rem;
  align-items: center;
}

.smsBubble,
.emailSheet {
  max-width: 40rem;
  padding: 1.125rem 1.5rem;
  background: var(--bubbleColor);
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.smsBubble {
  border-radius: 1.125rem 1.125rem 1.125rem 2px;
  font-size: 1.1875rem;
}

.emailSheet {
  border-radius: 2px;
  white-space: normal;
}

.emailSheet h4 {
  margin: 0 0 0.75rem;
  padding-bottom: 0.75rem;
  border-bottom: 1px solid var(--ruleColor);
  font-size: 1.25rem;
  line-height: 1.3;
}

.emailSheet p {
  white-space: pre-wrap;
}
</style>
