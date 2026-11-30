# 笔记、笔记本与 Google Drive 同步

**BibleMate AI Desktop** 对您的个人研经笔记采用**本地优先（Local-First）**设计：每条笔记都以标准 **Markdown（`.md`）** 文件存储在您电脑上的 `~/biblemate/notes/`，并可选用 Google Drive 双向同步与 `.zip` 备份归档。

---

## 对研经的影响

您的亮光、讲道大纲与灵修笔记完全属于您自己：
- **持久通用的纯 Markdown 格式**：即使在 BibleMate 之外，您的笔记依然是干净的 `.md` 文件，方便阅读、搜索或备份。
- **支持经文自动链接**：笔记中写下的任意经文出处（例如 `John 3:16` 或 `Rom 8:28`）在预览模式下会自动成为可点击链接，助您建立个性化的跨经文研经库。

---

## 笔记（`Notes`）与笔记本（`Notepad`）

### 单节、整章与书卷笔记（`Notes`）
- **三种范围**：在当前经文的**单节**、**整章**与**书卷**笔记之间无缝切换。
- **笔记标记**：已有笔记的经节与书卷会在圣经阅读器中显示图标标记。
- **搜索全部笔记**：搜索 `~/biblemate/notes/` 内的所有笔记文件，并直接跳转至对应经文。
- **实时经文链接**：预览模式下的经文链接点击后会在圣经窗格打开。

### 全局笔记本（`Notepad`）
- 常驻的通用 Markdown 草稿本（`notepad.md`），适合整理讲道大纲、祷告事项、主题研究或粘贴 BibleMate 代理的回复。

---

## Google Drive 双向同步

可选用您自己的 Google Drive OAuth 凭据在多台设备间同步 `~/biblemate/notes/`：
1. 打开**设置 → 笔记／同步**（或笔记工具栏的**同步**按钮）。
2. 在 `~/biblemate/biblematedesktop.json`（或 `~/biblemate/biblemateweb.config`）填入 `google_client_id`、`google_client_secret` 与 `google_redirect_uri`。
3. 点击**连接 Google Drive** 通过 OAuth2 完成授权。
4. 随时点击**立即同步**（或在保存笔记后自动执行后台同步）。
5. **安全的冲突处理**：若本地与云端在同步前各自被修改，BibleMate 会将冲突副本保存于 `~/biblemate/notes/conflicts/`，绝不覆盖您的心血。

---

## `.zip` 备份与导入

- **导出笔记 Zip**：通过系统原生保存对话框将整个 `~/biblemate/notes/` 文件夹打包为 `.zip` 备份。
- **导入笔记归档**：从 `.zip` 备份文件还原或合并笔记。
