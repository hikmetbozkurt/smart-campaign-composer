import { expect, it } from 'vitest'

import { buildSegmentCampaign, cartCondition, cityCondition } from '../testing/campaignFixtures'
import { buildConditionId, buildSubsequentId, interpretBrief } from './briefInterpretation'
import type { Segment } from './campaignTypes'

const brief =
  'Son 30 günde sepete ekleyip almayan İstanbul’daki VIP kişilere %30 indirim. Kısa olsun.'

function buildSegment(changes: Partial<Segment> = {}): Segment {
  return { ...buildSegmentCampaign().segment!, ...changes }
}

function listMarks(segment: Segment) {
  return interpretBrief(brief, segment).flatMap(({ text, mark }) =>
    mark ? [[text, mark.label]] : [],
  )
}

it('ties every phrase to the part of the page that explains it', () => {
  const segment = buildSegment({
    conditions: [
      cityCondition,
      { ...cartCondition, phrases: ['Son 30 günde sepete ekleyip', 'almayan'] },
    ],
    phrases: { everyone: [], offer: ['%30 indirim'], tone: ['Kısa'], unsupported: ['VIP'] },
  })
  expect(listMarks(segment)).toEqual([
    ['Son 30 günde sepete ekleyip', 'kitle: sepete ekledi'],
    ['almayan', 'kitle: satın almadı'],
    ['İstanbul', 'kitle: şehir'],
    ['VIP', 'kurala çevrilemedi'],
    ['%30 indirim', 'mesajda'],
    ['Kısa', 'üslup'],
  ])
  const parts = interpretBrief(brief, segment)
  expect(parts.map(({ text }) => text).join('')).toBe(brief)
  expect(parts.flatMap(({ mark }) => mark?.targetId ?? []).slice(0, 2)).toEqual([
    buildConditionId(cartCondition.id),
    buildSubsequentId(cartCondition.id),
  ])
})

it('ignores a phrase that is missing, empty or already covered', () => {
  const phrases = { everyone: ['herkes'], offer: ['', '30 günde'], tone: ['30'], unsupported: [] }
  const segment = buildSegment({
    conditions: [{ ...cartCondition, phrases: ['Son 30 günde sepete ekleyip'] }],
    phrases,
  })
  // "30" is covered in the first place but free in the second one.
  expect(listMarks(segment)).toEqual([
    ['Son 30 günde sepete ekleyip', 'kitle: sepete ekledi'],
    ['30', 'üslup'],
  ])
})

it('leaves the brief alone without a segment or without phrases', () => {
  const oldCondition = { ...cityCondition, phrases: undefined }
  expect(interpretBrief(brief, null)).toEqual([{ text: brief }])
  expect(interpretBrief(brief, buildSegment({ conditions: [oldCondition] }))).toEqual([
    { text: brief },
  ])
})
