<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'

import type { ApprovalBlocker, Audience, CampaignWarning, Channel } from '../services/campaignTypes'
import { texts } from '../texts/tr'
import AppIcon from './AppIcon.vue'
import ApprovalDialog from './ApprovalDialog.vue'
import PagePosition from './PagePosition.vue'
import WarningList from './WarningList.vue'

const props = defineProps<{
  blockers: ApprovalBlocker[]
  warnings: CampaignWarning[]
  audience: Audience | null
  channels: Channel[]
  isBusy: boolean
  isApproving: boolean
  hasUnsavedBrief: boolean
  hasUnsavedConditions: boolean
  hasUnsavedTexts: boolean
  /** The form that the save buttons belong to. */
  messageFormId: string
}>()
defineEmits<{ approve: [] }>()
const approvalDialog = useTemplateRef('approvalDialog')

const hasUnsavedChanges = computed(() => props.hasUnsavedConditions || props.hasUnsavedTexts)
const reasons = computed(() => {
  const found = props.blockers.map((blocker) => texts.approval.blockers[blocker])
  if (props.isBusy) found.push(texts.approval.busy)
  if (props.hasUnsavedBrief) found.push(texts.approval.unsavedBrief)
  if (hasUnsavedChanges.value) found.push(texts.approval.unsaved)
  return found
})
</script>

<template>
  <section class="approvalStatus" :aria-label="texts.approval.title">
    <div class="bar">
      <PagePosition :current="texts.menu.draft" />
      <div class="barRow">
        <slot />
        <div class="actions">
          <div v-if="hasUnsavedTexts" class="saveActions">
            <button type="reset" class="plainButton" :form="messageFormId" :disabled="isBusy">
              {{ texts.content.reset }}
            </button>
            <button type="submit" :form="messageFormId" :disabled="isBusy">
              {{ texts.content.save }}
            </button>
          </div>
          <span v-else-if="!isBusy && !hasUnsavedBrief && !hasUnsavedChanges" class="saved">
            <AppIcon name="check" /> {{ texts.approval.saved }}
          </span>
          <button
            type="button"
            class="primaryButton"
            :disabled="reasons.length > 0"
            @click="approvalDialog?.open()"
          >
            {{ isApproving ? texts.approval.approving : texts.approval.open }}
            <AppIcon name="arrow" />
          </button>
        </div>
      </div>
      <p v-if="reasons.length" class="blocked">
        <strong>{{ texts.approval.blocked }}</strong>
        {{ reasons.join(' ') }}
      </p>
      <p v-else class="hint">{{ texts.approval.ready }}</p>
    </div>
    <WarningList class="warnings" :warnings="warnings" />
    <ApprovalDialog
      v-if="audience"
      ref="approvalDialog"
      :audience="audience"
      :channels="channels"
      :warnings="warnings"
      @confirm="$emit('approve')"
    />
  </section>
</template>

<style scoped>
/* Without a box of its own, so that the bar can stay on the screen for the whole page. */
.approvalStatus {
  display: contents;
}

.bar {
  display: grid;
  gap: 0.375rem;
  padding: 1.125rem var(--pagePadding);
  border-bottom: 1px solid var(--ruleColor);
  background: var(--pageColor);
}

.barRow,
.actions,
.saveActions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1.25rem;
  align-items: center;
}

.barRow {
  gap: 0.75rem 2rem;
  justify-content: space-between;
}

.saved {
  display: inline-flex;
  gap: 0.625rem;
  align-items: center;
  padding-right: 1.25rem;
  border-right: 1px solid var(--ruleColor);
}

.blocked {
  color: var(--dangerColor);
  font-size: 1rem;
}

.warnings {
  margin: 1rem var(--pagePadding);
}

@media (min-width: 62.5rem) {
  .bar {
    position: sticky;
    z-index: 2;
    top: 0;
  }
}

/* The bar scrolls away on a small screen, the buttons must stay near the text. */
@media (max-width: 62.49rem) {
  .saveActions {
    position: fixed;
    z-index: 2;
    right: 0;
    bottom: 0;
    left: 0;
    justify-content: flex-end;
    padding: 0.75rem var(--pagePadding);
    border-top: 1px solid var(--ruleColor);
    background: var(--pageColor);
  }
}
</style>
