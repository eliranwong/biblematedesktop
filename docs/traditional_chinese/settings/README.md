# 設定參考

**設定**中的所有偏好項目皆儲存於本機檔案 `~/biblemate/biblematedesktop.json`。

---

## 設定分類與 `biblematedesktop.json` 鍵值說明

### 一般與外觀
| 鍵值 | 預設值 | 說明 |
|---|---|---|
| `ui_language` | `"eng"` | 介面語言：`"eng"`（英文）、`"tc"`（繁體中文）、`"sc"`（简体中文） |
| `dark_mode` | `true` | 啟用深色模式 |
| `font_size` | `100` | 文字縮放百分比 |
| `primary_color` | `"#827e67"` | 主題主色 |
| `secondary_color` | `"#c7c279"` | 主題輔助色 |
| `negative_color` | `"#ff384f"` | 強調／負色 |

### 聖經與原文譯本
| 鍵值 | 預設值 | 說明 |
|---|---|---|
| `primary_bible` | `"NET"` | 主聖經譯本 |
| `secondary_bible` | `"KJV"` | 次要聖經譯本 |
| `opb_ot_trans1`、`opb_ot_trans2` | `"KJV"`、`"NET"` | `OPB` 使用的兩部舊約譯本 |
| `opb_nt_trans1`、`opb_nt_trans2` | `"KJV"`、`"NET"` | `OPB` 使用的兩部新約譯本 |
| `odb_ot_trans`、`odb_nt_trans` | `"NET"`、`"NET"` | `ODB` 使用的舊約與新約譯本 |
| `hover_tooltip` | `true` | 顯示原文懸停提示 |
| `hebrew_lexicon` | `"TBESH"` | 預設希伯來文詞典 |
| `greek_lexicon` | `"TBESG"` | 預設希臘文詞典 |

### 研經工具、對照與搜索
| 鍵值 | 預設值 | 說明 |
|---|---|---|
| `favorite_commentary` | `"AIC"` | 主要註釋模組 |
| `favorite_commentaries` | `[]` | 常用註釋列釘選清單 |
| `favorite_encyclopedia` | `"ISB"` | 預設百科全書 |
| `favorite_lexicon` | `"Morphology"` | 預設詞典標籤頁 |
| `default_tool` | `"Agents"` | 全新啟動時的預設工具 |
| `verse_comparison_bibles` | `[]` | 單節對照使用的譯本清單 |
| `chapter_comparison_bibles` | `[]` | 整章對照使用的譯本清單 |
| `compare_chapter_verse_by_verse` | `false` | 逐節對照或並排對照模式 |
| `compare_chapter_diff` | `false` | 啟用逐詞差異高亮 |
| `search_mode` | `1` | `1`=字面、`2`=正則、`3`=語義 |
| `search_case_sensitivity` | `false` | 字面搜索區分大小寫 |
| `top_similar_verses` | `20` | 語義經文搜索最大筆數 |
| `top_similar_entries` | `5` | 語義參考搜索最大筆數 |
| `verses_limit` | `2000` | 單次查詢回傳的最大經節數 |

### 介面佈局、標籤頁與多工具
| 鍵值 | 預設值 | 說明 |
|---|---|---|
| `layout` | `2` | `1`=僅聖經、`2`=雙窗格（並排）、`3`=僅工具 |
| `show_tabs` | `true` | 顯示標籤列 |
| `default_number_of_tabs1` | `3` | 預設聖經標籤數（1–10） |
| `default_number_of_tabs2` | `3` | 預設工具標籤數（1–10） |
| `layout_swap_button` | `true` | 顯示浮動版面切換按鈕 |
| `bible_select_button` | `true` | 顯示浮動經文選擇按鈕 |
| `multitool_cols` | `2` | 多工具工作區欄數（1–5） |
| `multitool_height_scale` | `1.0` | 多工具窗格高度縮放（`0.5`–`2.5`） |
| `multitool_custom_presets` | `{}` | 已儲存的自訂多工具佈局 |
| `auto_scroll` | `true` | 同步捲動 |

### 語音、筆記、更新與 API
| 鍵值 | 預設值 | 說明 |
|---|---|---|
| `loop_audio` / `loop_podcast` | `true` / `true` | 循環播放聖經語音或廣播 |
| `media_rate` | `1` | 播放速度（`0.75`–`2`） |
| `notes` | `true` | 在聖經文本中顯示筆記標記 |
| `workspace_backend` | `"agy"` | BibleMate 代理預設 CLI（`agy`、`claude`、`grok`、`codex`） |
| `check_library_on_launch` | `true` | 啟動時自動檢查 GitHub 資料庫更新 |
| `check_app_on_launch` | `true` | 啟動時自動檢查應用程式更新 |
| `data_dir_override` | `""` | 自訂 `data/` 資料夾路徑 |
| `enable_local_http_api` | `false` | 啟用 `127.0.0.1` REST API |
| `http_port` | `33355` | 本地 HTTP API 連接埠 |
| `google_client_id`、`google_client_secret`、`google_redirect_uri` | `""` | 選用的 Google Drive 筆記同步 OAuth 憑證 |
