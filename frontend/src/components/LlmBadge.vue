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
.llmBadge::before {
  display: inline-block;
  width: 0.5rem;
  height: 0.5rem;
  margin-right: 0.625rem;
  border-radius: 50%;
  background: var(--ruleColor);
  content: '';
}

.llmBadge[data-mode]::before {
  background: var(--accentColor);
}
</style>
