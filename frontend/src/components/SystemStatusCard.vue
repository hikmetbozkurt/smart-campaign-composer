<script setup lang="ts">
import { useSystemStatus } from '../composables/useSystemStatus'
import { texts } from '../texts/tr'

const { systemStatus, checkSystemStatus } = useSystemStatus()
</script>

<template>
  <section class="statusCard" aria-labelledby="systemStatusTitle">
    <h2 id="systemStatusTitle">{{ texts.systemStatusTitle }}</h2>
    <p role="status" class="statusLine" :data-status="systemStatus">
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
  gap: 0.5rem 1rem;
  align-items: center;
  padding-top: 1rem;
  border-top: 1px solid var(--borderColor);
}

h2 {
  font-size: 1rem;
}

.statusLine::before {
  display: inline-block;
  width: 0.625rem;
  height: 0.625rem;
  margin-right: 0.5rem;
  border-radius: 50%;
  background: var(--neutralColor);
  content: '';
}

.statusLine[data-status='ready']::before {
  background: var(--successColor);
}

.statusLine[data-status='databaseUnavailable']::before,
.statusLine[data-status='unreachable']::before {
  background: var(--dangerColor);
}
</style>
