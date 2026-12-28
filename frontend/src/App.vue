<script setup lang="ts">
import { computed, ref } from 'vue'

import AppHeader from './components/AppHeader.vue'
import ApprovalStatus from './components/ApprovalStatus.vue'
import AudienceCard from './components/AudienceCard.vue'
import BriefForm from './components/BriefForm.vue'
import CampaignList from './components/CampaignList.vue'
import CampaignTitle from './components/CampaignTitle.vue'
import CampaignTracking from './components/CampaignTracking.vue'
import FailureNotice from './components/FailureNotice.vue'
import MessageEditor from './components/MessageEditor.vue'
import PreviewPanel from './components/PreviewPanel.vue'
import SystemStatusCard from './components/SystemStatusCard.vue'
import { useCampaignDraft, type DraftTask } from './composables/useCampaignDraft'
import { usePreviews } from './composables/usePreviews'
import { messagesId } from './services/briefInterpretation'
import { isSendingsAddress } from './services/campaignAddress'
import { channels, createEmptyTexts, type Channel } from './services/campaignTypes'
import { texts } from './texts/tr'

const {
  campaign,
  activeTask,
  failure,
  writingContent,
  generateDraft,
  regenerateContent,
  reloadCampaign,
  retryFailedTask,
  changeName,
  changeConditions,
  refreshAudience,
  changeContent,
  changeChannels,
  approveCampaign,
} = useCampaignDraft()
const { previews, previewStatus, loadPreviews } = usePreviews(campaign)

const messageFormId = 'messageForm'

const isAtSendings = isSendingsAddress()
const shownChannel = ref<Channel>('sms')
const editedTexts = ref(createEmptyTexts())
/** The part of the page that belongs to the phrase of the brief under the pointer. */
const highlightedId = ref<string | null>(null)
const hasUnsavedBrief = ref(false)
const hasUnsavedConditions = ref(false)
const hasUnsavedTexts = ref(false)
const isBusy = computed(() => activeTask.value !== null)

/** A failure is shown next to the step it belongs to. */
function findFailure(...tasks: DraftTask[]) {
  return failure.value && tasks.includes(failure.value.task) ? failure.value : null
}
</script>

<template>
  <AppHeader :is-at-sendings="isAtSendings || (campaign !== null && campaign.status !== 'draft')" />

  <main v-if="campaign && campaign.status !== 'draft'">
    <CampaignTracking :key="campaign.id" :campaign="campaign" />
    <PreviewPanel
      class="trackingPreview"
      :previews="previews"
      :preview-status="previewStatus"
      :channels="campaign.channels"
      :shown-channels="channels"
      :is-busy="isBusy"
      is-draft-complete
      @retry="loadPreviews"
      @reload="reloadCampaign"
    />
  </main>

  <main v-else>
    <ApprovalStatus
      v-if="campaign"
      :blockers="campaign.approvalBlockers"
      :warnings="campaign.warnings"
      :audience="campaign.audience"
      :channels="campaign.channels"
      :is-busy="isBusy"
      :is-approving="activeTask === 'approval'"
      :has-unsaved-brief="hasUnsavedBrief"
      :has-unsaved-conditions="hasUnsavedConditions"
      :has-unsaved-texts="hasUnsavedTexts"
      :message-form-id="messageFormId"
      @approve="approveCampaign"
    >
      <CampaignTitle :name="campaign.name" :is-busy="isBusy" @rename="changeName" />
    </ApprovalStatus>

    <p v-if="activeTask === 'loading'" role="status" class="pageNotice">
      {{ texts.loadingCampaign }}
    </p>
    <FailureNotice
      class="pageNotice"
      :failure="findFailure('loading', 'brief', 'name', 'approval')"
      :has-unsaved-brief="hasUnsavedBrief"
      @retry="retryFailedTask"
      @reload="reloadCampaign"
    />
    <template v-if="campaign || activeTask !== 'loading'">
      <BriefForm
        v-if="!isAtSendings || campaign"
        v-model:has-unsaved-changes="hasUnsavedBrief"
        v-model:highlighted-id="highlightedId"
        :stored-brief="campaign?.brief ?? ''"
        :segment="campaign?.segment ?? null"
        :is-busy="isBusy"
        @generate="generateDraft"
      />
      <CampaignList v-if="!campaign" :is-only-sendings="isAtSendings" />
    </template>

    <div v-if="campaign" class="columns">
      <div class="column">
        <FailureNotice
          :failure="findFailure('segment', 'conditions', 'audience', 'channels')"
          :has-unsaved-brief="hasUnsavedBrief"
          @retry="retryFailedTask"
          @reload="reloadCampaign"
        />
        <AudienceCard
          v-model:has-unsaved-changes="hasUnsavedConditions"
          :segment="campaign.segment"
          :audience="campaign.audience"
          :channels="campaign.channels"
          :active-task="activeTask"
          :highlighted-id="highlightedId"
          @refresh="refreshAudience"
          @change-conditions="changeConditions"
          @change-channels="changeChannels"
        />
      </div>
      <div class="column">
        <FailureNotice
          :failure="findFailure('content', 'contentEdit')"
          :has-unsaved-brief="hasUnsavedBrief"
          @retry="retryFailedTask"
          @reload="reloadCampaign"
        />
        <MessageEditor
          v-model:has-unsaved-changes="hasUnsavedTexts"
          v-model:shown-channel="shownChannel"
          v-model:edited-texts="editedTexts"
          :form-id="messageFormId"
          :content="campaign.content"
          :writing-content="writingContent"
          :channels="campaign.channels"
          :limit-report="campaign.limitReport"
          :audience="campaign.audience"
          :active-task="activeTask"
          :is-highlighted="highlightedId === messagesId"
          @save="changeContent"
          @regenerate="regenerateContent"
        />
        <PreviewPanel
          :previews="previews"
          :preview-status="previewStatus"
          :channels="campaign.channels"
          :shown-channels="[shownChannel]"
          :draft-texts="editedTexts"
          :is-busy="isBusy"
          :is-draft-complete="campaign.content !== null && campaign.audience !== null"
          @retry="loadPreviews"
          @reload="reloadCampaign"
        />
      </div>
    </div>
  </main>

  <footer><SystemStatusCard /></footer>
</template>

<style scoped>
.pageNotice {
  margin: 1rem var(--pagePadding);
}

.trackingPreview {
  padding: 2rem var(--pagePadding) 3rem;
  border-top: 1px solid var(--ruleColor);
}

.columns {
  display: grid;
}

.column {
  display: grid;
  gap: 1.875rem;
  align-content: start;
  min-width: 0;
  padding: 1.5rem var(--pagePadding) 2.5rem;
}

@media (min-width: 62.5rem) {
  .columns {
    grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
  }

  .column + .column {
    border-left: 1px solid var(--ruleColor);
  }
}

@media (max-width: 62.49rem) {
  .column + .column {
    border-top: 1px solid var(--ruleColor);
  }

  /* Room for the save buttons that stay at the bottom of the screen. */
  footer {
    padding-bottom: 4.5rem;
  }
}
</style>
