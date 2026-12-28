<script setup lang="ts">
import { useSystemStatus } from '../composables/useSystemStatus'
import { texts } from '../texts/tr'
import AppIcon from './AppIcon.vue'

const { systemStatus, checkSystemStatus } = useSystemStatus()
</script>

<template>
  <section class="statusCard" aria-labelledby="systemStatusTitle">
    <h2 id="systemStatusTitle">{{ texts.systemStatusTitle }}</h2>
    <p role="status" class="statusLine" :data-status="systemStatus">
      <AppIcon v-if="systemStatus === 'ready'" name="check" />
      {{ texts.systemStatus[systemStatus] }}
    </p>
    <button type="button" :disabled="systemStatus === 'checking'" @click="checkSystemStatus">
      {{ texts.checkAgain }}
    </button>
  </section>
</template>

<style scoped>
.statusCard {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1.25rem;
  align-items: center;
  padding: 0.75rem var(--pagePadding);
  border-top: 1px solid var(--ruleColor);
  font-size: 0.9375rem;
}

h2 {
  font-size: inherit;
  letter-spacing: 0;
}

.statusLine {
  display: inline-flex;
  gap: 0.5rem;
  align-items: center;
}

.statusLine[data-status='ready'] {
  color: var(--successColor);
  font-weight: 700;
}

.statusLine[data-status='databaseUnavailable'],
.statusLine[data-status='unreachable'] {
  color: var(--dangerColor);
  font-weight: 700;
}
</style>
