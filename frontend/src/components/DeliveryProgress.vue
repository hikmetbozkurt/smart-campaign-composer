<script setup lang="ts">
import { computed } from 'vue'

import { channels } from '../services/campaignTypes'
import type { ChannelProgress, Progress } from '../services/trackingTypes'
import { formatCount } from '../texts/format'
import { texts } from '../texts/tr'
import AppIcon from './AppIcon.vue'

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
  const total = waiting + finished
  return {
    counts: { waiting, sent, failed, skipped, unknown },
    finished,
    total,
    sentShare: { width: `${(sent / total) * 100}%` },
    otherShare: { width: `${((finished - sent) / total) * 100}%` },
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
    <p v-else-if="!progress" role="status" class="connecting">{{ texts.tracking.connecting }}</p>
    <div class="channelColumns">
      <article
        v-for="{
          channel,
          counts,
          finished,
          total,
          sentShare,
          otherShare,
          pace,
          isPaused,
        } in shownChannels"
        :key="channel"
        :data-channel="channel"
      >
        <div class="titleRow">
          <h2><AppIcon :name="channel" /> {{ texts.content.channelNames[channel] }}</h2>
          <p class="pace" :class="{ isPaused }">{{ pace }}</p>
        </div>
        <p class="finished">
          <strong class="bigNumber">{{ formatCount(finished) }}</strong>
          {{ texts.tracking.total(formatCount(total)) }}
        </p>
        <div
          role="progressbar"
          aria-valuemin="0"
          :aria-valuenow="finished"
          :aria-valuemax="total"
          :aria-label="texts.content.channelNames[channel]"
        >
          <div class="sentShare" :style="sentShare"></div>
          <div class="otherShare" :style="otherShare"></div>
        </div>
        <dl>
          <div v-for="(count, name) in counts" :key="name" :data-count="name">
            <dt>{{ texts.tracking.counts[name] }}</dt>
            <dd :class="{ isFailed: name === 'failed' && count > 0 }">{{ formatCount(count) }}</dd>
          </div>
        </dl>
      </article>
    </div>
  </div>
</template>

<style scoped>
.channelColumns {
  display: grid;
  border-bottom: 1px solid var(--ruleColor);
}

article {
  display: grid;
  gap: 1.125rem;
  align-content: start;
  padding: 1.75rem var(--pagePadding) 1.625rem;
}

@media (min-width: 62.5rem) {
  .channelColumns {
    grid-auto-columns: minmax(0, 1fr);
    grid-auto-flow: column;
  }

  article + article {
    border-left: 1px solid var(--ruleColor);
  }
}

@media (max-width: 62.49rem) {
  article + article {
    border-top: 1px solid var(--ruleColor);
  }
}

.connecting,
.deliveryProgress > .notice {
  margin: 1rem var(--pagePadding);
}

.titleRow {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 1.25rem;
  align-items: center;
  justify-content: space-between;
}

h2 {
  display: flex;
  gap: 0.75rem;
  align-items: center;
  font-size: 1.3125rem;
}

.pace {
  color: var(--mutedColor);
  font-size: 1rem;
}

.isPaused {
  color: var(--accentTextColor);
  font-weight: 700;
}

.finished {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 0.875rem;
  align-items: baseline;
  font-size: 1.25rem;
  font-weight: 600;
}

[role='progressbar'] {
  display: flex;
  overflow: hidden;
  height: 0.8125rem;
  border-radius: 0.4375rem;
  background: var(--trackColor);
}

.sentShare {
  background: var(--textColor);
}

/* Finished, but not sent: failed, skipped or unknown. */
.otherShare {
  background: repeating-linear-gradient(135deg, var(--textColor) 0 2px, transparent 2px 6px);
}

dl {
  margin: 0;
}

dl > div {
  display: flex;
  justify-content: space-between;
  padding: 0.5625rem 0;
  border-bottom: 1px solid var(--lineColor);
}

dl > div:last-child {
  border-bottom: 0;
}

dd {
  margin: 0;
  font-weight: 700;
}

.isFailed {
  color: var(--dangerColor);
}
</style>
