<script setup lang="ts">
import { computed } from 'vue'

import { channels } from '../services/campaignTypes'
import type { ChannelProgress, Progress } from '../services/trackingTypes'
import { formatCount } from '../texts/format'
import { texts } from '../texts/tr'

const props = defineProps<{ progress: Progress | null; isConnectionLost: boolean }>()

const shownChannels = computed(() =>
  channels.flatMap((channel) => {
    const counts = props.progress?.channels[channel]
    return counts ? [{ channel, ...summarize(counts) }] : []
  }),
)

function summarize(counts: ChannelProgress) {
  const { sent, failed, skipped, unknown, sentPerSecond, pausedUntil } = counts
  const waiting = counts.queued + counts.sending
  const finished = sent + failed + skipped + unknown
  return {
    counts: { waiting, sent, failed, skipped, unknown },
    finished,
    total: waiting + finished,
    // Both describe the sending, and there is none any more.
    pace: waiting > 0 ? describePace(sentPerSecond, pausedUntil) : '',
    isPaused: waiting > 0 && pausedUntil !== null,
  }
}

function describePace(sentPerSecond: number, pausedUntil: string | null) {
  return pausedUntil
    ? texts.tracking.paused(new Date(pausedUntil).toLocaleTimeString(texts.locale))
    : texts.tracking.rate(formatCount(sentPerSecond))
}
</script>

<template>
  <div class="deliveryProgress">
    <p v-if="isConnectionLost" role="status" class="notice">
      {{ texts.tracking.connectionLost }}
    </p>
    <p v-else-if="!progress" role="status">{{ texts.tracking.connecting }}</p>
    <div class="channelCards">
      <article
        v-for="{ channel, counts, finished, total, pace, isPaused } in shownChannels"
        :key="channel"
        :data-channel="channel"
      >
        <h3>{{ texts.content.channelNames[channel] }}</h3>
        <progress
          :value="finished"
          :max="total"
          :aria-label="texts.content.channelNames[channel]"
        ></progress>
        <p>{{ texts.tracking.finished(formatCount(finished), formatCount(total)) }}</p>
        <dl>
          <div v-for="(count, name) in counts" :key="name" :data-count="name">
            <dt>{{ texts.tracking.counts[name] }}</dt>
            <dd>{{ formatCount(count) }}</dd>
          </div>
        </dl>
        <p class="pace" :class="{ isPaused }">{{ pace }}</p>
      </article>
    </div>
    <p class="hint">{{ texts.tracking.unknownHint }}</p>
  </div>
</template>

<style scoped>
.deliveryProgress {
  display: grid;
  gap: 1rem;
}

.channelCards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 20rem), 1fr));
  gap: 1.5rem;
}

article {
  --channelColor: var(--smsColor);

  display: grid;
  gap: 0.75rem;
  padding: 1rem;
  border-top: 4px solid var(--channelColor);
  background: var(--surfaceColor);
}

article[data-channel='email'] {
  --channelColor: var(--emailColor);
}

h3 {
  color: var(--channelColor);
}

progress {
  width: 100%;
  height: 0.75rem;
  accent-color: var(--channelColor);
}

dl {
  display: grid;
  gap: 0.25rem;
  margin: 0;
}

dl > div {
  display: flex;
  justify-content: space-between;
}

dd {
  margin: 0;
  font-variant-numeric: tabular-nums;
  font-weight: 600;
}

/* Keeps its line when it is empty, so that the page does not jump at the end. */
.pace {
  min-height: 1lh;
  font-variant-numeric: tabular-nums;
}

.isPaused {
  color: var(--warningColor);
  font-weight: 600;
}
</style>
