<script setup lang="ts">
import { computed, ref } from 'vue'

import ApprovalStatus from './components/ApprovalStatus.vue'
import AudienceCard from './components/AudienceCard.vue'
import BriefForm from './components/BriefForm.vue'
import CampaignList from './components/CampaignList.vue'
import CampaignTracking from './components/CampaignTracking.vue'
import FailureNotice from './components/FailureNotice.vue'
import LlmBadge from './components/LlmBadge.vue'
import MessageEditor from './components/MessageEditor.vue'
import PreviewPanel from './components/PreviewPanel.vue'
import SystemStatusCard from './components/SystemStatusCard.vue'
import { useCampaignDraft, type DraftTask } from './composables/useCampaignDraft'
import { usePreviews } from './composables/usePreviews'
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
  startNewCampaign,
  changeConditions,
  refreshAudience,
  changeContent,
  changeChannels,
  approveCampaign,
} = useCampaignDraft()
const { previews, previewStatus, loadPreviews } = usePreviews(campaign)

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
  <header class="appHeader">
    <div>
      <h1>{{ texts.appTitle }}</h1>
      <p class="hint">{{ texts.appDescription }}</p>
    </div>
    <div class="buttonRow">
      <LlmBadge />
      <button v-if="campaign" type="button" :disabled="isBusy" @click="startNewCampaign">
        {{ texts.newCampaign }}
      </button>
    </div>
  </header>

  <main v-if="campaign && campaign.status !== 'draft'">
    <CampaignTracking :key="campaign.id" :campaign="campaign" />
    <PreviewPanel
      :previews="previews"
      :preview-status="previewStatus"
      :channels="campaign.channels"
      :is-busy="isBusy"
      is-draft-complete
      @retry="loadPreviews"
      @reload="reloadCampaign"
    />
  </main>

  <main v-else :class="campaign ? 'hasDraft' : 'isStart'">
    <div class="column">
      <p v-if="activeTask === 'loading'" role="status">{{ texts.loadingCampaign }}</p>
      <FailureNotice
        :failure="findFailure('loading', 'brief')"
        :has-unsaved-brief="hasUnsavedBrief"
        @retry="retryFailedTask"
        @reload="reloadCampaign"
      />
      <BriefForm
        v-model:has-unsaved-changes="hasUnsavedBrief"
        :stored-brief="campaign?.brief ?? ''"
        :has-segment="Boolean(campaign?.segment)"
        :is-busy="isBusy"
        @generate="generateDraft"
      />
      <template v-if="campaign">
        <FailureNotice
          :failure="findFailure('segment', 'conditions', 'audience')"
          :has-unsaved-brief="hasUnsavedBrief"
          @retry="retryFailedTask"
          @reload="reloadCampaign"
        />
        <AudienceCard
          v-model:has-unsaved-changes="hasUnsavedConditions"
          :segment="campaign.segment"
          :audience="campaign.audience"
          :active-task="activeTask"
          @refresh="refreshAudience"
          @change-conditions="changeConditions"
        />
      </template>
      <CampaignList v-else-if="activeTask !== 'loading'" />
    </div>

    <div v-if="campaign" class="column">
      <FailureNotice
        :failure="findFailure('content', 'contentEdit', 'channels')"
        :has-unsaved-brief="hasUnsavedBrief"
        @retry="retryFailedTask"
        @reload="reloadCampaign"
      />
      <MessageEditor
        v-model:has-unsaved-changes="hasUnsavedTexts"
        :content="campaign.content"
        :writing-content="writingContent"
        :channels="campaign.channels"
        :limit-report="campaign.limitReport"
        :has-audience="campaign.audience !== null"
        :active-task="activeTask"
        @save="changeContent"
        @regenerate="regenerateContent"
        @change-channels="changeChannels"
      />
      <PreviewPanel
        :previews="previews"
        :preview-status="previewStatus"
        :channels="campaign.channels"
        :is-busy="isBusy"
        :is-draft-complete="campaign.content !== null && campaign.audience !== null"
        @retry="loadPreviews"
        @reload="reloadCampaign"
      />
      <ApprovalStatus
        :blockers="campaign.approvalBlockers"
        :warnings="campaign.warnings"
        :audience="campaign.audience"
        :channels="campaign.channels"
        :is-busy="isBusy"
        :is-approving="activeTask === 'approval'"
        :has-unsaved-brief="hasUnsavedBrief"
        :has-unsaved-changes="hasUnsavedConditions || hasUnsavedTexts"
        @approve="approveCampaign"
      />
      <FailureNotice
        :failure="findFailure('approval')"
        :has-unsaved-brief="hasUnsavedBrief"
        @reload="reloadCampaign"
      />
    </div>
  </main>

  <footer><SystemStatusCard /></footer>
</template>

<style scoped>
.appHeader,
main,
footer {
  max-width: 78rem;
  margin: 0 auto;
  padding: 1.5rem;
}

.appHeader {
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  align-items: center;
  justify-content: space-between;
}

h1 {
  font-size: 1.25rem;
}

main {
  display: grid;
  gap: 2.5rem;
}

main.isStart {
  max-width: 48rem;
}

.column {
  display: grid;
  gap: 2.5rem;
  align-content: start;
  min-width: 0;
}

@media (min-width: 64rem) {
  main.hasDraft {
    grid-template-columns: 2fr 3fr;
  }
}
</style>
