<script setup lang="ts">
import { computed } from 'vue'

import type { DraftFailure } from '../composables/useCampaignDraft'
import { approvalBlockedCode, notEditableCode, versionConflictCode } from '../services/apiClient'
import { texts } from '../texts/tr'

const props = defineProps<{ failure: DraftFailure | null; hasUnsavedBrief: boolean }>()
defineEmits<{ retry: []; reload: [] }>()

// After a failed edit the marketer presses the same button again: the edit is still on the screen.
const isRetryOffered = computed(() => {
  switch (props.failure?.task) {
    case 'loading':
      return true
    case 'segment':
    case 'content':
      // Another try works with the stored brief, which must be the one on the screen.
      return !props.hasUnsavedBrief
    default:
      return false
  }
})

// Repeating a request with an old version always fails.
const isConflict = computed(() =>
  [versionConflictCode, notEditableCode].includes(props.failure?.error.code ?? ''),
)
</script>

<template>
  <div v-if="failure" role="alert" class="notice">
    <p>{{ failure.error.message }}</p>
    <p v-if="failure.error.code === approvalBlockedCode">{{ texts.approval.refreshHint }}</p>
    <template v-if="isConflict">
      <p class="hint">{{ texts.failure.conflictHint }}</p>
      <div>
        <button type="button" @click="$emit('reload')">{{ texts.failure.loadCurrent }}</button>
      </div>
    </template>
    <div v-else-if="isRetryOffered">
      <button type="button" @click="$emit('retry')">{{ texts.failure.retry }}</button>
    </div>
  </div>
</template>
