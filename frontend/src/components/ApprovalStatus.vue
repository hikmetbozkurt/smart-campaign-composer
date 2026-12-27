<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'

import type { ApprovalBlocker, Audience, CampaignWarning, Channel } from '../services/campaignTypes'
import { texts } from '../texts/tr'
import ApprovalDialog from './ApprovalDialog.vue'
import WarningList from './WarningList.vue'

const props = defineProps<{
  blockers: ApprovalBlocker[]
  warnings: CampaignWarning[]
  audience: Audience | null
  channels: Channel[]
  isBusy: boolean
  isApproving: boolean
  hasUnsavedBrief: boolean
  hasUnsavedChanges: boolean
}>()
defineEmits<{ approve: [] }>()
const approvalDialog = useTemplateRef('approvalDialog')

const reasons = computed(() => {
  const found = props.blockers.map((blocker) => texts.approval.blockers[blocker])
  if (props.isBusy) found.push(texts.approval.busy)
  if (props.hasUnsavedBrief) found.push(texts.approval.unsavedBrief)
  if (props.hasUnsavedChanges) found.push(texts.approval.unsaved)
  return found
})
</script>

<template>
  <section class="approvalStatus" aria-labelledby="approvalTitle">
    <h2 id="approvalTitle">{{ texts.approval.title }}</h2>
    <div v-if="reasons.length" class="blocked">
      <p>{{ texts.approval.blocked }}</p>
      <ul>
        <li v-for="reason in reasons" :key="reason">{{ reason }}</li>
      </ul>
    </div>
    <p v-else class="ready">{{ texts.approval.ready }}</p>
    <WarningList :warnings="warnings" />
    <div>
      <button
        type="button"
        class="primaryButton"
        :disabled="reasons.length > 0"
        @click="approvalDialog?.open()"
      >
        {{ isApproving ? texts.approval.approving : texts.approval.open }}
      </button>
    </div>
    <ApprovalDialog
      v-if="audience"
      ref="approvalDialog"
      :audience="audience"
      :channels="channels"
      :warnings="warnings"
      @confirm="$emit('approve')"
    />
  </section>
</template>

<style scoped>
.approvalStatus {
  display: grid;
  gap: 1rem;
  padding-top: 1.5rem;
  border-top: 2px solid var(--actionColor);
}

.blocked ul {
  padding-left: 1.25rem;
}

.ready {
  color: var(--smsColor);
  font-size: 1.1875rem;
  font-weight: 600;
}
</style>
