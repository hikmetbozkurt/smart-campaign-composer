<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue'

import { useCampaignProgress } from '../composables/useCampaignProgress'
import type { Campaign } from '../services/campaignTypes'
import { formatCount, formatDateTime } from '../texts/format'
import { texts } from '../texts/tr'
import DeliveryList from './DeliveryList.vue'
import DeliveryProgress from './DeliveryProgress.vue'
import InterpretedBrief from './InterpretedBrief.vue'
import PagePosition from './PagePosition.vue'

const props = defineProps<{ campaign: Campaign }>()

const { progress, isConnectionLost } = useCampaignProgress(props.campaign.id)
const status = computed(() => progress.value?.status ?? props.campaign.status)

// The approve button is gone. Without this the page stays at its bottom, far from the live numbers.
const heading = useTemplateRef('heading')
onMounted(() => heading.value?.focus())
</script>

<template>
  <section class="campaignTracking" aria-labelledby="trackingTitle">
    <div class="summary">
      <PagePosition :current="texts.tracking.title" />
      <div class="titleRow">
        <h1 id="trackingTitle" ref="heading" tabindex="-1">
          {{ campaign.name ?? texts.name.unnamed }}
        </h1>
        <p role="status" class="campaignStatus" :data-status="status">
          {{ texts.campaigns.statuses[status] }}
        </p>
      </div>
      <InterpretedBrief :brief="campaign.brief" :segment="campaign.segment" />
      <div class="hint">
        <!-- The conditions can differ from the brief: the marketer may have changed them. -->
        <p v-if="campaign.segment">{{ campaign.segment.description }}</p>
        <p v-if="campaign.approvedAt">
          {{ texts.tracking.approvedAt(formatDateTime(campaign.approvedAt)) }}
        </p>
        <p v-if="campaign.audience" class="removedAtApproval">
          {{
            texts.tracking.removedAtApproval(formatCount(campaign.audience.removedAtApproval ?? 0))
          }}
        </p>
      </div>
    </div>
    <DeliveryProgress :progress="progress" :is-connection-lost="isConnectionLost" />
  </section>
  <DeliveryList :campaign-id="campaign.id" :progress="progress" />
</template>

<style scoped>
.summary {
  display: grid;
  gap: 0.375rem;
  padding: 1.125rem var(--pagePadding) 1.875rem;
  border-bottom: 1px solid var(--ruleColor);
}

.titleRow {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 2rem;
  align-items: baseline;
  justify-content: space-between;
}

.campaignStatus {
  font-size: 1.375rem;
  font-weight: 800;
}

.campaignStatus[data-status='sending'] {
  color: var(--accentTextColor);
}

.interpretedBrief {
  --briefSize: clamp(1.3125rem, 1.75vw, 1.6875rem);

  max-width: 67.5rem;
}

.summary > .hint {
  margin-top: 1.25rem;
}
</style>
