<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import type { DraftTask, WritingContent } from '../composables/useCampaignDraft'
import {
  channels as allChannels,
  createEmptyTexts,
  type Channel,
  type ContentField,
  type ContentTexts,
  type LimitReport,
} from '../services/campaignTypes'
import { texts } from '../texts/tr'
import LimitNote from './LimitNote.vue'

const props = defineProps<{
  content: ContentTexts | null
  writingContent: WritingContent | null
  channels: Channel[]
  limitReport: LimitReport | null
  hasAudience: boolean
  activeTask: DraftTask | null
}>()
const emit = defineEmits<{
  save: [contentTexts: ContentTexts]
  regenerate: []
  changeChannels: [channels: Channel[]]
}>()
const hasUnsavedChanges = defineModel<boolean>('hasUnsavedChanges', { required: true })

const channelFields: Record<Channel, ContentField[]> = {
  sms: ['smsBody'],
  email: ['emailSubject', 'emailBody'],
}
const fieldRows: Record<ContentField, number> = { smsBody: 3, emailSubject: 1, emailBody: 8 }

const editedTexts = ref(createEmptyTexts())
const storedTexts = computed(() => JSON.stringify(props.content ?? createEmptyTexts()))
const shownTexts = computed(() => props.writingContent?.texts ?? editedTexts.value)
const isBusy = computed(() => props.activeTask !== null)

const progressText = computed(() => {
  if (!props.writingContent) return ''
  const { attempt } = props.writingContent
  return attempt > 1 ? texts.content.rewriting(attempt) : texts.content.writing
})

function resetTexts() {
  editedTexts.value = JSON.parse(storedTexts.value)
}

function findLimitCheck(field: ContentField) {
  if (field === 'smsBody') return props.limitReport?.sms
  if (field === 'emailSubject') return props.limitReport?.emailSubject
}

function toggleChannel(toggled: Channel) {
  emit(
    'changeChannels',
    allChannels.filter((channel) => props.channels.includes(channel) !== (channel === toggled)),
  )
}

// Compares the texts, not the object: other changes of the campaign keep the unsaved texts.
watch(storedTexts, resetTexts, { immediate: true })
watch(
  () =>
    (Object.keys(editedTexts.value) as ContentField[]).some(
      (field) => editedTexts.value[field] !== (props.content?.[field] ?? ''),
    ),
  (isChanged) => (hasUnsavedChanges.value = isChanged),
  { immediate: true },
)
</script>

<template>
  <form
    class="messageEditor"
    :aria-busy="writingContent !== null"
    @submit.prevent="emit('save', editedTexts)"
  >
    <div class="titleRow">
      <h2>{{ texts.content.title }}</h2>
      <button v-if="hasAudience" type="button" :disabled="isBusy" @click="emit('regenerate')">
        {{ content ? texts.content.regenerate : texts.content.generate }}
      </button>
    </div>

    <p v-if="!hasAudience" class="hint">{{ texts.content.waiting }}</p>
    <template v-else>
      <p role="status" class="progress">{{ progressText }}</p>
      <fieldset
        v-for="channel in allChannels"
        :key="channel"
        :data-channel="channel"
        :class="{ isClosed: !channels.includes(channel) }"
      >
        <legend>
          <label>
            <input
              type="checkbox"
              :checked="channels.includes(channel)"
              :disabled="isBusy || (channels.length === 1 && channels.includes(channel))"
              @click.prevent="toggleChannel(channel)"
            />
            {{ texts.content.channelNames[channel] }}
          </label>
        </legend>
        <p v-if="!channels.includes(channel)" class="hint">{{ texts.content.channelClosed }}</p>
        <p v-else-if="channels.length === 1" class="hint">{{ texts.content.lastChannel }}</p>
        <div v-for="field in channelFields[channel]" :key="field" class="field">
          <label :for="field">{{ texts.content.fields[field] }}</label>
          <textarea
            :id="field"
            :value="shownTexts[field]"
            :rows="fieldRows[field]"
            :style="{ minHeight: `calc(${fieldRows[field]}lh + 1.125rem)` }"
            :readonly="isBusy"
            required
            @input="editedTexts[field] = ($event.target as HTMLTextAreaElement).value"
          />
          <LimitNote v-if="!writingContent" :limit-check="findLimitCheck(field)" />
        </div>
      </fieldset>

      <p class="hint">{{ texts.content.variablesHint }}</p>
      <div v-if="hasUnsavedChanges && !writingContent" class="buttonRow">
        <button type="submit" class="primaryButton" :disabled="isBusy">
          {{ activeTask === 'contentEdit' ? texts.content.saving : texts.content.save }}
        </button>
        <button type="button" :disabled="isBusy" @click="resetTexts">
          {{ texts.content.reset }}
        </button>
        <p class="hint">{{ texts.content.unsaved }}</p>
      </div>
    </template>
  </form>
</template>

<style scoped>
.messageEditor {
  display: grid;
  gap: 1rem;
}

.titleRow {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
  justify-content: space-between;
}

.progress:empty {
  display: none;
}

fieldset {
  --channelColor: var(--smsColor);

  display: grid;
  gap: 0.75rem;
  min-width: 0;
  margin: 0;
  padding: 0.75rem 1rem 1rem;
  border: 1px solid var(--borderColor);
  border-top: 4px solid var(--channelColor);
  background: var(--surfaceColor);
}

fieldset[data-channel='email'] {
  --channelColor: var(--emailColor);
}

fieldset.isClosed {
  --channelColor: var(--borderColor);
}

legend {
  /* A floated legend stays inside the frame instead of cutting its top line. */
  float: left;
  padding: 0;
  color: var(--channelColor);
  font-weight: 700;
}

.isClosed legend {
  color: var(--mutedColor);
}

legend label {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  min-height: 2rem;
  cursor: pointer;
}

legend input {
  width: 1.125rem;
  height: 1.125rem;
  accent-color: var(--channelColor);
}

.field {
  display: grid;
  gap: 0.25rem;
}

.field label {
  font-size: 0.875rem;
  font-weight: 600;
}
</style>
