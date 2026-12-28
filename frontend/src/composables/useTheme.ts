import { ref, watchEffect } from 'vue'

export type Theme = 'light' | 'dark'

const themeKey = 'theme'

/** Light until the marketer chooses. The choice stays in the browser. */
export function useTheme() {
  const theme = ref<Theme>(localStorage.getItem(themeKey) === 'dark' ? 'dark' : 'light')

  watchEffect(() => {
    // The colors of style.css follow this attribute.
    document.documentElement.dataset.theme = theme.value
    localStorage.setItem(themeKey, theme.value)
  })

  function toggleTheme() {
    theme.value = theme.value === 'light' ? 'dark' : 'light'
  }

  return { theme, toggleTheme }
}
