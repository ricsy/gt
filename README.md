# gt

Gitee 命令行工具。

## 安装

通过 Go 工具链安装或从源码编译需要 `Go 1.26+`。

### 使用 go install

```bash
go install github.com/ricsy/gt@latest
```

安装后需要将 `~/go/bin` 添加到 PATH：

```bash
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc && source ~/.zshrc
```

验证安装：

```bash
gt --version
```

### 从源码编译

```bash
git clone https://github.com/ricsy/gt.git
cd gt
go build -o gt .
```

### 下载预编译版本

从 [GitHub Releases](https://github.com/ricsy/gt/releases) 下载对应平台的二进制文件。

## 配置

Gitee API Token 可从 [Gitee 个人设置](https://gitee.com/profile/personal_access_tokens) 生成。

设置环境变量：

```bash
export GITEE_TOKEN="your_token_here"
```

也可以基于仓库提供的 `.env.example` 创建本地环境文件，再通过 `--env-file` 或 `GT_ENV_FILE` 临时加载：

```bash
cp .env.example .env.local
gt --env-file .env.local repo list
```

或首次使用配置访问令牌：

```bash
gt auth login
```

## 全局选项

所有命令均支持以下全局选项：

- `--format text|json|toon` / `--json`：切换输出格式（默认 `text`）
- `--dry-run`：预览变更命令的执行计划（`--dry-run --json` 返回 `hash` 字段），不产生副作用
- `--plan-hash <hash>`：传入前序 `--dry-run --json` 返回的 `hash` 值，确认真实变更未偏离预览计划
- `--yes`：跳过常规交互确认（`repo delete` 在目标仓库存在提交历史时仍需显式确认仓库名）
- `--timeout <duration>`：设置请求与命令超时时长
- `--host <host>` / `--env-file <path>`：指定 Gitee 主机与环境文件

## 仓库定位、结构化输出与安全执行

### 统一仓库定位

所有仓库命令均支持 `--repo owner/repo`：

- 原使用 `-o <owner> -r <repo>` 的命令组（`issue` 除 `update` 外、`label`、`milestone`、`check`、`notification repo`、`repostats`）同步兼容 `-o/-r` 与自动解析
- 其余仓库命令（`pr`、`release`、`webhook`、`gitdata`、`repo` 子命令、`issue update`）直接使用 `--repo owner/repo` 并支持自动解析
- `activity events` 需通过 `[username]`、`--repo` 或 `--org` 明确指定目标源，不自动回落到当前仓库

支持自动解析的命令未显式传入仓库参数时，按以下顺序解析：

1. 命令参数（`--repo` 或兼容命令的 `-o -r`）
2. `GT_REPO` 环境变量
3. 当前 Git 工作树的 `origin` 远端（需匹配当前主机）
4. `default_repo` 配置

### 结构化输出与 Token 控制

配合 `--format json|toon`（或 `--json`）使用时，高频列表命令默认返回紧凑摘要与分页信封（`items`、`count`、`has_more`、`next_page` / `next_cursor`），分页 `--per-page` 上限为 `100`，减少脚本与 Agent 上下文冗余：

- `--fields <f1,f2,...>`：仅保留指定顶层字段（仅影响 `--json` / `--format toon` 结构化输出，文本模式保持人类可读渲染；列表信封自动保留分页元信息）
- `--compact`：省略可选描述与 URL，进一步压缩输出体积
- `--full`：返回完整上游字段而非默认紧凑摘要（与 `--compact` 互斥）

### 安全变更确认与退出码

变更类命令支持先以 `--dry-run --json` 预览执行计划并读取返回的 `hash` 字段，再携带 `--plan-hash <hash>` 执行真实变更；计划哈希不匹配时拒绝执行且不产生副作用。

命令退出码保持稳定语义：

| 退出码 | 含义 |
| --- | --- |
| `0` | 执行成功 |
| `1` | 运行期错误（API、网络、认证或系统错误） |
| `2` | 参数或校验错误（含 `--plan-hash` 不匹配） |
| `130` | 操作被取消（中断信号） |

## 本地验证

常用仓库级验证命令：

```bash
go test ./...
pnpm run test:scripts
pnpm run api:diff
pnpm run check:opentest
pnpm run check:version
```

## 插件与 Skills

仓库根目录内置多宿主插件清单（`.codex-plugin/plugin.json`、`.claude-plugin/plugin.json`、`.gemini-plugin/plugin.json`、`cordis.patch.yml`）与共享技能目录 `skills/`（包含 `gt` 与 `gt-mode`）。

在 Codex 中从 GitHub 仓库来源安装：

```bash
codex plugin marketplace add ricsy/one-hive
codex plugin add gitee@one-hive
```

卸载插件：

```bash
codex plugin remove gitee@one-hive
```

查看已加载的 marketplace 和插件：

```bash
codex plugin marketplace list --json
codex plugin list --json
```
