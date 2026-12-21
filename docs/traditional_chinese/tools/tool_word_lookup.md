# 詞彙查詢與離線發音（Word Lookup & TTS）

BibleMate 內建完全離線的**英文與中文詞彙查詢**彈出視窗，並整合**離線文字轉語音（TTS）發音**功能。只需在**聖經區**或**工具區**選取任何英文或中文詞彙，即可查看釋義、音標／拼音、例句、同義詞，並以您偏好的口音朗讀。

---

## 內建離線辭典

| 語言 | 辭典資料來源 | 資料庫檔案 | 功能特色 |
|---|---|---|---|
| **英文** | Open English WordNet (OEWN) Plus | `~/biblemate/data/lookup/wordnet.sqlite` | 依詞性分類釋義、例句、可點擊跳轉同義詞、詞形還原（如 `took`／`taken` → `take`），並包含專有名詞 |
| **中文** | 萌典（MOEDict）＋ CC-CEDICT | `~/biblemate/data/lookup/chinese.sqlite` | 支援繁體與簡體中文、漢語拼音與注音讀音、釋義、例句及相關詞彙跳轉 |

> [!TIP]
> 以上兩個 SQLite 資料庫可透過**設定 → 檢查資料庫更新**自動下載，或手動放入 `~/biblemate/data/lookup/` 後點擊**重新掃描資料**。

---

## 使用方式

1. **啟用浮動 `abc` 按鈕（選用）：**
   - 開啟**設定 → 功能開關**，開啟 **詞彙查詢（Word Lookup）**（預設關閉）。
   - 畫面上會出現可拖曳的浮動 **`abc`** 按鈕，方便隨時點擊。
2. **查詢詞彙：**
   - 在**聖經區**或**工具區**選取英文或中文詞彙（若兩區同時有選取文字，**聖經區**優先）。
   - 點擊浮動 **`abc`** 按鈕，或按快捷鍵 **`Ctrl+E`**（Windows／Linux）／**`Cmd+E`**（macOS）。
3. **在彈窗內瀏覽與發音：**
   - 系統會自動辨識英文或中文。
   - 點擊任何**同義詞**或相關詞可直接跳轉查詢，並可用**返回**按鈕回溯查詢紀錄。
   - 也可直接在彈窗上方的**搜尋欄**輸入其他詞彙查詢。
   - 點擊**喇叭按鈕**即可離線朗讀該詞彙。

---

## 口音設定

在**設定**中可指定偏好口音（同時套用於詞彙查詢與其他語音功能）：

| 設定項目 | 選項 | 預設值 |
|---|---|---|
| **英文口音（English Accent）** | `美式（American / en-US）`、`英式（British / en-GB）` | `美式（American）` |
| **中文口音（Chinese Accent）** | `普通話／國語（Mandarin / zh-CN）`、`粵語（Cantonese / zh-HK）` | `普通話／國語（Mandarin）` |

---

## 各平台離線發音（TTS）設定指南

### macOS

- **開箱即用**：直接使用 macOS 內建 `say` 語音引擎，無需額外安裝。
- 自動選擇對應系統語音：
  - **美式英文**：Samantha、Ava、Allison、Alex 等（`en_US`）
  - **英式英文**：Daniel、Serena、Kate、Oliver 等（`en_GB`）
  - **普通話／國語**：Tingting、Meijia、Li-mu 等（`zh_CN`／`zh_TW`）
  - **粵語**：Sinji（`zh_HK`）
- **下載更高音質或缺少的語音**：前往 **系統設定 → 輔助使用 → 朗讀內容 → 系統聲音 → 管理聲音…**，下載英文（美國／英國）、國語／普通話或粵語（香港）的增強版語音。
- *(選用)* 若您在 `~/biblemate/data/tts/` 安裝了 Piper 或 Sherpa-ONNX 執行檔與模型，BibleMate 會自動優先使用。

---

### Windows

- **開箱即用**：透過 WebView2 使用 Windows 原生 OneCore 語音（`speechSynthesis`），無需額外安裝。
- **補齊缺少的口音**：前往 **Windows 設定 → 時間與語言 → 語音 → 管理語音 → 新增語音**，安裝：
  - **英文（美國）**／**英文（英國）**
  - **中文（簡體，中國）**（普通話）
  - **中文（繁體，香港特別行政區）**（粵語）
- *(選用)* 若在 `~/biblemate/data/tts/` 放入 `piper.exe` 或 `sherpa-onnx-offline-tts.exe` 與 `.onnx` 模型，BibleMate 會優先使用神經網路語音。

---

### Linux（Ubuntu / Debian / Arch 等）

