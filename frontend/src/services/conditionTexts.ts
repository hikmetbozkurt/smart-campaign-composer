import { texts } from '../texts/tr'
import type { Condition } from './campaignTypes'

function buildConditionKey({ field, event, operator }: Condition) {
  return `${field ?? event}.${operator}`
}

/** What the condition is about, such as "Şehir". */
export function nameCondition(condition: Condition) {
  return texts.conditions.names[buildConditionKey(condition)] ?? condition.operator
}

/** The second half of an abandoned cart: what did not happen afterwards. */
export function describeSubsequent({ subsequentEvent }: Condition) {
  return subsequentEvent ? texts.conditions.subsequent[subsequentEvent] : undefined
}

/** The words around the value, such as "Son" and "gün". */
export function readValueWords(condition: Condition) {
  const { values, units } = texts.conditions
  const [before, after] = values[buildConditionKey(condition)] ??
    values[condition.operator] ?? ['', '']
  return { before, after: after || (units[condition.field ?? ''] ?? '') }
}

export function describeCondition(condition: Condition) {
  const { before, after } = readValueWords(condition)
  const value = condition.values?.join(', ') ?? condition.days ?? condition.value
  return [nameCondition(condition), before, value, after].filter((word) => word !== '').join(' ')
}
