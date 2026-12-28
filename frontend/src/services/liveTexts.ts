// What the backend will say about texts that are not stored yet (domain/content in the backend).
// It only informs the marketer: the backend checks the stored texts again and decides alone.
import type {
  Audience,
  Channel,
  ContentTexts,
  LengthGroup,
  LimitCheck,
  LimitReport,
  Preview,
} from './campaignTypes'

type PersonField = 'firstName' | 'lastName' | 'city'

const maxSmsCharacters = 160
const maxEmailSubjectCharacters = 80
const maxEmailBodyCharacters = 5000

const variablePattern = /\{\{(first_name|last_name|city)\}\}/g
const variableFields = new Map<string, PersonField>([
  ['first_name', 'firstName'],
  ['last_name', 'lastName'],
  ['city', 'city'],
])

/** The backend counts characters, not UTF-16 units: an emoji is one. */
function countCharacters(text: string) {
  return [...text].length
}

function personalize(text: string, person: Pick<Preview, PersonField>) {
  return text.replace(variablePattern, (_, name: string) => person[variableFields.get(name)!])
}

/** Null stays null: the channel is closed or the person gave no consent for it. */
export function personalizePreview(preview: Preview, contentTexts: ContentTexts): Preview {
  const { smsBody, emailSubject, emailBody } = contentTexts
  return {
    ...preview,
    sms: preview.sms && { body: personalize(smsBody, preview) },
    email: preview.email && {
      subject: personalize(emailSubject, preview),
      body: personalize(emailBody, preview),
    },
  }
}

function buildLimitCheck(limit: number, checked: number, exceeding: number, longest: number) {
  return { limit, checked, exceeding, longest, excess: Math.max(0, longest - limit) }
}

function checkLimit(
  text: string,
  limit: number,
  groups: LengthGroup[],
  channel: Channel,
): LimitCheck {
  const fixedLength = countCharacters(text.replace(variablePattern, ''))
  const usedFields = [...text.matchAll(variablePattern)].map(([, name]) =>
    variableFields.get(name!)!,
  )
  let [checked, exceeding, longest] = [0, 0, 0]
  for (const group of groups) {
    const people = group[channel]
    if (!people) continue
    const length = usedFields.reduce((sum, field) => sum + group[field], fixedLength)
    checked += people
    if (length > limit) exceeding += people
    longest = Math.max(longest, length)
  }
  return buildLimitCheck(limit, checked, exceeding, longest)
}

export function checkLimits(
  contentTexts: ContentTexts,
  channels: Channel[],
  audience: Audience | null,
): LimitReport | null {
  const groups = audience?.lengthGroups
  if (!groups) return null
  const { smsBody, emailSubject } = contentTexts
  return {
    ...(channels.includes('sms') && {
      sms: checkLimit(smsBody, maxSmsCharacters, groups, 'sms'),
    }),
    ...(channels.includes('email') && {
      emailSubject: checkLimit(emailSubject, maxEmailSubjectCharacters, groups, 'email'),
    }),
  }
}

/** This limit is for the text with its variables, as it is stored. A longer one cannot be saved. */
export function checkEmailBody(emailBody: string): LimitCheck {
  const length = countCharacters(emailBody)
  return buildLimitCheck(maxEmailBodyCharacters, 1, length > maxEmailBodyCharacters ? 1 : 0, length)
}
