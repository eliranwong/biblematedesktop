# 快速入门与数据库配置

**BibleMate AI Desktop** 是一款原生、本地优先的桌面应用程序。与需要单独安装服务器的网页版或 Python 环境不同，BibleMate AI Desktop 会在启动时自动检查并准备好所需的数据库，安装完成后即可完全离线使用。

---

## 自动数据库配置工作原理

每次启动时（当设置中的**启动时检查数据库更新**开启时）：

1. **自动检查**：BibleMate AI Desktop 会检查 `~/biblemate/data/`（或您在设置中指定的自定义文件夹），并将已安装文件与 GitHub 发布清单进行比对。
2. **下载与解压**：
   - 自动下载并解压缺失的圣经数据库、注释模块、原文词典、广播播放列表、默认圣经语音（`NET`、`AHGB`、`BHS5`、`OGNT`）以及代理工作区。
   - 新压缩包会先安全解压，再替换旧文件。
   - 更新代理工作区时，您的个人**笔记**（`~/biblemate/notes/`）、**设置**（`~/biblemate/biblematedesktop.json`）与自定义 **`data_custom/`** 文件夹都会完整保留。
3. **已有用户免重复下载**：若您此前已安装过 `biblemateweb` 或 `UniqueBible`，在没有 `.installed_manifest.json` 的情况下，BibleMate AI Desktop 会自动识别并记录已有文件，不会重复下载。
4. **离线模式**：若无法连接至 GitHub 且本地数据库已存在，应用程序会直接使用本地文件正常启动。
5. **自定义文件夹**：启动时会自动创建 `~/biblemate/data_custom/` 下的子目录，方便您随时放入自定义模块。

您随时可在**设置 → 检查数据库更新**手动执行检查，或通过**设置 → 更多圣经语音**下载其他译本的语音。

---

## 目录结构（`~/biblemate/`）

默认情况下，BibleMate AI Desktop 将所有数据、笔记与设置存储在 `~/biblemate/`：

| 路径 | 用途 |
|---|---|
| `~/biblemate/data/` | 核心 SQLite 数据库（`.bible`、`.clause`、`.commentary`、`.lexicon`、`.book`、`morphology.sqlite`、`images.sqlite`、`vectors/*.db`、`audio/`、`podcast/`） |
| `~/biblemate/data_custom/` | 您自定义的圣经、注释、参考书、子句与音频文件 |
| `~/biblemate/notes/` | 本地优先的 Markdown 单节、整章、书卷笔记与全局 `notepad.md`（`notes/conflicts/` 存放同步冲突备份） |
| `~/biblemate/biblematedesktop.json` | 桌面应用程序偏好设置、书签、阅读历史、经文高亮标记、读经计划进度、布局状态与 Google Drive 凭据 |
| `~/biblemate/.installed_manifest.json` | 记录已安装的 GitHub 数据库版本，用于增量更新 |
| `~/biblemate/biblemateweb.config` | 共享网页设置（仅当 `biblematedesktop.json` 中的两个 Google 字段为空时，才会读取此处的凭据） |

---

## 研经入门第一步

1. **打开经文**：点击顶部工具栏的**书卷／章／节**选择器（或在**快速搜索**框输入 `John 3:16` 或 `约 3:16` 后按 `Enter`）。
2. **打开平行译本或研经工具**：使用右侧的**工具窗格**（切换标签页、点击 `+` 或左侧抽屉菜单），打开**圣经注释**、**经文串珠**、**单词形态学分析**或第二部圣经译本。
3. **悬停查看原文**：将圣经窗格切换为 `AHGB-Int`、`AHGB`、`AHGB-Par`、`AHGB-Dis` 或 `AHGB-Lin`，将鼠标悬停在任意希伯来文或希腊文单词上方，即可查看语法解析、Strong's 编号、词义与发音音频。
4. **撰写本地笔记**：在工具窗格打开**笔记**，使用 Markdown 记录单节、整章或书卷心得，内含的经文引用会自动成为可点击链接。

---

## 可选：启用语义搜索

语义搜索使用存储在 `~/biblemate/data/vectors/*.db` 的本地向量嵌入，按*语义*而非仅靠关键词对经文与研经条目进行排序。启用步骤：

1. 安装 [Ollama](https://ollama.com/download)。
2. 拉取多语言嵌入模型：
   ```bash
   ollama pull paraphrase-multilingual
   ```
3. 在**经文**、**字典**、**百科全书**、**主题**、**人物**、**地点**、**应许**、**平行经文**或**名字**中进行语义搜索时，请确保 Ollama 正在运行。

---

## 可选：启用 BibleMate 代理

**BibleMate 代理**直接集成您本机已登录的 AI CLI：
- **Antigravity**（`agy`）
- **Claude Code**（`claude`）
- **Grok Build**（`grok`）
- **Codex**（`codex`）

只需在终端安装并登录上述任一 CLI，BibleMate AI Desktop 会自动从 `PATH` 及常见路径（`~/.local/bin`、`~/.grok/bin`、`/opt/homebrew/bin`、`/usr/local/bin`、`~/.nvm`）检测，无需在 BibleMate 内额外配置 API 密钥。
