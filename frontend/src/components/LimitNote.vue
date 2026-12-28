<script setup lang="ts">
import { computed } from 'vue'

import type { ContentField, LimitCheck } from '../services/campaignTypes'
import { formatCount } from '../texts/format'
import { texts } from '../texts/tr'

const props = defineProps<{ field: ContentField; limitCheck?: LimitCheck | null }>()

const explanation = computed(() => {
  if (!props.limitCheck) return ''
  const { exceeding, checked, longest } = props.limitCheck
  if (props.field === 'emailBody') {
    return exceeding ? texts.content.bodyExceeded : texts.content.bodyFits
  }
  return exceeding
    ? texts.content.limitExceeded(formatCount(exceeding), formatCount(checked))
    : texts.content.limitFits(longest)
})
</script>

<template>
  <p v-if="limitCheck?.checked" class="limitNote" :class="{ isExceeded: limitCheck.exceeding > 0 }">
    <span class="count">{{ texts.content.limitCount(limitCheck.longest, limitCheck.limit) }}</span>
    <template v-if="field !== 'smsBody'">{{ texts.content.fields[field] }}: </template>
    {{ explanation }}
    <strong v-if="limitCheck.exceeding">{{ texts.content.limitExcess(limitCheck.excess) }}</strong>
  </p>
</template>

<style scoped>
.limitNote {
  color: var(--mutedColor);
  font-size: 1rem;
}

.count {
  float: right;
  margin-left: 1rem;
}

.isExceeded {
  color: var(--dangerColor);
}
</style>
