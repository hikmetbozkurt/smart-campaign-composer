<script setup lang="ts">
import { computed } from 'vue'

import { interpretBrief } from '../services/briefInterpretation'
import type { Segment } from '../services/campaignTypes'

/** Without targets on the page the phrases are no links. */
const props = defineProps<{ brief: string; segment: Segment | null; hasTargets?: boolean }>()
/** The id of the part of the page that belongs to the phrase under the pointer. */
const highlightedId = defineModel<string | null>('highlightedId')

const parts = computed(() =>
  interpretBrief(props.brief, props.segment).map((part) => {
    // The label hangs below the first word, so it stays with it at a line break.
    const [firstWord, ...otherWords] = part.text.split(/(?=\s)/)
    return { ...part, firstWord, rest: otherWords.join('') }
  }),
)
</script>

<template>
  <p class="interpretedBrief">
    <template v-for="({ text, mark, firstWord, rest }, index) in parts" :key="index">
      <component
        :is="hasTargets ? 'a' : 'span'"
        v-if="mark"
        class="mark"
        :class="{
          isNotUnderstood: !mark.isUnderstood,
          isHighlighted: hasTargets && mark.targetId === highlightedId,
        }"
        :href="hasTargets ? `#${mark.targetId}` : undefined"
        @mouseenter="highlightedId = mark.targetId"
        @mouseleave="highlightedId = null"
        @focus="highlightedId = mark.targetId"
        @blur="highlightedId = null"
        ><span class="firstWord"
          ><span class="labelAnchor"
            ><span class="label">{{ mark.label }}</span></span
          >{{ firstWord }}</span
        >{{ rest }}</component
      >
      <template v-else>{{ text }}</template>
    </template>
  </p>
</template>

<style scoped>
.interpretedBrief {
  font-family: var(--serifFont);
  font-size: var(--briefSize, clamp(1.5625rem, 2.4vw, 2.5rem));
  letter-spacing: -0.012em;
  /* Room for the labels below every line. */
  line-height: calc(1.15em + 1.875rem);
  overflow-wrap: anywhere;
  text-wrap: pretty;
  white-space: pre-line;
}

.mark {
  padding-bottom: 3px;
  background: linear-gradient(var(--accentColor), var(--accentColor)) 0 100% / 100% 3px no-repeat;
  color: inherit;
  text-decoration: none;
  animation: drawLine 0.7s ease-out;
}

.mark.isNotUnderstood {
  background-image: repeating-linear-gradient(90deg, var(--ruleColor) 0 7px, transparent 7px 12px);
}

.mark.isHighlighted {
  background-color: var(--tintColor);
}

.firstWord {
  white-space: nowrap;
}

.labelAnchor {
  position: relative;
  /* Just below the line, whatever the size of the brief is. */
  top: calc(0.36em + 5px);
  display: inline-block;
  width: 0;
}

.label {
  position: absolute;
  top: 0;
  left: 0;
  color: var(--accentTextColor);
  font-family: var(--sansFont);
  font-size: 0.875rem;
  font-weight: 600;
  letter-spacing: 0;
  line-height: 1.2;
}

.isNotUnderstood .label {
  color: var(--mutedColor);
}

@keyframes drawLine {
  from {
    background-size: 0 3px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .mark {
    animation: none;
  }
}
</style>
