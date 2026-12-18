---
name: gt-mode
description: "Manage gt repository namespace scope and temporary env-file context. Use when switching personal vs org scope, preventing cross-namespace mistakes, or isolating live tests via --env-file."
disable-model-invocation: false
metadata:
  grammar: "1"
  host: common
  type: workflow
  risk: medium
  permissions: "process(execute)"
---

# 管理 gt 作用域与临时环境

控制 `gt` 的命名空间锁定与临时执行上下文，避免个人仓库与组织仓库间误操作。常规 Gitee 资源操作交由 [gt](../gt/SKILL.md)。

## 1. 选择隔离方式

先区分需求是持久作用域切换还是临时上下文覆盖；具体子命令与标志以 `gt repo mode --help` 与 `gt --help` 为准。

| 场景 | 推荐机制 |
| --- | --- |
| 长期锁定当前环境仅操作个人或指定组织命名空间 | `gt repo mode personal` / `gt repo mode org <namespace>` |
| 退出命名空间锁定、恢复中性行为 | `gt repo mode clear` |
| 一次性命令、临时账号切换、CI 或实时集成测试 | `gt --env-file <path>` 或 `GT_ENV_FILE`（结合 `GT_REPO_SCOPE_MODE` / `GT_REPO_SCOPE_NAMESPACE`） |

## 2. 执行与安全护栏

1. 为防止个人与组织仓库误操作切换模式前，**MUST** 与用户显式确认目标模式为 `personal`、`org`（及目标 `<namespace>`）还是 `none`。
2. 临时测试、CI 与一次性远端验证 **PREFER** `--env-file` / `GT_ENV_FILE`，**MUST NOT** 为临时验证改写本地持久化配置。
3. 执行实时集成测试时，核对是否应在环境文件中提供 `GT_INTEGRATION_TESTS`、`GT_TEST_OWNER`、`GT_TEST_REPO` 与 `GT_TEST_PR_BASE`。
4. 环境示例、测试夹具与工作流文档 **MUST NOT** 硬编码个人账号、私有仓库或私有组织名；需要稳定示例命名空间时 **PREFER** 官方公开标识 `gitee`。

## 3. 核验状态

变更持久作用域后运行 `gt repo mode show` 核对当前生效模式与命名空间；退出锁定后确认已恢复中性状态。
