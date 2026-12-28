<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'

import {
  channels as allChannels,
  type Audience,
  type CampaignWarning,
  type Channel,
} from '../services/campaignTypes'
import { formatCount } from '../texts/format'
import { texts } from '../texts/tr'
import AppIcon from './AppIcon.vue'
import WarningList from './WarningList.vue'

const props = defineProps<{
  audience: Audience
  channels: Channel[]
  warnings: CampaignWarning[]
}>()
const emit = defineEmits<{ confirm: [] }>()
const dialog = useTemplateRef('dialog')

const messages = computed(() =>
  allChannels
    .filter((channel) => props.channels.includes(channel))
    .map((channel) => texts.approval.messageCount[channel](formatCount(props.audience[channel]))),
)

defineExpose({ open: () => dialog.value?.showModal() })

function confirm() {
  dialog.value?.close()
  emit('confirm')
}
</script>

<template>
  <dialog ref="dialog" aria-labelledby="approvalDialogTitle">
    <div class="dialogContent">
      <p class="sectionLabel"><span aria-hidden="true">04</span> {{ texts.approval.step }}</p>
      <h2 id="approvalDialogTitle">{{ texts.approval.dialogTitle(messages) }}</h2>
      <WarningList :warnings="warnings" />
      <p class="consequence">
        <strong>{{ texts.approval.dialogWarning }}</strong> {{ texts.approval.dialogHint }}
      </p>
      <p class="hint">{{ texts.approval.narrowingHint }}</p>
      <div class="buttonRow">
        <!-- First, so that it has the focus: a quick Enter must not send anything. -->
        <button type="button" @click="dialog?.close()">{{ texts.approval.cancel }}</button>
        <button type="button" class="primaryButton" @click="confirm">
          {{ texts.approval.confirm }}
          <AppIcon name="arrow" />
        </button>
      </div>
    </div>
  </dialog>
</template>

<style scoped>
dialog {
  width: min(47.5rem, calc(100vw - 2rem));
  padding: clamp(1.5rem, 4vw, 2.75rem);
  border: 0;
  border-radius: 0.375rem;
  background: var(--pageColor);
  color: inherit;
}

dialog::backdrop {
  background: var(--scrimColor);
}

.dialogContent {
  display: grid;
  gap: 1.375rem;
}

h2 {
  font-family: var(--serifFont);
  font-size: clamp(1.6875rem, 3vw, 2.5rem);
  font-weight: 400;
  letter-spacing: -0.012em;
  line-height: 1.3;
}

.consequence {
  padding-top: 1.25rem;
  border-top: 1px solid var(--ruleColor);
}

.buttonRow {
  justify-content: space-between;
}
</style>
