<script setup lang="ts">
import { useTheme } from '../composables/useTheme'
import { sendingsAddress, startAddress } from '../services/campaignAddress'
import { texts } from '../texts/tr'
import AppIcon from './AppIcon.vue'
import LlmBadge from './LlmBadge.vue'

defineProps<{ isAtSendings: boolean }>()

const { theme, toggleTheme } = useTheme()
</script>

<template>
  <header class="appHeader">
    <div class="group">
      <a class="logo" :href="startAddress">
        <svg aria-hidden="true" width="38" height="34" viewBox="0 0 38 34">
          <path class="envelope" d="M0 12 38 0v34H0z" />
          <path class="fold" d="M0 12l20 9L38 0" />
        </svg>
        {{ texts.appTitle }}
      </a>
      <nav :aria-label="texts.menu.label">
        <a :href="startAddress" :aria-current="!isAtSendings || undefined">
          {{ texts.menu.campaigns }}
        </a>
        <a :href="sendingsAddress" :aria-current="isAtSendings || undefined">
          {{ texts.menu.sendings }}
        </a>
      </nav>
    </div>
    <div class="group settings">
      <LlmBadge />
      <button
        type="button"
        class="plainButton themeToggle"
        :aria-pressed="theme === 'dark'"
        :aria-label="texts.themes.dark"
        @click="toggleTheme"
      >
        <AppIcon name="theme" />
        {{ texts.themes[theme] }}
      </button>
    </div>
  </header>
</template>

<style scoped>
.appHeader {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 2rem;
  align-items: center;
  justify-content: space-between;
  padding: 0.75rem var(--pagePadding);
  border-bottom: 1px solid var(--ruleColor);
}

.group,
nav {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 1.75rem;
  align-items: center;
}

a {
  display: inline-flex;
  gap: 0.75rem;
  align-items: center;
  min-height: 2.75rem;
  color: inherit;
  font-weight: 500;
  text-decoration: none;
}

a[aria-current] {
  font-weight: 700;
}

.logo {
  margin-right: 0.5rem;
  font-size: 1.5rem;
  font-weight: 800;
  letter-spacing: -0.03em;
}

.envelope {
  fill: var(--accentColor);
}

.fold {
  fill: none;
  stroke: var(--pageColor);
  stroke-width: 1.6;
}

.settings {
  font-size: 0.9375rem;
}
</style>
