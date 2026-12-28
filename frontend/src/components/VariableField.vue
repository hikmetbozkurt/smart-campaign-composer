<script setup lang="ts">
import { computed, nextTick, useTemplateRef } from 'vue'

const props = defineProps<{ id: string; label: string; rows: number; isLocked: boolean }>()
const text = defineModel<string>({ required: true })
const field = useTemplateRef('field')

const parts = computed(() =>
  text.value
    .split(/(\{\{\w+\}\})/)
    .map((part) => ({ part, isVariable: /^\{\{\w+\}\}$/.test(part) })),
)

/** Writes at the cursor, or over the selected words, with a space where two words would touch. */
async function insertText(variable: string) {
  const { selectionStart, selectionEnd } = field.value!
  const before = text.value.slice(0, selectionStart)
  const after = text.value.slice(selectionEnd)
  const inserted =
    (/[\p{L}\p{N}.,:;!?%)}]$/u.test(before) ? ' ' : '') +
    variable +
    (/^[\p{L}\p{N}({]/u.test(after) ? ' ' : '')
  text.value = before + inserted + after
  await nextTick()
  field.value!.focus()
  field.value!.setSelectionRange(selectionStart + inserted.length, selectionStart + inserted.length)
}

defineExpose({ fieldId: props.id, insertText })
</script>

<template>
  <div class="variableField">
    <!-- Lies under the transparent field: a textarea cannot color a part of its text.
         The last space keeps the height of an empty last line. -->
    <div class="colors" aria-hidden="true">
      <template v-for="({ part, isVariable }, index) in parts" :key="index"
        ><mark v-if="isVariable">{{ part }}</mark
        ><template v-else>{{ part }}</template></template
      >&nbsp;
    </div>
    <textarea
      :id="id"
      ref="field"
      v-model="text"
      :aria-label="label"
      :rows="rows"
      :readonly="isLocked"
      required
    />
  </div>
</template>

<style scoped>
.variableField {
  display: grid;
}

.colors,
textarea {
  grid-area: 1 / 1;
  width: 100%;
  margin: 0;
  padding: 1.125rem 1.375rem;
  font: inherit;
  font-size: 1.1875rem;
  line-height: 1.55;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.colors {
  color: transparent;
}

mark {
  border-radius: 4px;
  background: var(--tintColor);
  box-shadow: 0 0 0 1px var(--tintColor);
  color: transparent;
}

textarea {
  position: relative;
  overflow: hidden;
  border: 0;
  background: transparent;
  resize: none;
}

textarea:focus-visible {
  outline-offset: -3px;
}
</style>