Linux 版本支援高品質離線神經網路語音：**Piper**（美式英文、英式英文、普通話）與 **Sherpa-ONNX**（粵語），若未安裝則自動回退至 `espeak-ng`／`espeak`／`spd-say`。

#### 1. 語音模型目錄（`~/biblemate/data/tts/`）— 點擊發音時自動按需下載

您**無需**手動下載語音模型。在 Linux 上，當您點擊**喇叭按鈕**時，若所選口音的模型尚未安裝（且系統已安裝對應的 `piper` 或 `sherpa-onnx-offline-tts` 執行檔），BibleMate 會**自動按需下載**至 `~/biblemate/data/tts/` 並顯示進度通知，下載完成後立即播放：

| 口音 | 引擎 | 自動下載至 `~/biblemate/data/tts/` 的檔案 |
|---|---|---|
| **美式英文** | Piper | `en_US-lessac-high.onnx` + `en_US-lessac-high.onnx.json` |
| **英式英文** | Piper | `en_GB-cori-high.onnx` + `en_GB-cori-high.onnx.json` |
| **普通話** | Piper | `zh_CN-huayan-medium.onnx` + `zh_CN-huayan-medium.onnx.json` |
| **粵語** | Sherpa-ONNX | `vits-cantonese-hf-xiaomaiiwn/`（內含 `vits-cantonese-hf-xiaomaiiwn.onnx`、`tokens.txt`、`lexicon.txt`、`rule.fst`） |

*(您亦可手動放入 `~/biblemate/data/tts/`、`~/.local/share/piper`、`~/.local/share/piper-voices`、`~/.local/share/sherpa-onnx` 或 `/usr/share/piper-voices`。)*

#### 2. 安裝 `piper` 執行檔（英文與普通話）

> [!WARNING]
> 請**勿**在 Ubuntu／Debian 執行 `sudo apt install piper`——該套件是 `libratbag` 電競滑鼠設定工具（`/usr/bin/piper`），並非 Piper TTS！

