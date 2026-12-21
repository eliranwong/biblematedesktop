# BibleMate AI Desktop 简体中文文档

**BibleMate AI Desktop**（`BibleMateAI` / `BibleMateAI.app`）的完整文档 —— 一款基于 Go（Wails v2）与 Vue 3 + Quasar 构建的原生、本地优先、AI 驱动圣经研读桌面应用程序。

概览与下载链接请参阅[主 README](../../README.md)。

> [!IMPORTANT]
> **BibleMate AI Desktop** 的核心优势在于**研经资源的深度集成**：从任意经文、整章或书卷出发，只需一次点击即可前往圣经译本、希伯来文／希腊文原文文本、形态学分析、原文词典、30 多部经典圣经注释、经文串珠、地图、人物关系图、本地优先 Markdown 笔记、原生 `.docx`/`.xlsx`/`.png` 导出，以及本地 AI CLI 代理。

---

## 从何开始

| 我想要... | 请前往 |
|---|---|
| 安装、配置数据库并学习基础操作 | [基础教程](basics/README.md) |
| 了解双窗格、标签页与多工具工作区 | [界面与工作区](layout/README.md) |
| 阅读圣经译本与原文模式（`AHGB`–`AHGB-Lin`） | [圣经与原文](bibles/README.md) |
| 使用注释、经文串珠、形态学、语音或笔记 | [研经工具](tools/README.md) |
| 搜索经文（字面／正则／语义）、词典、地图或家族图谱 | [搜索与参考](search/README.md) |
| 在 BibleMate 中使用本地 AI CLI（`agy`、`claude`、`grok`、`codex`） | [BibleMate 代理](agents/README.md) |
| 添加自定义资源、使用 `biblemate://` 深度链接或启用本地 HTTP API | [集成与 API](integrations/README.md) |
| 调整偏好设置与 `~/biblemate/biblematedesktop.json` | [设置参考](settings/README.md) |
| 从源码构建、运行测试、签名或参与贡献 | [开发指南](development/README.md) |

---

## 用户指南

### [基础教程](basics/README.md)
- [快速入门与数据库配置](basics/getting_started.md) — 首次启动、GitHub 数据库自动同步、离线模式、目录结构、Ollama 语义搜索与本地 AI 代理
- [导航、快速搜索与快捷键](basics/navigation_and_shortcuts.md) — 工具栏、快速搜索跳转框、后退／前进（`Alt+Left`/`Alt+Right`）、书签、阅读历史、分享链接与二维码
- [语言、字体与外观](basics/languages_and_fonts.md) — 英文／繁体中文／简体中文界面、字体缩放、希伯来文与希腊文字体、深色模式、主题配色
- [常见问题 FAQ 与故障排除](basics/faq.md) — macOS Gatekeeper、数据库更新、离线使用、语义搜索与代理检测

### [界面与工作区](layout/README.md)
- 可调整大小的雙窗格分隔线、仅圣经／双窗格／仅工具布局、左侧抽屉菜单、圣经与工具标签页、独立窗格同步，以及**多工具工作区**（1–5 栏、高度缩放、内置与自定义预设布局）

### [圣经与原文](bibles/README.md)
- [圣经译本与阅读器功能](bibles/bible_translations.md) — 连贯段落、标题、诗体缩进、红字标注、脚注、次经／新约书卷列表、经文高亮标记、右键菜单与导出
- [原文圣经模式（`AHGB`、`AHGB-Int`、`AHGB-Par`、`AHGB-Dis`、`AHGB-Lin`）](bibles/original_language_bibles.md) — 原文阅读、逐字直译、原文平行、语篇分析与语言学模式，悬停提示、发音音频与双向联动高亮

