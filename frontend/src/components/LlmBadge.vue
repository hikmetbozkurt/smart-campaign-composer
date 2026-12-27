<script setup lang="ts">
import { computed } from 'vue'

import { useSystemInfo } from '../composables/useSystemInfo'
import { texts } from '../texts/tr'

const { systemInfo, isUnavailable } = useSystemInfo()

const label = computed(() => {
  if (isUnavailable.value) return texts.llm.unavailable
  if (!systemInfo.value) return texts.llm.loading
  const { llmMode, llmModel } = systemInfo.value
  return llmMode === 'mock' ? texts.llm.mock : texts.llm.claude(llmModel)
})
</script>

<template>
  <p class="llmBadge" :data-mode="systemInfo?.llmMode">{{ label }}</p>
</template>

<style scoped>
.llmBadge {
  padding: 0.25rem 0.75rem;
  border: 1px solid var(--borderColor);
  border-radius: 1rem;
  font-size: 0.875rem;
}

.llmBadge[data-mode='mock'] {
  border-color: var(--warningColor);
  background: var(--warningTintColor);
  color: var(--warningColor);
}
</style>
