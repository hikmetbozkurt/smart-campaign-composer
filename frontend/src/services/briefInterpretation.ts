import { texts } from '../texts/tr'
import type { Condition, Segment } from './campaignTypes'
import { describeSubsequent, nameCondition } from './conditionTexts'

/** The parts of the page that explain a phrase of the brief. */
export const messagesId = 'messages'
export const unsupportedId = 'unsupportedRequests'
export const everyoneId = 'everyone'

export function buildConditionId(conditionId: string) {
  return `condition-${conditionId}`
}

export function buildSubsequentId(conditionId: string) {
  return `${buildConditionId(conditionId)}-subsequent`
}

export interface BriefMark {
  /** What the phrase became. */
  label: string
  /** The id of the element that shows it. */
  targetId: string
  isUnderstood: boolean
}

export interface BriefPart {
  text: string
  mark?: BriefMark
}

interface FoundMark {
  start: number
  end: number
  mark: BriefMark
}

/** Cuts the brief into plain text and the phrases that the LLM has used. */
export function interpretBrief(brief: string, segment: Segment | null): BriefPart[] {
  const parts: BriefPart[] = []
  let position = 0
  for (const { start, end, mark } of findMarks(brief, segment)) {
    if (start > position) parts.push({ text: brief.slice(position, start) })
    parts.push({ text: brief.slice(start, end), mark })
    position = end
  }
  if (position < brief.length) parts.push({ text: brief.slice(position) })
  return parts
}

function findMarks(brief: string, segment: Segment | null) {
  const found: FoundMark[] = []
  for (const { phrase, mark } of listPhrases(segment)) {
    const start = findFreePosition(brief, phrase, found)
    if (start >= 0) found.push({ start, end: start + phrase.length, mark })
  }
  return found.sort((first, second) => first.start - second.start)
}

/** The first place of the phrase that no other phrase covers, or -1. */
function findFreePosition(brief: string, phrase: string, found: FoundMark[]) {
  let start = phrase ? brief.indexOf(phrase) : -1
  while (
    start >= 0 &&
    found.some((other) => start < other.end && start + phrase.length > other.start)
  ) {
    start = brief.indexOf(phrase, start + 1)
  }
  return start
}

function listPhrases(segment: Segment | null) {
  if (!segment) return []
  const { marks } = texts.brief
  const { everyone, offer, tone, unsupported } = segment.phrases
  const buildMarks = (phrases: string[], mark: BriefMark) =>
    phrases.map((phrase) => ({ phrase, mark }))
  return [
    ...segment.conditions.flatMap(listConditionPhrases),
    ...buildMarks(everyone, { label: marks.everyone, targetId: everyoneId, isUnderstood: true }),
    ...buildMarks(offer, { label: marks.offer, targetId: messagesId, isUnderstood: true }),
    ...buildMarks(tone, { label: marks.tone, targetId: messagesId, isUnderstood: true }),
    ...buildMarks(unsupported, {
      label: marks.unsupported,
      targetId: unsupportedId,
      isUnderstood: false,
    }),
  ]
}

function listConditionPhrases(condition: Condition) {
  const phrases = condition.phrases ?? []
  const subsequent = describeSubsequent(condition)
  return phrases.map((phrase, index) => {
    // "Added to the cart" comes first, "did not buy" last.
    const isSubsequent = subsequent && index > 0 && index === phrases.length - 1
    const mark: BriefMark = {
      label: texts.brief.marks.condition(isSubsequent ? subsequent.name : nameCondition(condition)),
      targetId: isSubsequent ? buildSubsequentId(condition.id) : buildConditionId(condition.id),
      isUnderstood: true,
    }
    return { phrase, mark }
  })
}
