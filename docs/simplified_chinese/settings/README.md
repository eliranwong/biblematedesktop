# 设置参考

**设置**中的所有偏好项目均存储于本机文件 `~/biblemate/biblematedesktop.json`。

---

## 设置分类与 `biblematedesktop.json` 键值说明

### 常规与外观
| 键值 | 默认值 | 说明 |
|---|---|---|
| `ui_language` | `"eng"` | 界面语言：`"eng"`（英文）、`"tc"`（繁體中文）、`"sc"`（简体中文） |
| `dark_mode` | `true` | 启用深色模式 |
| `font_size` | `100` | 文字缩放百分比 |
| `primary_color` | `"#827e67"` | 主题主色 |
| `secondary_color` | `"#c7c279"` | 主题辅助色 |
| `negative_color` | `"#ff384f"` | 强调／负色 |

### 圣经与原文译本
| 键值 | 默认值 | 说明 |
|---|---|---|
| `primary_bible` | `"NET"` | 主圣经译本 |
| `secondary_bible` | `"KJV"` | 次要圣经译本 |
| `opb_ot_trans1`、`opb_ot_trans2` | `"KJV"`、`"NET"` | `OPB` 使用的两部旧约译本 |
| `opb_nt_trans1`、`opb_nt_trans2` | `"KJV"`、`"NET"` | `OPB` 使用的两部新约译本 |
| `odb_ot_trans`、`odb_nt_trans` | `"NET"`、`"NET"` | `ODB` 使用的旧约与新约译本 |
| `hover_tooltip` | `true` | 显示原文悬停提示 |
| `hebrew_lexicon` | `"TBESH"` | 默认希伯来文词典 |
| `greek_lexicon` | `"TBESG"` | 默认希腊文词典 |

### 研经工具、对照与搜索
| 键值 | 默认值 | 说明 |
|---|---|---|
| `favorite_commentary` | `"AIC"` | 主要注释模块 |
| `favorite_commentaries` | `[]` | 常用注释栏钉选清单 |
| `favorite_encyclopedia` | `"ISB"` | 默认百科全书 |
| `favorite_lexicon` | `"Morphology"` | 默认词典标签页 |
| `default_tool` | `"Agents"` | 全新启动时的默认工具 |
| `verse_comparison_bibles` | `[]` | 单节对照使用的译本清单 |
| `chapter_comparison_bibles` | `[]` | 整章对照使用的译本清单 |
| `compare_chapter_verse_by_verse` | `false` | 逐节对照或并排对照模式 |
| `compare_chapter_diff` | `false` | 启用逐词差异高亮 |
| `search_mode` | `1` | `1`=字面、`2`=正则、`3`=语义 |
| `search_case_sensitivity` | `false` | 字面搜索区分大小写 |
| `top_similar_verses` | `20` | 语义经文搜索最大条数 |
| `top_similar_entries` | `5` | 语义参考搜索最大条数 |
| `verses_limit` | `2000` | 单次查询返回的最大经节数 |

### 界面布局、标签页与多工具
| 键值 | 默认值 | 说明 |
|---|---|---|
| `layout` | `2` | `1`=仅圣经、`2`=双窗格（并排）、`3`=仅工具 |
| `show_tabs` | `true` | 显示标签栏 |
| `default_number_of_tabs1` | `3` | 默认圣经标签数（1–10） |
| `default_number_of_tabs2` | `3` | 默认工具标签数（1–10） |
| `layout_swap_button` | `true` | 显示浮动版面切换按钮 |
| `bible_select_button` | `true` | 显示浮动经文选择按钮 |
| `multitool_cols` | `2` | 多工具工作区栏数（1–5） |
| `multitool_height_scale` | `1.0` | 多工具窗格高度缩放（`0.5`–`2.5`） |
| `multitool_custom_presets` | `{}` | 已保存的自定义多工具布局 |
| `auto_scroll` | `true` | 同步滚动 |

### 语音、笔记、更新与 API
| 键值 | 默认值 | 说明 |
|---|---|---|
| `loop_audio` / `loop_podcast` | `true` / `true` | 循环播放圣经语音或广播 |
| `media_rate` | `1` | 播放速度（`0.75`–`2`） |
| `notes` | `true` | 在圣经文本中显示笔记标记 |
| `workspace_backend` | `"agy"` | BibleMate 代理默认 CLI（`agy`、`claude`、`grok`、`codex`） |
| `check_library_on_launch` | `true` | 启动时自动检查 GitHub 数据库更新 |
| `check_app_on_launch` | `true` | 启动时自动检查应用程序更新 |
| `data_dir_override` | `""` | 自定义 `data/` 文件夹路径 |
| `enable_local_http_api` | `false` | 启用 `127.0.0.1` REST API |
| `http_port` | `33355` | 本地 HTTP API 端口 |
| `google_client_id`、`google_client_secret`、`google_redirect_uri` | `""` | 可选的 Google Drive 笔记同步 OAuth 凭据 |
