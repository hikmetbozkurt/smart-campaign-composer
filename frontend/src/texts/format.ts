import { texts } from './tr'

export function formatCount(count: number) {
  return count.toLocaleString(texts.locale)
}

export function formatDateTime(time: string) {
  return new Date(time).toLocaleString(texts.locale, { dateStyle: 'medium', timeStyle: 'short' })
}
