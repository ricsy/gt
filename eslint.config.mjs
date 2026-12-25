import antfu from '@antfu/eslint-config'

export default antfu({
  ignores: [
    '**/*.toml',
    'scripts/{repo-dependencies,repo-lint,run-vitest-target}.mjs',
  ],
  typescript: true,
  markdown: true,
  stylistic: {
    quotes: 'single',
    semi: false,
  },
  rules: {
    'no-console': 'off',
    'node/prefer-global/process': 'off',
    'node/prefer-global/buffer': 'off',
    'perfectionist/sort-imports': ['error', {
      newlinesBetween: 0,
    }],
    'style/object-curly-newline': ['error', {
      ExportDeclaration: {
        consistent: true,
        minProperties: 5,
        multiline: false,
      },
      ImportDeclaration: {
        consistent: true,
        minProperties: 5,
        multiline: false,
      },
    }],
    // 避免混合使用 node:test 与 Vitest 的项目在 --fix 模式下把 node:test 静默改写成 vitest 导致测试损坏。
    'test/consistent-test-it': 'off',
    'test/no-import-node-test': 'off',
    'ts/no-require-imports': 'off',
    'unicorn/prefer-node-protocol': 'off',
  },
}).override('antfu/sort/package-json', (config) => {
  const sortKeys = config.rules['jsonc/sort-keys']
  return {
    ...config,
    rules: {
      ...config.rules,
      'jsonc/sort-keys': [
        ...sortKeys,
        {
          order: { type: 'asc' },
          pathPattern: '^scripts$',
        },
      ],
    },
  }
})
