<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue'

import type { DraftTask, WritingContent } from '../composables/useCampaignDraft'
import { messagesId } from '../services/briefInterpretation'
import {
  channels as allChannels,
  createEmptyTexts,
  type Audience,
  type Channel,
  type ContentField,
  type ContentTexts,
  type LimitReport,
} from '../services/campaignTypes'
import { checkEmailBody, checkLimits } from '../services/liveTexts'
import { texts } from '../texts/tr'
import AppIcon from './AppIcon.vue'
import LimitNote from './LimitNote.vue'
import VariableField from './VariableField.vue'

const props = defineProps<{
  /** The save buttons are outside the form and name it by this id. */
  formId: string
  content: ContentTexts | null
  writingContent: WritingContent | null
  channels: Channel[]
  limitReport: LimitReport | null
  audience: Audience | null
  activeTask: DraftTask | null
  isHighlighted?: boolean
}>()
const emit = defineEmits<{ save: [contentTexts: ContentTexts]; regenerate: [] }>()
const hasUnsavedChanges = defineModel<boolean>('hasUnsavedChanges', { required: true })
const shownChannel = defineModel<Channel>('shownChannel', { required: true })

/** The texts on the screen, stored or not. The preview shows them too. */
const editedTexts = defineModel<ContentTexts>('editedTexts', { default: createEmptyTexts })

const channelFields: Record<Channel, ContentField[]> = {
  sms: ['smsBody'],
  email: ['emailSubject', 'emailBody'],
}
const fieldRows: Record<ContentField, number> = { smsBody: 3, emailSubject: 1, emailBody: 6 }
const contentFields = Object.keys(fieldRows) as ContentField[]

const form = useTemplateRef('form')
const variableFields = useTemplateRef('variableFields')
const focusedField = ref<ContentField | null>(null)
const storedTexts = computed(() => JSON.stringify(props.content ?? createEmptyTexts()))
const shownTexts = computed(() => props.writingContent?.texts ?? editedTexts.value)
const isBusy = computed(() => props.activeTask !== null)
const isChanged = computed(() =>
  contentFields.some((field) => editedTexts.value[field] !== (props.content?.[field] ?? '')),
)
/** The backend's own report as long as it is about the texts on the screen. */
const shownLimitReport = computed(() =>
  isChanged.value
    ? checkLimits(editedTexts.value, props.channels, props.audience)
    : props.limitReport,
)

const progressText = computed(() => {
  if (!props.writingContent) return ''
  const { attempt } = props.writingContent
  return attempt > 1 ? texts.content.rewriting(attempt) : texts.content.writing
})

function resetTexts() {
  editedTexts.value = JSON.parse(storedTexts.value)
}

function findLimitCheck(field: ContentField) {
  if (field === 'smsBody') return shownLimitReport.value?.sms
  if (field === 'emailSubject') return shownLimitReport.value?.emailSubject
  return checkEmailBody(editedTexts.value.emailBody)
}

function describeFlag(channel: Channel) {
  if (!props.channels.includes(channel)) return texts.content.closedFlag
  const isExceeded = channelFields[channel].some((field) => findLimitCheck(field)?.exceeding)
  return isExceeded ? texts.content.limitFlag : ''
}

function insertVariable(variable: string) {
  const fields = channelFields[shownChannel.value]
  // Without a cursor the last field, the body of the message, gets it.
  const target = fields.find((field) => field === focusedField.value) ?? fields.at(-1)
  // Vue does not keep these refs in the order of the page.
  variableFields.value?.find((field) => field?.fieldId === target)?.insertText(variable)
}

async function saveTexts() {
  const isEmpty = (field: ContentField) => !editedTexts.value[field].trim()
  const channelWithEmptyField = allChannels.find((channel) => channelFields[channel].some(isEmpty))
  if (!channelWithEmptyField) return emit('save', editedTexts.value)
  // The browser can only point at a field that is on the screen.
  shownChannel.value = channelWithEmptyField
  await nextTick()
  form.value?.reportValidity()
}

// Compares the texts, not the object: other changes of the campaign keep the unsaved texts.
watch(storedTexts, resetTexts, { immediate: true })
watch(isChanged, () => (hasUnsavedChanges.value = isChanged.value), { immediate: true })
</script>

