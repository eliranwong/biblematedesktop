# BibleMate 代理

**BibleMate 代理**是 BibleMate AI Desktop 中的统一 AI 工作区（整合并取代了网页版的 Chat、Partner、Agent 与 Studio 模式）。随时可从顶部工具栏的**机器人图标**、左侧抽屉或工具窗格 `+` 菜单打开。

---

## 对研经的影响

无需将经文复制粘贴到缺少上下文的浏览器聊天窗口，**BibleMate 代理**直接在您的 `~/biblemate/` 研经目录内运行：
- **免额外 API 密钥**：直接使用您本机已登录的 AI CLI（`agy`、`claude`、`grok`、`codex`）。
- **可点击经文的回复**：AI 回复中的每处经文引用均可点击，直接在圣经窗格打开。
- **感知工作区**：代理能读写 `~/biblemate/` 中的 Markdown 研经文件、应用 BibleMate 的角色与技能，并将 AI 推理与即时本地数据库查询结合。

---

## 支持的本地 CLI

BibleMate 代理会自动从 `PATH` 与常见安装路径（`~/.local/bin`、`~/.grok/bin`、`/opt/homebrew/bin`、`/usr/local/bin`、`~/.nvm`）检测已登录的 CLI：

| CLI | 名称 | 工作区文件夹 |
|---|---|---|
| `agy` | **Antigravity** | `~/biblemate/.agents` |
| `claude` | **Claude Code** | `~/biblemate/.claude` |
| `grok` | **Grok Build** | `~/biblemate/.grok` |
| `codex` | **Codex** | `~/biblemate/.codex` |

未安装或不可用的 CLI 会显示为禁用状态。

### 安装与登录

在终端中安装并登录以下任一 CLI，然后重启 BibleMate AI Desktop（或重新打开**代理**标签页）即可自动检测：

- **Antigravity (`agy`)**
  - **下载**：[antigravity.google/download](https://antigravity.google/download)（该页面提供不同平台的下载选项，请注意选择 **CLI** 版本）。
  - **登录**：在终端运行 `agy`，按提示完成登录验证。
- **Claude Code (`claude`)**
  - **下载**：[code.claude.com/docs/en/quickstart](https://code.claude.com/docs/en/quickstart)
  - **登录**：安装后在终端运行 `claude`，按交互提示完成登录流程。
- **Grok Build (`grok`)**
  - **下载**：[grok.com/news/grok-build-cli](https://grok.com/news/grok-build-cli)
  - **登录**：安装后在终端运行 `grok`，按提示完成登录验证。
- **Codex (`codex`)**
  - **下载**：[learn.chatgpt.com/docs/codex/cli#getting-started](https://learn.chatgpt.com/docs/codex/cli#getting-started)
  - **登录**：安装后在终端运行 `codex`，按提示完成登录流程。

---

## 角色、技能与斜线命令（`/`）

- **角色（Personas）与技能（Skills）**：按需要切换**角色**与**技能**选择器以引导代理的研经视角；选项会从该 CLI 位于 `~/biblemate/` 的工作区文件夹动态加载，并支持输入筛选。
- **斜线命令自动补全（`/`）**：在输入框输入 `/` 会打开可滚动菜单，列出该 CLI 工作区内的所有本地查询、技能与命令文件。使用`向上／向下键`浏览，按 `Tab` 或 `Enter` 插入。
- **新对话**：清除当前 CLI 会话并开启全新对话。

---

## 实时执行面板与工作区文件

当 CLI 运行时，三个可折叠面板会实时流式输出进度，并在回合结束时自动收起（随时可重新展开）：
1. **思考独白（Thinking Monologue）**：实时推理流（来自 Antigravity 的对话记录、Grok 的消息流或 Codex 的推理摘要）。
2. **工具执行（Tool Execution）**：实时工具调用与子代理规划步骤。
3. **系统日志（System Log）**：CLI 执行状态与诊断日志。

### 交互链接与工作区浏览器
- **经文链接**：点击代理回复中的任意经文引用（例如 `Psalm 121:3–4`），即会在圣经窗格打开。
- **文件与网页链接**：相对路径文件链接会从 `~/biblemate/` 解析并在内置工作区文件查看／编辑器打开；外部网址则在默认浏览器打开。
- **工作区文件夹浏览器**：点击**文件夹**按钮即可浏览 `~/biblemate/` 研经文件、阅读或编辑 Markdown，或导出文件。

---

## 引用文字与经文

- **引用高亮文字**：在圣经窗格、研经工具、代理回复或输入框中选中任意文字，点击**引用高亮内容**（或从单节右键菜单／搜索结果选择**在代理中引用**）。
- **引用本节经文**：将当前选中的圣经经文插入提示词。
- 引用的片段会在发送前以可移除的标签显示于输入框上方。

---

## 即时本地查询（无需启动 AI CLI）

对话下方的快捷按钮——或输入对应的 `/` 命令——会立即查询您本地的 `~/biblemate/data/` 数据库，完全不消耗 AI CLI 配额：

| 命令 | 示例 | 动作 |
|---|---|---|
| `/bible` | `/bible NET John 3:16` | 加载圣经经文 |
| `/commentary` | `/commentary AIC John 3:16` | 加载注释条目 |
| `/lexicon` | `/lexicon BDB H430` | 加载原文词典条目 |
| `/search` | `/search NET love` | 搜索圣经经文 |
| `/summary` | `/summary John 3` | 加载整章摘要 |
| `/analysis` | `/analysis John` | 加载书卷分析 |
| `/testimony` | `/testimony faith` | 列出或搜索本地见证 |

任何非上述本地查询的提示词，均会通过您选定的 AI CLI 流式执行。

---

## 快捷键

- `Ctrl + S` / `Cmd + S`：发送提示词
- `Ctrl + Enter` / `Cmd + Enter`：发送提示词

---

## 远程代理服务器（可选替代方案）

如果您不想在这台电脑安装本地 AI CLI，或希望多台电脑共用同一台主力工作站／云服务器，BibleMate AI Desktop 支持改用 **BibleMate 远程代理服务器**（`biblemate-server`）：

1. 打开 **设置 → BibleMate 代理**，将模式由 **本机 CLI** 切换为 **远程代理服务器**。
2. 填入 **远程代理服务器网址**（例如 `http://192.168.1.50:33356` 或 `https://...`）与 **远程代理令牌（可选）**，然后点击**保存**。
3. 打开 **BibleMate 代理** 面板，即可直接加载并实时流式使用远程服务器上已登录的 CLI、角色设定（Personas）与技能（Skills）。

👉 **详细搭建教程：** [远程代理服务器设置指南](remote_agent_server.md)
