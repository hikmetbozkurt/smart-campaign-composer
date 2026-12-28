<script setup lang="ts">
import { toRef } from 'vue'

import { useDeliveries } from '../composables/useDeliveries'
import { channels } from '../services/campaignTypes'
import { deliveryStatuses, type Delivery, type Progress } from '../services/trackingTypes'
import { texts } from '../texts/tr'
import AppIcon from './AppIcon.vue'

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

function namePersonAndChannel({ firstName, lastName, channel }: Delivery) {
  return `${firstName} ${lastName}, ${texts.content.channelNames[channel]}`
}
</script>

<template>
  <section class="deliveryList" aria-labelledby="deliveriesTitle">
    <div class="titleRow">
      <h2 id="deliveriesTitle">{{ texts.deliveries.title }}</h2>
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
      <button type="button" class="plainButton" @click="loadPage">
        <AppIcon name="repeat" />
        {{ texts.deliveries.refresh }}
      </button>
    </div>
    <p v-if="filter.status" class="hint">{{ texts.deliveries.snapshotHint }}</p>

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
              <strong>{{ delivery.firstName }} {{ delivery.lastName }}</strong>
              <span class="hint">{{ delivery.city }}</span>
            </td>
            <td :data-status="delivery.status">
              {{ texts.deliveries.statuses[delivery.status] }}
              <span class="hint">{{ describeDetails(delivery) }}</span>
            </td>
            <td>{{ texts.content.channelNames[delivery.channel] }}</td>
            <td class="consent">
              <button
                type="button"
                role="switch"
                class="plainButton"
                :aria-checked="delivery.hasConsent"
                :aria-label="texts.deliveries.consentOf(namePersonAndChannel(delivery))"
                :disabled="changingDeliveryId !== null"
                @click="toggleConsent(delivery)"
              >
                <span class="switch" aria-hidden="true"></span>
                {{ delivery.hasConsent ? texts.deliveries.hasConsent : texts.deliveries.noConsent }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <p class="hint">{{ texts.deliveries.consentHint }} {{ texts.tracking.unknownHint }}</p>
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
  padding: 2rem var(--pagePadding) 3rem;
}

.titleRow {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1.25rem;
  align-items: center;
}

.titleRow h2 {
  margin-right: auto;
}

.tableFrame {
  overflow-x: auto;
}

table {
  width: 100%;
  min-width: 40rem;
  border-collapse: collapse;
  table-layout: fixed;
}

th,
td {
  padding: 0.25rem 1rem 0.25rem 0;
  text-align: left;
}

th {
  width: 18%;
  color: var(--mutedColor);
  font-size: 0.9375rem;
  font-weight: 500;
}

th:nth-child(-n + 2) {
  width: 33%;
}

td {
  border-top: 1px solid var(--lineColor);
}

td strong {
  margin-right: 0.5rem;
}

[data-status='failed'],
[data-status='unknown'] {
  color: var(--dangerColor);
}

.switch {
  width: 2.5rem;
  height: 1.375rem;
  padding: 3px;
  border: 1px solid var(--textColor);
  border-radius: 0.6875rem;
}

.switch::before {
  display: block;
  width: 0.875rem;
  height: 0.875rem;
  border-radius: 50%;
  background: var(--textColor);
  content: '';
}

[aria-checked='true'] .switch {
  background: var(--textColor);
}

[aria-checked='true'] .switch::before {
  background: var(--pageColor);
  transform: translateX(1.125rem);
}

/* Two lines per person, so the consent switch stays on the screen. */
@media (width < 40rem) {
  table {
    min-width: 0;
  }

  thead {
    position: absolute;
    clip-path: inset(50%);
  }

  tbody tr {
    display: grid;
    grid-template-columns: 1fr auto;
    align-items: center;
    padding: 0.5rem 0;
    border-top: 1px solid var(--lineColor);
  }

  td {
    padding: 0;
    border: 0;
  }

  .consent {
    grid-area: 1 / 2 / 3;
  }

  td:nth-child(3) {
    grid-area: 3 / 1;
    color: var(--mutedColor);
  }
}
</style>
