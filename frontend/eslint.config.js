import prettierConfig from 'eslint-config-prettier'
import vuePlugin from 'eslint-plugin-vue'
import { defineConfig, globalIgnores } from 'eslint/config'
import tseslint from 'typescript-eslint'

export default defineConfig(
  globalIgnores(['dist']),
  tseslint.configs.recommended,
  vuePlugin.configs['flat/recommended'],
  { files: ['**/*.vue'], languageOptions: { parserOptions: { parser: tseslint.parser } } },
  { rules: { camelcase: 'error', 'no-undef': 'off' } },
  prettierConfig,
)
