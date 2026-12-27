<script setup lang="ts">
import type { LimitCheck } from '../services/campaignTypes'
import { texts } from '../texts/tr'

defineProps<{ limitCheck?: LimitCheck }>()

function describeExceeding({ exceeding, checked, longest, limit }: LimitCheck) {
  return texts.content.limitExceeded(
    exceeding.toLocaleString(texts.locale),
    checked.toLocaleString(texts.locale),
    longest,
    limit,
  )
}
</script>

<template>
  <p v-if="limitCheck?.exceeding" class="limitNote isExceeded">
    {{ describeExceeding(limitCheck) }}
    <strong>{{ texts.content.limitExcess(limitCheck.excess) }}</strong>
  </p>
  <p v-else-if="limitCheck?.checked" class="limitNote hint">
    {{ texts.content.limitFits(limitCheck.longest, limitCheck.limit) }}
  </p>
</template>

<style scoped>
.limitNote {
  font-size: 0.875rem;
}

.isExceeded {
  color: var(--dangerColor);
}
</style>