### [研经工具](tools/README.md)
- [圣经注释](tools/tool_commentary.md) — 30+ 经典注释书、AI 注释、常用栏、直接语法、可点击经文与脚注
- [书卷分析](tools/tool_analysis.md) — 66 卷书十段结构分析
- [整章摘要](tools/tool_summary.md) — 简洁的 AI 整章概览与章节导航
- [经文串珠](tools/tool_xrefs.md) — ScrollMapper 串珠展开与书卷／章节分布柱状图（支持 PNG 导出）
- [经文宝库 (TSKe)](tools/tool_treasury.md) — 经典逐词经文串珠与人物／地点／Strong's 链接
- [单词形态学分析](tools/tool_morphology.md) — 希伯来文／希腊文逐词语法解析卡、词性筛选与词典链接
- [索引与词汇表](tools/tool_indexes.md) — 书卷、整章与单节索引、人物关系图、整章地图与 `1x` 孤例词／`2-3x` 罕见词标记
- [整章与单节译本对照](tools/tool_comparison.md) — 固定表头整章对照（支持中英文逐词差异高亮）与最多 6 译本单节对照
- [圣经语音与广播](tools/tool_audio_podcast.md) — 数字排序章节语音、BHS5/OGNT 逐词播放、倍速／循环与 `.m3u` 广播
- [时间轴、时序、读经计划与参考书](tools/tool_timelines_chronology_reading.md) — 交互式 SVG 时间轴、BCE/CE 圣经时序、365 天读经计划与 `.book` 参考书库
- [笔记、笔记本与同步](tools/tool_notes_notepad.md) — 本地优先 Markdown 笔记、全局笔记本、实时经文链接、Google Drive 双向同步与 `.zip` 备份
- [词汇查询与离线发音（TTS）](tools/tool_word_lookup.md) — 离线英文（WordNet）与中文（萌典／CC-CEDICT）查词、口音设置、各平台 TTS 设置（macOS／Windows／Linux／手机）与故障排查

### [搜索与参考](search/README.md)
- [圣经经文搜索](search/verse_search.md) — 字面、正则表达式与语义搜索（Ollama）、范围前缀、研经代码、分布图、词汇差异对比与导出
- [研经与参考资料搜索](search/study_and_reference_search.md) — 应许、平行经文、主题、字典、百科全书、原文词典、人物、地点、名字（2,619+）、关系图谱、地图与旅程地图

### [BibleMate 代理](agents/README.md)
- 集成 `agy`、`claude`、`grok`、`codex` 的统一 AI 工作区，支持角色（Personas）、技能（Skills）、`/` 斜线命令、引用经文、实时思考／工具／系统面板、工作区文件编辑器与即时本地查询

### [集成与 API](integrations/README.md)
- [资源集成概览](integrations/README.md) — 右键菜单、资源地图与一键跨工具工作流
- [自定义资源（`~/biblemate/data_custom/`）](integrations/custom_resources.md) — 添加自定义圣经、注释、参考书、子句与音频
- [深度链接（`biblemate://`）与本地 HTTP API](integrations/deep_links_and_local_api.md) — 深度链接参数、二维码、单实例路由、REST 端点（`127.0.0.1:33355`）

### [设置参考](settings/README.md)
- 设置对话框所有选项、应用内更新与 `~/biblemate/biblematedesktop.json` 完整说明

---

## 开发者指南

### [开发指南](development/README.md)
- [系统架构](development/architecture.md) — Go（Wails v2）+ Vue 3 + Quasar + Pinia、媒体服务器与资源中间件、纯 Go SQLite 与导出器、单实例与自动更新
- [项目结构](development/project_structure.md) — 后端（`main.go`、`app.go`、`internal/*`）与前端（`src/*`）目录结构
- [数据访问、绑定与扩展](development/data_and_api.md) — SQLite 连接池、`app.go` Wails 绑定、查询引擎、添加工具与多语言翻译包
- [构建、测试与签名](development/building_and_testing.md) — `wails dev`、跨平台正式构建、测试运行与 macOS 代码签名及公证