<template>
  <form
    :id="formId"
    ref="form"
    class="messageEditor"
    :aria-busy="writingContent !== null"
    @submit.prevent="saveTexts"
    @reset.prevent="resetTexts"
  >
    <h2 :id="messagesId" class="sectionLabel" :class="{ isHighlighted }">
      <span aria-hidden="true">03</span> {{ texts.content.title }}
    </h2>

    <p v-if="!audience" class="hint">{{ texts.content.waiting }}</p>
    <template v-else>
      <div class="tabRow">
        <div role="group" class="tabs" :aria-label="texts.content.channelChoice">
          <button
            v-for="channel in allChannels"
            :key="channel"
            type="button"
            class="plainButton"
            :aria-pressed="channel === shownChannel"
            @click="shownChannel = channel"
          >
            <AppIcon :name="channel" />
            {{ texts.content.channelNames[channel] }}
            <span v-if="describeFlag(channel)" class="flag">{{ describeFlag(channel) }}</span>
          </button>
        </div>
        <button type="button" class="plainButton" :disabled="isBusy" @click="emit('regenerate')">
          <AppIcon name="repeat" />
          {{ content ? texts.content.regenerate : texts.content.generate }}
        </button>
      </div>

      <p role="status" class="progress">{{ progressText }}</p>
      <p v-if="!channels.includes(shownChannel)" class="hint">{{ texts.content.channelClosed }}</p>
      <div class="editorFrame">
        <VariableField
          v-for="field in channelFields[shownChannel]"
          :id="field"
          :key="field"
          ref="variableFields"
          :class="field"
          :model-value="shownTexts[field]"
          :label="texts.content.fields[field]"
          :rows="fieldRows[field]"
          :is-locked="isBusy"
          @update:model-value="editedTexts = { ...editedTexts, [field]: $event }"
          @focusin="focusedField = field"
        />
        <div class="variables">
          <span class="hint">{{ texts.content.addVariable }}</span>
          <button
            v-for="{ label, variable } in texts.content.variables"
            :key="variable"
            type="button"
            class="plainButton"
            :disabled="isBusy"
            @click="insertVariable(variable)"
          >
            {{ label }}
          </button>
        </div>
      </div>
      <template v-if="!writingContent">
        <LimitNote
          v-for="field in channelFields[shownChannel]"
          :key="field"
          :field="field"
          :limit-check="findLimitCheck(field)"
        />
      </template>
      <p v-if="hasUnsavedChanges && !writingContent" class="hint">{{ texts.content.unsaved }}</p>
    </template>
  </form>
</template>

<style scoped>
.messageEditor {
  display: grid;
  gap: 1rem;
  min-width: 0;
}

.sectionLabel {
  scroll-margin-top: 14rem;
}

.isHighlighted {
  background: var(--tintColor);
}

.tabRow {
  display: flex;
  flex-wrap: wrap;
  gap: 0 1.5rem;
  align-items: center;
  justify-content: space-between;
  margin-top: -1rem;
  border-bottom: 1px solid var(--ruleColor);
}

.tabs {
  display: flex;
  gap: 1.75rem;
}

.tabs button {
  min-height: 3.25rem;
  margin-bottom: -1px;
  border-bottom: 4px solid transparent;
  font-size: 1.125rem;
}

.tabs button[aria-pressed='true'] {
  border-bottom-color: var(--accentColor);
  font-weight: 800;
}

.flag {
  color: var(--dangerColor);
  font-size: 0.9375rem;
  font-weight: 700;
}

.progress:empty {
  display: none;
}

.editorFrame {
  border: 1px solid var(--ruleColor);
  border-radius: 0.5rem;
  background: var(--surfaceColor);
}

.emailSubject {
  border-bottom: 1px solid var(--lineColor);
  font-weight: 700;
}

.variables {
  display: flex;
  flex-wrap: wrap;
  gap: 0 1.125rem;
  align-items: center;
  padding: 0.25rem 1.375rem;
  border-top: 1px solid var(--ruleColor);
}
</style>
