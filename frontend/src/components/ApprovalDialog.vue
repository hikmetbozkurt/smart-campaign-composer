<script setup lang="ts">
import { useTemplateRef } from 'vue'

import {
  channels as allChannels,
  type Audience,
  type CampaignWarning,
  type Channel,
} from '../services/campaignTypes'
import { formatCount } from '../texts/format'
import { texts } from '../texts/tr'
import WarningList from './WarningList.vue'

defineProps<{ audience: Audience; channels: Channel[]; warnings: CampaignWarning[] }>()
const emit = defineEmits<{ confirm: [] }>()
const dialog = useTemplateRef('dialog')

defineExpose({ open: () => dialog.value?.showModal() })

function confirm() {
  dialog.value?.close()
  emit('confirm')
}
</script>

<template>
  <dialog ref="dialog" aria-labelledby="approvalDialogTitle">
    <div class="dialogContent">
      <h2 id="approvalDialogTitle">{{ texts.approval.dialogTitle }}</h2>
      <dl class="channelCounts">
        <div v-for="channel in allChannels" :key="channel" :data-channel="channel">
          <dt>{{ texts.content.channelNames[channel] }}</dt>
          <dd>
            {{
              channels.includes(channel)
                ? texts.approval.messageCount(formatCount(audience[channel]))
                : texts.approval.channelClosed
            }}
          </dd>
        </div>
      </dl>
      <WarningList :warnings="warnings" />
      <p>{{ texts.approval.dialogHint }}</p>
      <p class="hint">{{ texts.approval.narrowingHint }}</p>
      <div class="buttonRow">
        <!-- First, so that it has the focus: a quick Enter must not send anything. -->
        <button type="button" @click="dialog?.close()">{{ texts.approval.cancel }}</button>
        <button type="button" class="primaryButton" @click="confirm">
          {{ texts.approval.confirm }}
        </button>
      </div>
    </div>
  </dialog>
</template>

<style scoped>
dialog {
  width: min(32rem, calc(100vw - 2rem));
  padding: 1.5rem;
  border: 1px solid var(--borderColor);
  border-radius: 0.375rem;
  background: var(--pageColor);
  color: inherit;
}

dialog::backdrop {
  background: rgb(0 0 0 / 50%);
}

.dialogContent {
  display: grid;
  gap: 1rem;
}
</style>
