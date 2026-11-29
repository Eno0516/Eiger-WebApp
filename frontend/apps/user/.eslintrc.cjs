// features から内部実装を直接 import させないためのパターン（全ファイル共通）
const featureIndexOnly = {
  group: ['../features/*/**', '../../features/*/**'],
  message: 'Import from features must go through the feature index file.',
}

const apiOnlyInHooks = 'API の呼び出しは features/<name>/hooks/ に置き、pages/ や components/ からはそのフックを呼ぶ。'

module.exports = {
  root: true,
  env: { browser: true, es2020: true },
  extends: [
    'eslint:recommended',
    'plugin:@typescript-eslint/recommended',
    'plugin:react-hooks/recommended',
  ],
  ignorePatterns: ['dist', '.eslintrc.cjs'],
  parser: '@typescript-eslint/parser',
  plugins: ['react-refresh'],
  rules: {
    'react-refresh/only-export-components': ['warn', { allowConstantExport: true }],
    'no-restricted-imports': ['error', { patterns: [featureIndexOnly] }],
  },
  overrides: [
    {
      // feature の index.tsx は公開窓口（コンポーネントとフックをまとめて再エクスポートする）なので対象外
      files: ['src/features/*/index.tsx'],
      rules: { 'react-refresh/only-export-components': 'off' },
    },
    {
      // サーバーとのやりとりは features/*/hooks/ だけに集約する
      // （frontend/CLAUDE.md「変更してよい範囲」参照）
      files: ['src/**/*.{ts,tsx}'],
      excludedFiles: ['src/features/*/hooks/**', '**/*.test.{ts,tsx}'],
      rules: {
        'no-restricted-imports': [
          'error',
          {
            paths: [
              { name: '@eiger/gen', message: apiOnlyInHooks },
              { name: '@eiger/shared/api', message: apiOnlyInHooks },
            ],
            patterns: [
              featureIndexOnly,
              // 相対パスでの抜け道も塞ぐ
              { group: ['**/gen/src', '**/gen/src/**', '**/shared/src/api', '**/shared/src/api/**'], message: apiOnlyInHooks },
            ],
          },
        ],
      },
    },
  ],
}
