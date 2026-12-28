<script setup lang="ts">
const iconPaths = {
  pen: 'M3 17l1-4L14 3l3 3L7 16z',
  arrow: 'M3 10h13M11 5l5 5-5 5',
  repeat: 'M16 10a6 6 0 1 1-2-4.5M16 3v4h-4',
  check: 'M3 11l4 4L17 5',
  remove: 'M5 5l10 10M15 5L5 15',
  sms: 'M10 3c4.500 0 8 2.700 8 6.200s-3.500 6.200-8 6.200c-.8 0-1.600-.1-2.300-.3L4 17l.6-3C3 12.900 2 11.200 2 9.200 2 5.700 5.500 3 10 3z',
  email: 'M2 4.500h16v11H2zM2 5l8 6 8-6',
  theme: 'M10 3a7 7 0 1 0 0 14 7 7 0 0 0 0-14zM10 3v14M13 4v12M16 7v6',
}

defineProps<{ name: keyof typeof iconPaths }>()
</script>

<template>
  <svg aria-hidden="true" width="20" height="20" viewBox="0 0 20 20">
    <path :d="iconPaths[name]" />
  </svg>
</template>

<style scoped>
svg {
  flex: none;
  fill: none;
  stroke: currentcolor;
  stroke-linecap: round;
  stroke-linejoin: round;
  stroke-width: 1.6;
}
</style>
