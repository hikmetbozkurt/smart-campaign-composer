<script setup lang="ts">
import { channels as allChannels, type Audience, type Channel } from '../services/campaignTypes'
import { formatCount } from '../texts/format'
import { texts } from '../texts/tr'

const props = defineProps<{ audience: Audience; channels: Channel[]; isBusy: boolean }>()
const emit = defineEmits<{ changeChannels: [channels: Channel[]] }>()

function toggleChannel(toggled: Channel) {
  emit(
    'changeChannels',
    allChannels.filter((channel) => props.channels.includes(channel) !== (channel === toggled)),
  )
}

function measureShare(channel: Channel) {
  const { matched } = props.audience
  return { width: `${matched ? (props.audience[channel] / matched) * 100 : 0}%` }
}
</script>

<template>
  <div class="channelChoice" role="group" :aria-label="texts.channels.title">
    <h3>{{ texts.channels.title }}</h3>
    <p class="hint">
      {{ channels.length === 1 ? texts.channels.lastChannel : texts.channels.hint }}
    </p>
    <div
      v-for="channel in allChannels"
      :key="channel"
      class="channelRow"
      :class="{ isClosed: !channels.includes(channel) }"
      :data-channel="channel"
    >
      <label>
        <input
          type="checkbox"
          :checked="channels.includes(channel)"
          :disabled="isBusy || (channels.length === 1 && channels.includes(channel))"
          @click.prevent="toggleChannel(channel)"
        />
        {{ texts.content.channelNames[channel] }}
      </label>
      <div class="bar" aria-hidden="true"><div :style="measureShare(channel)"></div></div>
      <span class="reachableCount">{{ formatCount(audience[channel]) }}</span>
    </div>
  </div>
</template>

<style scoped>
.channelChoice {
  display: grid;
  gap: 0.375rem;
}

.channelRow {
  display: grid;
  grid-template-columns: 7rem minmax(0, 1fr) 3.5rem;
  gap: 0.75rem;
  align-items: center;
}

label {
  display: flex;
  gap: 0.625rem;
  align-items: center;
  min-height: 2.75rem;
  cursor: pointer;
}

input {
  width: 1.125rem;
  height: 1.125rem;
  margin: 0;
  accent-color: var(--textColor);
}

.bar {
  overflow: hidden;
  height: 0.8125rem;
  border-radius: 0.4375rem;
  background: var(--trackColor);
}

.bar > div {
  height: 100%;
  background: var(--textColor);
}

.isClosed .bar > div {
  background: var(--ruleColor);
}

.reachableCount {
  text-align: right;
}
</style>
