# gt

Gitee 命令行工具。

## 安装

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
- `--dry-run`：预览变更命令的执行计划，不产生副作用
- `--yes`：跳过常规交互确认（`repo delete` 在目标仓库存在提交历史时仍需显式确认仓库名）
- `--timeout <duration>`：设置请求与命令超时时长
- `--host <host>` / `--env-file <path>`：指定 Gitee 主机与环境文件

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
