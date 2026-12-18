import {
  CacheStrategy,
  defineConfig,
  EngineeringRuleId,
  recommendedPreset,
  RuleSeverity,
} from 'agentlint'

const sourceFiles = '**/*.go'
const testFiles = '**/*_test.go'

const documentationRoots = '**/.{agents,claude,codex,gemini,github}'

const sharedStrictRules = {
  [EngineeringRuleId.NoDuplicateCode]: RuleSeverity.Error,
  [EngineeringRuleId.NoDuplicateFunction]: RuleSeverity.Error,
  [EngineeringRuleId.NoHotFile]: RuleSeverity.Error,
  [EngineeringRuleId.NoHighFanoutBarrelImport]: RuleSeverity.Off,
  [EngineeringRuleId.NoDeprecatedThirdPartySyntax]: RuleSeverity.Error,
}

export default defineConfig([
  {
    ignore: {
      inheritGitignore: true,
    },
    cache: {
      enabled: true,
      strategy: CacheStrategy.Content,
    },
    // 默认测试角色不识别 Go 的 _test.go；声明后重复规则才会把测试与生产代码分开比较。
    fileRoles: {
      test: [testFiles],
    },
  },
  ...[
    [EngineeringRuleId.MarkdownSyntax, '**/*.[mM][dD]'],
    [EngineeringRuleId.SkillSyntax, '**/SKILL.md'],
    [EngineeringRuleId.CodexPluginAssets, '**/.codex-plugin/plugin.json'],
  ].map(([ruleId, pattern]) => ({
    files: [pattern, `${documentationRoots}/${pattern}`],
    rules: { [ruleId]: RuleSeverity.Error },
  })),
  {
    languagePlugins: ['@agentlint/language-go'],
    extends: [recommendedPreset],
    files: [sourceFiles],
    ignores: [testFiles],
    rules: {
      ...sharedStrictRules,
      [EngineeringRuleId.NoHardcoding]: RuleSeverity.Error,
    },
  },
  {
    languagePlugins: ['@agentlint/language-go'],
    extends: [recommendedPreset],
    files: [testFiles],
    rules: {
      ...sharedStrictRules,
      [EngineeringRuleId.NoHardcoding]: RuleSeverity.Off,
      // 测试里 6 行级的准备与断言片段重复信号弱；放宽到 10 行，仍拦截成段复制的测试流程。
      [EngineeringRuleId.NoDuplicateCode]: [RuleSeverity.Error, { minLines: 10 }],
    },
  },
  {
    languagePlugins: ['@agentlint/language-go'],
    rules: {
      [EngineeringRuleId.NoOversizedChangeSet]: RuleSeverity.Error,
      [EngineeringRuleId.StructureLimits]: [RuleSeverity.Error, {
        include: [sourceFiles, testFiles],
      }],
    },
  },
])
