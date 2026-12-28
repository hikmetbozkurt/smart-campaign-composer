<script setup lang="ts">
import { nextTick, ref, useTemplateRef, watch } from 'vue'

import { texts } from '../texts/tr'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ name: string | null; isBusy: boolean }>()
const emit = defineEmits<{ rename: [name: string] }>()

const maxNameCharacters = 80

const nameField = useTemplateRef('nameField')
const editedName = ref('')
const isEditing = ref(false)

async function startEditing() {
  editedName.value = props.name ?? ''
  isEditing.value = true
  await nextTick()
  nameField.value?.select()
}

function saveName() {
  if (editedName.value.trim() === props.name) isEditing.value = false
  else emit('rename', editedName.value)
}

// Stays open after a failure: the new name is still in the field.
watch(
  () => props.name,
  () => (isEditing.value = false),
)
</script>

<template>
  <form v-if="isEditing" class="campaignTitle" @submit.prevent="saveName">
    <input
      ref="nameField"
      v-model="editedName"
      required
      pattern=".*\S.*"
      :maxlength="maxNameCharacters"
      :aria-label="texts.name.label"
      :readonly="isBusy"
      @keydown.esc="isEditing = false"
    />
    <button type="submit" :disabled="isBusy">{{ texts.name.save }}</button>
    <button type="button" class="plainButton" :disabled="isBusy" @click="isEditing = false">
      {{ texts.name.reset }}
    </button>
  </form>
  <div v-else class="campaignTitle">
    <h1>{{ name ?? texts.name.unnamed }}</h1>
    <button
      type="button"
      class="plainButton iconButton"
      :aria-label="texts.name.edit"
      :disabled="isBusy"
      @click="startEditing"
    >
      <AppIcon name="pen" />
    </button>
  </div>
</template>

<style scoped>
.campaignTitle {
  display: flex;
  flex: 1 1 20rem;
  gap: 0.5rem 0.875rem;
  align-items: center;
  min-width: 0;
}

form.campaignTitle {
  flex-wrap: wrap;
}

input {
  flex: 1 1 18rem;
  min-width: 0;
  padding: 0;
  border: 0;
  border-bottom: 3px solid var(--accentColor);
  border-radius: 0;
  background: transparent;
  font-size: var(--titleSize);
  font-weight: 800;
  letter-spacing: -0.035em;
  line-height: 1.08;
}
</style>
