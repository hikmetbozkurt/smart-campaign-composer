<script setup lang="ts">
import SystemStatusCard from './components/SystemStatusCard.vue'
import { texts } from './texts/tr'
</script>

<template>
  <main>
    <h1>{{ texts.appTitle }}</h1>
    <p>{{ texts.appDescription }}</p>
    <SystemStatusCard />
  </main>
</template>
