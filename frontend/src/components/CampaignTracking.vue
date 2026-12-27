<script setup lang="ts">
import { onMounted, useTemplateRef } from 'vue'

import { useCampaignProgress } from '../composables/useCampaignProgress'
import type { Campaign } from '../services/campaignTypes'
import { formatCount, formatDateTime } from '../texts/format'
import { texts } from '../texts/tr'
import DeliveryList from './DeliveryList.vue'
import DeliveryProgress from './DeliveryProgress.vue'

const props = defineProps<{ campaign: Campaign }>()

const { progress, isConnectionLost } = useCampaignProgress(props.campaign.id)

// The approve button is gone. Without this the page stays at its bottom, far from the live numbers.
const heading = useTemplateRef('heading')
onMounted(() => heading.value?.focus())
</script>

<template>
  <section class="campaignTracking" aria-labelledby="trackingTitle">
    <h2 id="trackingTitle" ref="heading" tabindex="-1">
      {{ texts.tracking.title }}:
      <span role="status" class="campaignStatus">{{
        texts.campaigns.statuses[progress?.status ?? campaign.status]
      }}</span>
    </h2>
    <p class="brief">{{ campaign.brief }}</p>
    <p v-if="campaign.segment">{{ campaign.segment.description }}</p>
    <div class="hint">
      <p v-if="campaign.approvedAt">
        {{ texts.tracking.approvedAt(formatDateTime(campaign.approvedAt)) }}
      </p>
      <p v-if="campaign.audience" class="removedAtApproval">
        {{
          texts.tracking.removedAtApproval(formatCount(campaign.audience.removedAtApproval ?? 0))
        }}
      </p>
    </div>
    <DeliveryProgress :progress="progress" :is-connection-lost="isConnectionLost" />
  </section>
  <DeliveryList :campaign-id="campaign.id" :progress="progress" />
</template>

<style scoped>
.campaignTracking {
  display: grid;
  gap: 1rem;
}

.brief {
  font-family: var(--wordsFont);
  font-size: 1.1875rem;
  overflow-wrap: anywhere;
}
</style>