請從 [rhasspy/piper](https://github.com/rhasspy/piper/releases) 下載預編譯的 Linux 執行檔（或透過 `pip install piper-tts` 安裝），並將 `piper` 放置或建立軟連結至以下任一路徑：
- `~/.local/bin/piper`
- `~/biblemate/data/tts/piper/piper`（請將同目錄的 `.so` 函式庫與 `espeak-ng-data/` 一併保留）
- 系統 `PATH` 中的任何目錄

驗證是否為正確的 Piper TTS 執行檔：
```bash
piper --help
# 應顯示：-m FILE --model FILE  path to onnx model file
```

#### 3. 安裝 `sherpa-onnx-offline-tts`（粵語）

請從 [k2-fsa/sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx/releases) 下載 Linux 預編譯版本（或執行 `pip install sherpa-onnx-bin`），確保 **`sherpa-onnx-offline-tts`** 位於以下任一位置：
- `~/.local/bin/sherpa-onnx-offline-tts`
- `~/biblemate/data/tts/sherpa-onnx/sherpa-onnx-offline-tts`
- `~/biblemate/data/tts/bin/sherpa-onnx-offline-tts`
- 系統 `PATH` 中的任何目錄

> [!NOTE]
> 若 `sherpa-onnx-offline-tts` 安裝在 Python 虛擬環境中（例如 `/home/you/ai/bin/sherpa-onnx-offline-tts`），從桌面圖示啟動 BibleMate 時可能未載入 `~/.bashrc` 的 `PATH`。建議建立軟連結至 `~/.local/bin/`：
> ```bash
> mkdir -p ~/.local/bin
> ln -sf /path/to/sherpa-onnx-offline-tts ~/.local/bin/sherpa-onnx-offline-tts
> ```

#### 4. 輕量備用引擎（`espeak-ng`）

若未安裝 Piper 或 Sherpa-ONNX，系統會自動回退至 `espeak-ng`（或 `espeak`／`spd-say`）：
```bash
sudo apt install espeak-ng
```

---

### 行動裝置（Android 與 iOS — BibleMate Mobile）

- **開箱即用**：直接使用手機系統原生 TTS，無需額外下載 `.onnx` 模型或佔用儲存空間。
- **Android**：前往 **設定 → 系統 → 語言與輸入設定 → 文字轉語音輸出**（Google 語音辨識與合成），下載英文（美國／英國）、中文（普通話）與粵語（香港）離線語音資料。
- **iOS**：前往 **設定 → 輔助使用 → 朗讀內容 → 聲音**，下載對應口音的離線語音。

---

## 疑難排解（Troubleshooting）

### 1. Linux 已下載模型，但發音仍聽起來像機械音（`espeak`）

請依序檢查以下五項常見原因：

1. **`~/biblemate/data/tts/` 內存在 macOS 的 `__MACOSX/` 資料夾**
   - 解壓在 macOS 建立的 `.zip` 壓縮檔時，會產生 `__MACOSX/` 資料夾及極小的 `._*.onnx` 詮釋資料檔。
   - **解決方式**：刪除該資料夾，並確認使用最新版 BibleMate：
     ```bash
     rm -rf ~/biblemate/data/tts/__MACOSX
     ```
2. **Ubuntu 的 `/usr/bin/piper` 滑鼠工具覆蓋了 Piper TTS**
   - 執行 `piper --model ...` 會出現 `Unknown option --model`。
   - **解決方式**：將真正的 Piper TTS 安裝至 `~/.local/bin/piper` 或 `~/biblemate/data/tts/piper/piper`（BibleMate 會優先檢查這些路徑並驗證 `--help` 包含 `--model`）。
3. **執行檔名稱錯誤（`sherpa-onnx` 與 `sherpa-onnx-offline-tts`）**
   - 名為 `sherpa-onnx` 的執行檔是語音辨識（ASR）工具；粵語朗讀需要的是 **`sherpa-onnx-offline-tts`**。
   - **解決方式**：在同一個 `bin/` 資料夾找到 `sherpa-onnx-offline-tts`，並軟連結到 `~/.local/bin/sherpa-onnx-offline-tts`。
4. **從桌面選單啟動時未載入 `~/.bashrc` 的 `PATH`**
   - 在終端機啟動正常，但點擊桌面圖示啟動卻回退到 `espeak`。
   - **解決方式**：將 `piper` 與 `sherpa-onnx-offline-tts` 軟連結到 `~/.local/bin/`（BibleMate 會主動搜尋 `~/.local/bin/`）。
5. **缺少配套模型檔案**
   - 每個 Piper `.onnx` 檔旁都必須有對應的 `.onnx.json` 設定檔。
   - Sherpa-ONNX 粵語資料夾內必須同時包含 `vits-cantonese-hf-xiaomaiiwn.onnx`、`tokens.txt`、`lexicon.txt` 與 `rule.fst`。

#### Linux 快速診斷指令

在終端機執行以下指令，即可獨立驗證執行檔與模型是否正常：

```bash
# 1. 檢查執行檔路徑與版本
which -a piper sherpa-onnx-offline-tts
piper --help 2>&1 | head -n 10

# 2. 檢查模型檔案（確認沒有 __MACOSX 資料夾）
ls -lh ~/biblemate/data/tts/
ls -lh ~/biblemate/data/tts/vits-cantonese-hf-xiaomaiiwn/

# 3. 直接測試 Piper（英文與普通話）
echo "grace" | piper --model ~/biblemate/data/tts/en_US-lessac-high.onnx --output_file /tmp/test_en.wav && ls -lh /tmp/test_en.wav
echo "恩典" | piper --model ~/biblemate/data/tts/zh_CN-huayan-medium.onnx --output_file /tmp/test_zh.wav && ls -lh /tmp/test_zh.wav

# 4. 直接測試 Sherpa-ONNX（粵語）
sherpa-onnx-offline-tts \
  --vits-model=~/biblemate/data/tts/vits-cantonese-hf-xiaomaiiwn/vits-cantonese-hf-xiaomaiiwn.onnx \
  --vits-tokens=~/biblemate/data/tts/vits-cantonese-hf-xiaomaiiwn/tokens.txt \
  --vits-lexicon=~/biblemate/data/tts/vits-cantonese-hf-xiaomaiiwn/lexicon.txt \
  --tts-rule-fsts=~/biblemate/data/tts/vits-cantonese-hf-xiaomaiiwn/rule.fst \
  --output-filename=/tmp/test_yue.wav \
  "恩典" && ls -lh /tmp/test_yue.wav
```

### 2. 查詢顯示找不到詞彙或沒有結果

- 確認 `~/biblemate/data/lookup/` 中存在 `wordnet.sqlite` 與 `chinese.sqlite`。
- 開啟**設定 → 檢查資料庫更新**下載資料庫，或手動放入後點擊**重新掃描資料**。

### 3. macOS／Windows／手機口音不符或無聲音

- 在**設定**確認 **英文口音** 與 **中文口音** 選項並點擊**儲存**。
- 確認作業系統的語音／輔助使用設定已下載對應語音包（如英式 `en-GB` 或香港粵語 `zh-HK`）。
