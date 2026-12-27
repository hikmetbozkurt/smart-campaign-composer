<script setup lang="ts">
import { computed } from 'vue'

import type { ApprovalBlocker, ContentWarning } from '../services/campaignTypes'
import { texts } from '../texts/tr'

const props = defineProps<{
  blockers: ApprovalBlocker[]
  warnings: ContentWarning[]
  isBusy: boolean
  hasUnsavedBrief: boolean
  hasUnsavedChanges: boolean
}>()

const reasons = computed(() => {
  const found = props.blockers.map((blocker) => texts.approval.blockers[blocker])
  if (props.isBusy) found.push(texts.approval.busy)
  if (props.hasUnsavedBrief) found.push(texts.approval.unsavedBrief)
  if (props.hasUnsavedChanges) found.push(texts.approval.unsaved)
  return found
})

function describeWarning({ code, field, values }: ContentWarning) {
  return texts.approval.warnings[code](texts.content.fields[field], values.join(', '))
}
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
    <div v-if="warnings.length" class="notice">
      <h3>{{ texts.approval.warningsTitle }}</h3>
      <ul>
        <li v-for="warning in warnings" :key="warning.code + warning.field">
          {{ describeWarning(warning) }}
        </li>
      </ul>
    </div>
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
