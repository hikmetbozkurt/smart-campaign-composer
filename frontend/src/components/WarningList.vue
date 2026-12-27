<script setup lang="ts">
import type { CampaignWarning } from '../services/campaignTypes'
import { formatDateTime } from '../texts/format'
import { texts } from '../texts/tr'

defineProps<{ warnings: CampaignWarning[] }>()

function describeWarning(warning: CampaignWarning) {
  if (warning.code === 'recentSimilarCampaign') {
    return texts.approval.similarCampaign(formatDateTime(warning.approvedAt))
  }
  const { code, field, values } = warning
  return texts.approval.warnings[code](texts.content.fields[field], values.join(', '))
}
</script>

<template>
  <div v-if="warnings.length" class="notice">
    <h3>{{ texts.approval.warningsTitle }}</h3>
    <ul>
      <li v-for="warning in warnings" :key="describeWarning(warning)">
        {{ describeWarning(warning) }}
      </li>
    </ul>
  </div>
</template>
