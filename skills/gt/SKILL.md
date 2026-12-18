---
name: gt
description: "Operate Gitee repositories, issues, PRs, releases, notifications, gists, account queries, and browser jumps via gt CLI. Use for Gitee tasks; use gt-mode for scope or env-file isolation."
disable-model-invocation: false
metadata:
  grammar: "1"
  host: common
  type: workflow
  risk: medium
  permissions: "process(execute)"
---

# 使用 gt 操作 Gitee

通过本地 `gt` CLI 执行 Gitee 日常操作。涉及命名空间作用域切换、`--env-file` 临时上下文或实时集成测试隔离时，转交 [gt-mode](../gt-mode/SKILL.md)。

## 1. 选路、输出与执行约定

1. 先识别目标资源与仓库上下文；未知子命令、参数或默认值时运行 `gt --help` 或 `gt <command> --help` 核实，不凭记忆拼写参数。
2. **PREFER** 对应领域的高层子命令；**MUST NOT** 在已有高层子命令时直接回退到 `gt api`。
3. `gt api` **ONLY** 用于以下三类场景：
    - 用户明确要求原始 API 响应；
    - 当前缺少对应高层子命令；
    - 需要对比核验后端原始负载与 CLI 行为（例如缺失字段、空数据或格式化差异）。
4. 所有仓库命令均支持 `--repo owner/repo`：原 `-o/-r` 命令组（`issue` 除 `update` 外、`label`、`milestone`、`check`、`notification repo`、`repostats`）同步兼容 `-o/-r` 与自动解析；其余仓库命令（`pr`、`release`、`webhook`、`gitdata`、`repo` 子命令、`issue update`）直接使用 `--repo owner/repo` 并按 `GT_REPO` → Git `origin` → `default_repo` 自动解析；`activity events` 需通过 `[username]`、`--repo` 或 `--org` 明确指定目标源。
5. 需要机器可读结果时使用 `--format json|toon`（或 `--json`）。高频列表命令默认返回紧凑摘要与分页信封（`items`/`count`/`has_more`/`next_page`/`next_cursor`，`--per-page` 上限 `100`）；优先用 `--fields`（仅作用于 `--json`/`--format toon` 结构化输出，文本模式保持人类可读渲染）或 `--compact` 控 Token，仅在需要完整上游字段时使用 `--full`。
6. 优先给出或执行具体命令；答复中说明使用的 `gt` 领域。

## 2. 领域护栏

### 仓库（`repo`）与浏览器跳转（`to`）

- 分支（`branch`）、协作者（`collaborator`）和派生（`fork`）均属 `gt repo` 域。
- 删除仓库 **MUST** 使用受保护的 `gt repo delete`，禁止用原始 API 绕过删库保护；目标仓库存在提交历史时保留交互式仓库名确认。
- 涉及可见性或权限差异时，明确区分平台 API 限制与 CLI 行为。
- 浏览器打开页面统一使用 `gt to`，不自造平台 shell 打开命令：
    - 无参数时优先当前工作树在活动主机上的远端；含 `/` 按 `owner/repo` 解析。
    - 单段目标 **DEFAULT** 解析为用户/组织主页；**ONLY** 在显式传入 `--repo` / `-r` 时才按当前认证用户的仓库解析。

### Issue、标签与里程碑（`issue` / `label` / `milestone`）

- 严格区分仓库标签（`label`）、Issue 标签（`label issue`）、项目标签（`label project`）与企业标签（`label enterprise`）四类作用域，在表述与命令选择中不混用。
- 更新内容使用 `gt issue update`：至少提供 `--title`、`--body` 或 `--body-file` 之一，且 `--body` 与 `--body-file` 互斥。
- 当平台必填字段与旧行为存在差异时，明确提示原因。

### Pull Request 与合并门禁（`pr`）

- 先确认目标仓库与分支上下文；PR 评论与状态流转归属 `gt pr`，不混入 `gt issue`。
- 仓库配置审查或测试门禁时，**MUST NOT** 跳过 CLI 直接要求用户前往网页点击；先检查并按序使用 `gt pr review`、`gt pr test` 或 `gt pr merge --pass-gates` 满足门禁。
- `--force` **ONLY** 在请求方为管理员且显式要求强制通过审查/测试时使用。
- 合并受阻时明确区分三类原因：仓库门禁策略限制、缺少对应门禁能力、CLI 实现缺陷；不把策略拒绝误判为 `merge` 命令故障。

### 发布、搜索、企业、核验与账号查询

- `release`、`webhook`、`search`（`repos`/`issues`/`users`）、`enterprise`（含 `enterprise member`）、`check`、`gitdata`、`repostats` 与 `notification`、`gist`、`user`、`org`、`activity`、`email` 均优先直调对应高层子命令。
- `gitdata`、`check`、`repostats` 属核验型命令，后端返回空数据时如实说明。
- `gist` 与通知等读路径受外部状态或平台可见性限制时，明确区分平台限制与 CLI 缺陷。

## 3. 写操作确认、认证诊断与验收

- 写操作先以 `--dry-run --json` 预览执行计划并读取返回的 `hash` 字段，再携带 `--plan-hash <hash>` 执行真实变更；不匹配时拒绝执行。
- 排查认证状态与凭据来源时运行 `gt auth status`，区分环境变量 `GITEE_TOKEN`（`source: env`）与本地存储凭据（`source: stored`）。
- 命令失败时 **MUST** 区分 CLI 缺陷、缺少高层能力与平台权限/策略/空数据限制；按稳定退出码与实际输出验收（`0` 成功、`1` 运行错误、`2` 参数或校验错误、`130` 取消）。
