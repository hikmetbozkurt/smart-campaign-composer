<script setup lang="ts">
import { computed } from 'vue'

import { useCampaignList } from '../composables/useCampaignList'
import { buildCampaignAddress } from '../services/campaignAddress'
import { formatDateTime } from '../texts/format'
import { texts } from '../texts/tr'

const props = defineProps<{ isOnlySendings: boolean }>()

const { campaigns, campaignListStatus, loadCampaigns } = useCampaignList()
const shownCampaigns = computed(() =>
  campaigns.value.filter(({ status }) => !props.isOnlySendings || status !== 'draft'),
)
</script>

<template>
  <section class="campaignList" aria-labelledby="campaignsTitle">
    <h1 v-if="isOnlySendings" id="campaignsTitle">{{ texts.campaigns.sendingsTitle }}</h1>
    <h2 v-else id="campaignsTitle">{{ texts.campaigns.title }}</h2>
    <p v-if="campaignListStatus === 'loading'" role="status">{{ texts.campaigns.loading }}</p>
    <div v-else-if="campaignListStatus === 'failed'" role="alert" class="notice">
      <p>{{ texts.campaigns.failed }}</p>
      <div>
        <button type="button" @click="loadCampaigns">{{ texts.failure.retry }}</button>
      </div>
    </div>
    <p v-else-if="!shownCampaigns.length" class="hint">
      {{ isOnlySendings ? texts.campaigns.noSendings : texts.campaigns.empty }}
    </p>
    <ul v-else>
      <li v-for="campaign in shownCampaigns" :key="campaign.id">
        <!-- A real link: the back button of the browser returns to this list. -->
        <a :href="buildCampaignAddress(campaign.id)">
          {{ campaign.name ?? texts.name.unnamed }}
        </a>
        <p class="brief">{{ campaign.brief }}</p>
        <p :data-status="campaign.status">{{ texts.campaigns.statuses[campaign.status] }}</p>
        <p class="hint">{{ formatDateTime(campaign.createdAt) }}</p>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.campaignList {
  display: grid;
  gap: 1rem;
  padding: 2.125rem var(--pagePadding) 3.5rem;
}

ul {
  padding: 0;
  list-style: none;
}

li {
  position: relative;
  display: grid;
  grid-template-columns: 24fr 46fr 13fr 17fr;
  gap: 0.25rem 1.25rem;
  padding: 1.125rem 0;
  border-top: 1px solid var(--lineColor);
}

li > * {
  min-width: 0;
  overflow-wrap: anywhere;
}

a {
  color: inherit;
  font-weight: 700;
  text-decoration: none;
}

/* The whole row opens the campaign. */
a::after {
  position: absolute;
  inset: 0;
  content: '';
}

li:hover a {
  color: var(--accentTextColor);
}

.brief {
  font-family: var(--serifFont);
  font-size: 1.125rem;
}

[data-status='sending'] {
  color: var(--accentTextColor);
  font-weight: 700;
}

@media (max-width: 62.49rem) {
  li {
    grid-template-columns: minmax(0, 1fr) auto;
  }

  .brief {
    grid-column: 1 / -1;
  }
}
</style>
