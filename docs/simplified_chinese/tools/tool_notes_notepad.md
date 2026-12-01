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

可选用您自己的 Google Drive OAuth 凭据在多台设备间同步 `~/biblemate/notes/`。Google 需要 OAuth 2.0 **客户端 ID（Client ID）**与**客户端密钥（Client Secret）**，BibleMate AI Desktop 才能登录您的 Google 账号并将笔记私密保存在您的 Google Drive 应用专用文件夹中。

### 如何创建 Google 客户端 ID 与客户端密钥

1. **创建 Google Cloud 项目**
   - 打开 [Google Cloud Console](https://console.cloud.google.com/) 并使用您的 Google 账号登录。
   - 点击页面顶部的项目选择器，然后点击**新建项目（New Project）**。
   - 输入项目名称（例如 `BibleMate Notes`），点击**创建（Create）**，并确认顶部已选中该新项目。
2. **启用 Google Drive API**
   - 打开左侧菜单 **API 和服务 → 库（APIs & Services → Library）**（或在顶部搜索栏直接搜索）。
   - 搜索 **Google Drive API**，点选后点击**启用（Enable）**。
3. **配置 OAuth 同意屏幕**
   - 打开 **API 和服务 → OAuth 同意屏幕（OAuth consent screen）**（或新版控制台中的 **Google Auth Platform**）。
   - 点击**开始（Get Started）**（或选择**外部（External）**并点击**创建**），填写**应用名称**（例如 `BibleMate Notes`），并在**用户支持电子邮件**与**开发者联系信息**填入您的 Google 邮箱。
   - 在**目标受众（Audience）**或**测试用户（Test users）**中保持**测试中（Testing）**状态，点击 **+ 添加用户（Add Users）**并加入您自己的 Google 邮箱。*（保持测试状态即可直接供个人账号登录，无需提交 Google 公开审核。）*
   - *（可选）*若您在**数据访问权限 / 范围（Data Access / Scopes）**手动添加权限范围，请加入 `https://www.googleapis.com/auth/drive.appdata`。
4. **创建并复制客户端 ID 与客户端密钥**
   - 打开 **API 和服务 → 凭据（Credentials）**（或 **Google Auth Platform → 客户端 / Clients**）。
   - 点击 **+ 创建凭据 → OAuth 客户端 ID**（或 **创建客户端 / Create client**）。
   - 将**应用类型**设为**桌面应用（Desktop app）**（推荐——无需手动配置重定向 URI）。
     - *（若选择**Web 应用**，请在**已获授权的重定向 URI** 中添加 `http://127.0.0.1:33355/auth`。）*
   - 输入名称（例如 `BibleMate Desktop`）并点击**创建（Create）**。
   - 在弹出的窗口中复制 **客户端 ID（Client ID）** 与 **客户端密钥（Client secret）**。*（日后随时可在**凭据 / 客户端**页面点击该客户端名称重新查看。）*

### 在 BibleMate AI Desktop 中填入凭据并连接

1. 打开 BibleMate AI Desktop 的**设置**，将上述值分别粘贴到 **Google 客户端 ID** 与 **Google 客户端密钥** 后保存。*（也可在 `~/biblemate/biblematedesktop.json` 或 `~/biblemate/biblemateweb.config` 中填写 `google_client_id` 与 `google_client_secret`；`google_redirect_uri` 留空即可，默认使用 `http://127.0.0.1:33355/auth`。）*
2. 在**笔记**中点击**连接 Google Drive**（或**同步**按钮），在浏览器中登录 Google 并授予权限。
3. 随时点击**立即同步**（或在保存笔记后自动执行后台同步）。
4. **安全的冲突处理**：若本地与云端在同步前各自被修改，BibleMate 会将冲突副本保存于 `~/biblemate/notes/conflicts/`，绝不覆盖您的心血。

---

## `.zip` 备份与导入

- **导出笔记 Zip**：通过系统原生保存对话框将整个 `~/biblemate/notes/` 文件夹打包为 `.zip` 备份。
- **导入笔记归档**：从 `.zip` 备份文件还原或合并笔记。
