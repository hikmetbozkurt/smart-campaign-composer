<script setup lang="ts">
import { toRef } from 'vue'

import { useDeliveries } from '../composables/useDeliveries'
import { channels } from '../services/campaignTypes'
import { deliveryStatuses, type Delivery, type Progress } from '../services/trackingTypes'
import { texts } from '../texts/tr'

const props = defineProps<{ campaignId: string; progress: Progress | null }>()

const {
  filter,
  page,
  pageNumber,
  failureMessage,
  consentFailure,
  changingDeliveryId,
  loadPage,
  openNextPage,
  openPreviousPage,
  toggleConsent,
} = useDeliveries(props.campaignId, toRef(props, 'progress'))

function describeDetails({ statusReason, attemptCount }: Delivery) {
  const details = []
  if (statusReason) details.push(texts.deliveries.reasons[statusReason] ?? statusReason)
  if (attemptCount > 1) details.push(texts.deliveries.attempts(attemptCount))
  return details.join(', ')
}

function nameConsentAction({ hasConsent }: Delivery) {
  return hasConsent ? texts.deliveries.withdraw : texts.deliveries.grant
}

function namePersonAndChannel({ firstName, lastName, channel }: Delivery) {
  return `${firstName} ${lastName}, ${texts.content.channelNames[channel]}`
}

function labelConsentAction(delivery: Delivery) {
  return texts.deliveries.changeConsent(nameConsentAction(delivery), namePersonAndChannel(delivery))
}
</script>

<template>
  <section class="deliveryList" aria-labelledby="deliveriesTitle">
    <h2 id="deliveriesTitle">{{ texts.deliveries.title }}</h2>
    <div class="buttonRow">
      <label>
        {{ texts.deliveries.statusFilter }}
        <select v-model="filter.status" name="status">
          <option value="">{{ texts.deliveries.all }}</option>
          <option v-for="status in deliveryStatuses" :key="status" :value="status">
            {{ texts.deliveries.statuses[status] }}
          </option>
        </select>
      </label>
      <label>
        {{ texts.deliveries.channelFilter }}
        <select v-model="filter.channel" name="channel">
          <option value="">{{ texts.deliveries.all }}</option>
          <option v-for="channel in channels" :key="channel" :value="channel">
            {{ texts.content.channelNames[channel] }}
          </option>
        </select>
      </label>
      <button type="button" @click="loadPage">{{ texts.deliveries.refresh }}</button>
      <p v-if="filter.status" class="hint">{{ texts.deliveries.snapshotHint }}</p>
    </div>

    <p v-if="failureMessage" role="alert" class="notice">{{ failureMessage }}</p>
    <div v-if="consentFailure" role="alert" class="notice consentFailure">
      <p>{{ texts.deliveries.consentFailed(namePersonAndChannel(consentFailure.delivery)) }}</p>
      <p>{{ consentFailure.message }}</p>
    </div>
    <p v-if="!page && !failureMessage" role="status">{{ texts.deliveries.loading }}</p>
    <p v-if="page && !page.deliveries.length" class="hint">{{ texts.deliveries.empty }}</p>
    <div v-if="page?.deliveries.length" class="tableFrame">
      <table>
        <thead>
          <tr>
            <th v-for="column in texts.deliveries.columns" :key="column" scope="col">
              {{ column }}
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="delivery in page.deliveries" :key="delivery.id">
            <td>
              {{ delivery.firstName }} {{ delivery.lastName }}
              <span class="hint">{{ delivery.city }}</span>
            </td>
            <td :data-channel="delivery.channel">
              {{ texts.content.channelNames[delivery.channel] }}
            </td>
            <td :data-status="delivery.status">
              {{ texts.deliveries.statuses[delivery.status] }}
              <span class="hint">{{ describeDetails(delivery) }}</span>
            </td>
            <td class="consent">
              {{ delivery.hasConsent ? texts.deliveries.hasConsent : texts.deliveries.noConsent }}
              <button
                type="button"
                :aria-label="labelConsentAction(delivery)"
                :disabled="changingDeliveryId !== null"
                @click="toggleConsent(delivery)"
              >
                {{ nameConsentAction(delivery) }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <p class="hint">{{ texts.deliveries.consentHint }}</p>
    <div class="buttonRow">
      <button
        type="button"
        class="previousPage"
        :disabled="pageNumber === 1"
        @click="openPreviousPage"
      >
        {{ texts.deliveries.previous }}
      </button>
      <span>{{ texts.deliveries.page(pageNumber) }}</span>
      <button type="button" class="nextPage" :disabled="!page?.nextCursor" @click="openNextPage">
        {{ texts.deliveries.next }}
      </button>
    </div>
  </section>
</template>

<style scoped>
.deliveryList {
  display: grid;
  gap: 1rem;
  min-width: 0;
}

.tableFrame {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  background: var(--surfaceColor);
}

th,
td {
  padding: 0.375rem 0.75rem;
  border-bottom: 1px solid var(--borderColor);
  text-align: left;
}

[data-channel='sms'] {
  color: var(--smsColor);
}

[data-channel='email'] {
  color: var(--emailColor);
}

[data-status='failed'],
[data-status='unknown'] {
  color: var(--dangerColor);
}

.consent {
  white-space: nowrap;
}

.consent button {
  min-height: 2rem;
  margin-left: 0.5rem;
  padding: 0.125rem 0.75rem;
}
</style>
