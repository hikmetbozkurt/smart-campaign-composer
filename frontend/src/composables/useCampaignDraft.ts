import { ref, shallowRef } from 'vue'

import {
  ApiError,
  approvalBlockedCode,
  connectionLostCode,
  versionConflictCode,
} from '../services/apiClient'
import { readCampaignId, writeCampaignId } from '../services/campaignAddress'
import * as campaignService from '../services/campaignService'
import {
  createEmptyTexts,
  type ApprovalBlockedDetails,
  type Campaign,
  type Channel,
  type Condition,
  type ContentTexts,
} from '../services/campaignTypes'
import { generateContent } from '../services/contentStreamService'
import { texts } from '../texts/tr'

export type DraftTask =
  | 'loading'
  | 'brief'
  | 'segment'
  | 'content'
  | 'conditions'
  | 'audience'
  | 'contentEdit'
  | 'channels'
  | 'approval'

export interface DraftFailure {
  task: DraftTask
  error: ApiError
}

export interface WritingContent {
  texts: ContentTexts
  attempt: number
}

/** Holds one draft and the steps that change it. Only one step runs at a time. */
export function useCampaignDraft() {
  const campaign = shallowRef<Campaign | null>(null)
  const activeTask = ref<DraftTask | null>(null)
  const failure = shallowRef<DraftFailure | null>(null)
  const writingContent = ref<WritingContent | null>(null)

  async function runTask(task: DraftTask, work: () => Promise<Campaign>): Promise<boolean> {
    if (activeTask.value) return false
    activeTask.value = task
    failure.value = null
    try {
      campaign.value = await work()
      return true
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      failure.value = { task, error }
      return false
    } finally {
      activeTask.value = null
    }
  }

  /** Changes the open campaign. Without one there is nothing to change. */
  async function changeDraft(task: DraftTask, change: (draft: Campaign) => Promise<Campaign>) {
    const draft = campaign.value
    return draft !== null && runTask(task, () => change(draft))
  }

  /** One click: the audience first, then the texts. The same brief again means new answers. */
  async function generateDraft(briefText: string) {
    const brief = briefText.trim()
    const draft = campaign.value
    if (draft?.brief !== brief) {
      const isStored = await runTask('brief', () =>
        draft ? campaignService.changeBrief(draft, brief) : campaignService.createCampaign(brief),
      )
      if (!isStored) return
      writeCampaignId(campaign.value!.id)
    }
    await generateSegmentAndContent()
  }

  async function generateSegmentAndContent() {
    const isGenerated = await changeDraft('segment', (draft) =>
      recoverLostAnswer(
        draft,
        campaignService.generateSegment(draft),
        // The first segment replaces nothing. A later one cannot be told apart from an edit.
        (stored) => draft.segment === null && stored.segment !== null,
      ),
    )
    if (isGenerated && campaign.value?.segment?.outcome !== 'needsClarification') {
      await regenerateContent()
    }
  }

  async function regenerateContent() {
    await changeDraft('content', async (draft) => {
      writingContent.value = { texts: createEmptyTexts(), attempt: 1 }
      // Read back from the ref: only this reactive object updates the screen.
      const writing = writingContent.value
      const answer = generateContent(draft, {
        appendText: (field, text) => (writing.texts[field] += text),
        restart: (attempt) => Object.assign(writing, { texts: createEmptyTexts(), attempt }),
      })
      try {
        return await recoverLostAnswer(draft, answer, (stored) =>
          hasSameTexts(stored.content, writing.texts),
        )
      } finally {
        writingContent.value = null
      }
    })
  }

  async function approveCampaign() {
    await changeDraft('approval', async (draft) => {
      try {
        return await approveDraft(draft)
      } catch (error) {
        if (error instanceof ApiError && error.code === approvalBlockedCode) {
          const { approvalBlockers, limitReport } = error.details as ApprovalBlockedDetails
          campaign.value = { ...draft, approvalBlockers, limitReport }
        }
        throw error
      }
    })
  }

  async function loadCampaign(campaignId: string) {
    await runTask('loading', () => campaignService.fetchCampaign(campaignId))
  }

  async function reloadCampaign() {
    const campaignId = campaign.value?.id ?? readCampaignId()
    if (campaignId) await loadCampaign(campaignId)
  }

  /**
   * Repeats only the step that failed, and the steps that never started because of it.
   * A brief that was not stored is still in its form: the marketer sends it from there.
   */
  async function retryFailedTask() {
    switch (failure.value?.task) {
      case 'loading':
        return reloadCampaign()
      case 'segment':
        return generateSegmentAndContent()
      case 'content':
        return regenerateContent()
    }
  }

  function startNewCampaign() {
    if (activeTask.value) return
    campaign.value = null
    failure.value = null
    writeCampaignId(null)
  }

  // Not in onMounted: the first picture must already show that a campaign is on its way.
  void reloadCampaign()

  return {
    campaign,
    activeTask,
    failure,
    writingContent,
    generateDraft,
    regenerateContent,
    reloadCampaign,
    retryFailedTask,
    startNewCampaign,
    approveCampaign,
    changeConditions: (conditions: Condition[]) =>
      changeDraft('conditions', (draft) => campaignService.changeConditions(draft, conditions)),
    refreshAudience: () => changeDraft('audience', campaignService.refreshAudience),
    changeContent: (contentTexts: ContentTexts) =>
      changeDraft('contentEdit', (draft) => campaignService.changeContent(draft, contentTexts)),
    changeChannels: (channels: Channel[]) =>
      changeDraft('channels', (draft) => campaignService.changeChannels(draft, channels)),
  }
}

/**
 * The connection can break after the result was saved: the stored campaign tells what happened.
 * Only a result that is surely ours is taken. Taking a change of another tab would let the next
 * step write over it.
 */
async function recoverLostAnswer(
  draft: Campaign,
  answer: Promise<Campaign>,
  isOwnResult: (stored: Campaign) => boolean,
): Promise<Campaign> {
  try {
    return await answer
  } catch (error) {
    if (!(error instanceof ApiError) || error.code !== connectionLostCode) throw error
    const stored = await campaignService.fetchCampaign(draft.id).catch(() => null)
    if (!stored || stored.version === draft.version) throw error
    if (stored.version === draft.version + 1 && isOwnResult(stored)) return stored
    throw new ApiError(versionConflictCode, texts.changedWhileDisconnected)
  }
}

/** Asks once more when the answer is lost: the messages may already be on their way. */
async function approveDraft(draft: Campaign): Promise<Campaign> {
  try {
    return await campaignService.approveCampaign(draft)
  } catch (error) {
    if (!(error instanceof ApiError) || error.code !== connectionLostCode) throw error
    return campaignService.approveCampaign(draft)
  }
}

function hasSameTexts(content: ContentTexts | null, writtenTexts: ContentTexts) {
  return (
    content?.smsBody === writtenTexts.smsBody &&
    content.emailSubject === writtenTexts.emailSubject &&
    content.emailBody === writtenTexts.emailBody
  )
}
