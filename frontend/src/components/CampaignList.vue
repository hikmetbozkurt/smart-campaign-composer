<script setup lang="ts">
import { useCampaignList } from '../composables/useCampaignList'
import { buildCampaignAddress } from '../services/campaignAddress'
import { formatDateTime } from '../texts/format'
import { texts } from '../texts/tr'

const { campaigns, campaignListStatus, loadCampaigns } = useCampaignList()
</script>

<template>
  <section class="campaignList" aria-labelledby="campaignsTitle">
    <h2 id="campaignsTitle">{{ texts.campaigns.title }}</h2>
    <p v-if="campaignListStatus === 'loading'" role="status">{{ texts.campaigns.loading }}</p>
    <div v-else-if="campaignListStatus === 'failed'" role="alert" class="notice">
      <p>{{ texts.campaigns.failed }}</p>
      <div>
        <button type="button" @click="loadCampaigns">{{ texts.failure.retry }}</button>
      </div>
    </div>
    <p v-else-if="!campaigns.length" class="hint">{{ texts.campaigns.empty }}</p>
    <ul v-else>
      <li v-for="campaign in campaigns" :key="campaign.id">
        <!-- A real link: the back button of the browser returns to this list. -->
        <a :href="buildCampaignAddress(campaign.id)">{{ campaign.brief }}</a>
        <p class="hint">
          {{ texts.campaigns.statuses[campaign.status] }}, {{ formatDateTime(campaign.createdAt) }}
        </p>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.campaignList {
  display: grid;
  gap: 1rem;
}

.campaignList > ul {
  display: grid;
  gap: 0.75rem;
  padding: 0;
  list-style: none;
}

li {
  padding-top: 0.75rem;
  border-top: 1px solid var(--borderColor);
}

a {
  display: -webkit-box;
  overflow: hidden;
  color: inherit;
  overflow-wrap: anywhere;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}
</style>
