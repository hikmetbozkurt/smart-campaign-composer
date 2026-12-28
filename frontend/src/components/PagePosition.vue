<script setup lang="ts">
import { startAddress } from '../services/campaignAddress'
import { texts } from '../texts/tr'

defineProps<{ current: string }>()
</script>

<template>
  <nav class="pagePosition" :aria-label="texts.menu.position">
    <a :href="startAddress">{{ texts.menu.campaigns }}</a>
    <span aria-hidden="true">/</span>
    <span aria-current="page">{{ current }}</span>
  </nav>
</template>

<style scoped>
.pagePosition {
  display: flex;
  gap: 0.75rem;
  font-size: 1rem;
}

a {
  color: inherit;
  text-decoration: none;
}

[aria-hidden] {
  color: var(--mutedColor);
}
</style>
