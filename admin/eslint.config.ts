import { defineConfig } from 'eslint/config'
import js from '@eslint/js'
import globals from 'globals'
import tseslint from 'typescript-eslint'
import pluginVue from 'eslint-plugin-vue'
import json from '@eslint/json'
import css from '@eslint/css'
import prettier from 'eslint-config-prettier'

const codeFiles = ['**/*.{js,mjs,cjs,ts,mts,cts,vue}']

export default defineConfig([
    {
        ignores: ['dist/**', 'components.d.ts', 'auto-imports.d.ts', 'local-icons-auto.ts', 'src/assets/geojson/**']
    },
    // 用展开形式替代嵌套数组，避免 ESLint 10 报 "TypeError: Unexpected array"
    { ...js.configs.recommended, files: codeFiles },
    ...tseslint.configs.recommended,
    // Vue 官方 flat/essential 中有一条全局规则配置，需限定到 .vue，否则会误用于 CSS/JSON
    ...pluginVue.configs['flat/essential'].map((config) => ({ ...config, files: ['**/*.vue'] })),
    {
        files: codeFiles,
        languageOptions: { globals: { ...globals.browser, ...globals.node } },
        rules: {
            'no-undef': 'off',
            'no-unused-vars': 'off',
            '@typescript-eslint/no-unused-expressions': 'off',
            '@typescript-eslint/ban-ts-comment': 'off',
            '@typescript-eslint/no-unused-vars': 'off',
            '@typescript-eslint/no-explicit-any': 'off'
        }
    },
    {
        files: ['**/*.vue'],
        languageOptions: { parserOptions: { parser: tseslint.parser } },
        rules: {
            'vue/multi-word-component-names': 'off',
            // defineModel 会与 props 中的同名字段被误判为重复 key
            'vue/no-dupe-keys': 'off',
            'no-empty': 'off'
        }
    },
    {
        files: ['**/*.json'],
        plugins: { json },
        language: 'json/json',
        extends: ['json/recommended']
    },
    {
        files: ['**/*.jsonc'],
        plugins: { json },
        language: 'json/jsonc',
        extends: ['json/recommended']
    },
    {
        files: ['**/*.json5'],
        plugins: { json },
        language: 'json/json5',
        extends: ['json/recommended']
    },
    {
        files: ['**/*.css'],
        plugins: { css },
        language: 'css/css',
        languageOptions: { tolerant: true },
        extends: ['css/recommended'],
        rules: {
            // Tailwind v4 的 @source / @theme 等指令不是标准 at-rule
            'css/no-invalid-at-rules': 'off'
        }
    },
    // 关闭与 Prettier 冲突的格式类规则，需放在最后
    prettier
])
