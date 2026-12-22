# 词汇查询与离线发音（Word Lookup & TTS）

BibleMate 内置完全离线的**英文与中文词汇查询**弹窗，并集成**离线文字转语音（TTS）发音**功能。只需在**圣经区**或**工具区**选中任意英文或中文词汇，即可查看释义、音标／拼音、例句、同义词，并以您偏好的口音朗读。

---

## 内置离线词典与数据来源

| 数据库文件 | 数据来源与许可 | 功能特色 |
|---|---|---|
| `~/biblemate/data/lookup/english.sqlite` | **[Open English WordNet (OEWN) Plus](https://en-word.net/)**（`CC BY 4.0`）＋ **[AccordBible Bible Names](https://github.com/accordbible/bible-names)**（简体中文经 [OpenCC](https://github.com/BYVoid/OpenCC) 转换） | WordNet 释义、例句、同义词、词形还原（`took`／`taken` → `take`），**并集成 3,079 条圣经专名**（英文、繁体／简体中文、希伯来文／希腊文原词、音译、词源含义、出现次数、可点击首次出现经文、词典／人物／地点链接与别名参照） |
| `~/biblemate/data/lookup/chinese.sqlite` | **[萌典（MOEDict）](https://github.com/g0v/moedict-data)**（重编国语辞典修订本）＋ **[CC-CEDICT](https://www.mdbg.net/chinese/dictionary?page=cedict)**（`CC BY-SA 4.0`） | 支持简体与繁体中文、汉语拼音与注音读音、中中与中英释义、例句及相关词汇跳转（同时显示 `english.sqlite` 中匹配的圣经专名） |

> [!TIP]
> 以上两个 SQLite 数据库可通过**设置 → 检查数据库更新**自动下载，或手动放入 `~/biblemate/data/lookup/` 后点击**重新扫描数据**。

---

## 使用方式

1. **启用浮动 `abc` 按钮（可选）：**
   - 打开**设置 → 功能开关**，开启 **词汇查询（Word Lookup）**（默认关闭）。
   - 界面上会出现可拖动的浮动 **`abc`** 按钮，方便随时点击。
2. **查询词汇：**
   - 在**圣经区**或**工具区**选中英文或中文词汇（若两区同时有选中文字，**圣经区**优先）。
   - 点击浮动 **`abc`** 按钮，或按快捷键 **`Ctrl+E`**（Windows／Linux）／**`Cmd+E`**（macOS）。
3. **在弹窗内浏览与发音：**
   - 系统会自动识别英文或中文。
   - 点击任意**同义词**或相关词可直接跳转查询，并可用**返回**按钮回溯查询历史。
   - 也可直接在弹窗顶部的**搜索栏**输入其他词汇查询。
   - 点击**喇叭按钮**即可离线朗读该词汇。

---

## 口音设置

在**设置**中可指定偏好口音（同时适用于词汇查询及其他语音功能）：

| 设置项 | 选项 | 默认值 |
|---|---|---|
| **英文口音（English Accent）** | `美式（American / en-US）`、`英式（British / en-GB）` | `美式（American）` |
| **中文口音（Chinese Accent）** | `普通话（Mandarin / zh-CN）`、`粤语（Cantonese / zh-HK）` | `普通话（Mandarin）` |

---

## 各平台离线发音（TTS）设置指南

### macOS

- **开箱即用**：直接使用 macOS 内置 `say` 语音引擎，无需额外安装。
- 自动选择对应系统语音：
  - **美式英文**：Samantha、Ava、Allison、Alex 等（`en_US`）
  - **英式英文**：Daniel、Serena、Kate、Oliver 等（`en_GB`）
  - **普通话**：Tingting、Meijia、Li-mu 等（`zh_CN`／`zh_TW`）
  - **粤语**：Sinji（`zh_HK`）
- **下载更高音质或缺少的语音**：前往 **系统设置 → 辅助功能 → 朗读内容 → 系统声音 → 管理声音…**，下载英文（美国／英国）、普通话或粤语（香港）的增强版语音。
- *(可选)* 若您在 `~/biblemate/data/tts/` 安装了 Piper 或 Sherpa-ONNX 可执行文件与模型，BibleMate 会自动优先使用。

---

### Windows

- **开箱即用**：通过 WebView2 使用 Windows 原生 OneCore 语音（`speechSynthesis`），无需额外安装。
- **补齐缺少的口音**：前往 **Windows 设置 → 时间和语言 → 语音 → 管理语音 → 添加语音**，安装：
  - **英语（美国）**／**英语（英国）**
  - **中文（简体，中国）**（普通话）
  - **中文（繁体，香港特别行政区）**（粤语）
- *(可选)* 若在 `~/biblemate/data/tts/` 放入 `piper.exe` 或 `sherpa-onnx-offline-tts.exe` 与 `.onnx` 模型，BibleMate 会优先使用神经网络语音。

---

### Linux（Ubuntu / Debian / Arch 等）

Linux 版本支持高质量离线神经网络语音：**Piper**（美式英文、英式英文、普通话）与 **Sherpa-ONNX**（粤语），若未安装则自动回退至 `espeak-ng`／`espeak`／`spd-say`。

#### 1. 语音模型目录（`~/biblemate/data/tts/`）— 点击发音时自动按需下载

您**无需**手动下载语音模型。在 Linux 上，当您点击**喇叭按钮**时，若所选口音的模型尚未安装（且系统已安装对应的 `piper` 或 `sherpa-onnx-offline-tts` 可执行文件），BibleMate 会**自动按需下载**到 `~/biblemate/data/tts/` 并显示进度通知，下载完成后立即播放：

| 口音 | 引擎 | 自动下载至 `~/biblemate/data/tts/` 的文件 |
|---|---|---|
| **美式英文** | Piper | `en_US-lessac-high.onnx` + `en_US-lessac-high.onnx.json` |
| **英式英文** | Piper | `en_GB-cori-high.onnx` + `en_GB-cori-high.onnx.json` |
| **普通话** | Piper | `zh_CN-huayan-medium.onnx` + `zh_CN-huayan-medium.onnx.json` |
| **粤语** | Sherpa-ONNX | `vits-cantonese-hf-xiaomaiiwn/`（内含 `vits-cantonese-hf-xiaomaiiwn.onnx`、`tokens.txt`、`lexicon.txt`、`rule.fst`） |

*(您也可手动放入 `~/biblemate/data/tts/`、`~/.local/share/piper`、`~/.local/share/piper-voices`、`~/.local/share/sherpa-onnx` 或 `/usr/share/piper-voices`。)*

#### 2. 安装 `piper`（英文与普通话）

> [!WARNING]
> 请**不要**在 Ubuntu／Debian 执行 `sudo apt install piper`——该软件包是 `libratbag` 游戏鼠标配置工具（`/usr/bin/piper`），并非 Piper TTS！

**方式 A — 预编译 Linux 可执行文件（推荐，无需 Python）：**
```bash
mkdir -p ~/biblemate/data/tts ~/.local/bin
# x86_64（Intel/AMD）；若为 ARM64 请改用 piper_linux_aarch64.tar.gz
curl -L https://github.com/rhasspy/piper/releases/download/2023.11.14-2/piper_linux_x86_64.tar.gz \
  | tar -xz -C ~/biblemate/data/tts/
ln -sf ~/biblemate/data/tts/piper/piper ~/.local/bin/piper
```
*（请保留 `~/biblemate/data/tts/piper/` 内的 `.so` 动态库与 `espeak-ng-data/` 文件夹。）*

**方式 B — 使用 Python `pip`：**
```bash
pip install --user piper-tts
# 若安装在虚拟环境内，建议软链接至 ~/.local/bin 以便桌面图标启动时也能找到：
# pip install piper-tts
# mkdir -p ~/.local/bin && ln -sf "$(which piper)" ~/.local/bin/piper
```

验证是否为正确的 Piper TTS 可执行文件：
```bash
piper --help
# 应显示：-m FILE --model FILE  path to onnx model file
```

#### 3. 安装 `sherpa-onnx-offline-tts`（粤语）

**方式 A — 使用 Python `pip`（最简便）：**
```bash
pip install --user sherpa-onnx sherpa-onnx-bin
```
若安装在 Python 虚拟环境内（例如 `~/ai`），请将 `sherpa-onnx-offline-tts` 软链接至 `~/.local/bin/`，确保从桌面菜单启动 BibleMate 时也能找到：
```bash
pip install sherpa-onnx sherpa-onnx-bin
mkdir -p ~/.local/bin
ln -sf "$(which sherpa-onnx-offline-tts)" ~/.local/bin/sherpa-onnx-offline-tts
```

**方式 B — 预编译 Linux 可执行文件：**
从 [k2-fsa/sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx/releases) 下载最新 Linux 压缩包，解压至（例如）`~/biblemate/data/tts/sherpa-onnx/`，并将 `bin/sherpa-onnx-offline-tts` 软链接至 `~/.local/bin/sherpa-onnx-offline-tts`。

验证是否已安装：
```bash
which sherpa-onnx-offline-tts
```

#### 4. 轻量备用引擎（`espeak-ng`）

若未安装 Piper 或 Sherpa-ONNX，系统会自动回退至 `espeak-ng`（或 `espeak`／`spd-say`）：
```bash
sudo apt install espeak-ng
```

---

### 移动设备（Android 与 iOS — BibleMate Mobile）

- **开箱即用**：直接使用手机系统原生 TTS，无需额外下载 `.onnx` 模型或占用存储空间。
- **Android**：前往 **设置 → 系统 → 语言和输入法 → 文字转语音输出**（Google 语音识别与合成），下载英文（美国／英国）、中文（普通话）与粤语（香港）离线语音数据。
- **iOS**：前往 **设置 → 辅助功能 → 朗读内容 → 声音**，下载对应口音的离线语音。

---

## 故障排查（Troubleshooting）

### 1. Linux 已下载模型，但发音仍听起来像机械音（`espeak`）

请按顺序检查以下五项常见原因：

1. **`~/biblemate/data/tts/` 内存在 macOS 的 `__MACOSX/` 文件夹**
   - 解压在 macOS 创建的 `.zip` 压缩包时，会产生 `__MACOSX/` 文件夹及极小的 `._*.onnx` 元数据文件。
   - **解决方法**：删除该文件夹，并确认使用最新版 BibleMate：
     ```bash
     rm -rf ~/biblemate/data/tts/__MACOSX
     ```
2. **Ubuntu 的 `/usr/bin/piper` 鼠标工具覆盖了 Piper TTS**
   - 执行 `piper --model ...` 会报错 `Unknown option --model`。
   - **解决方法**：将真正的 Piper TTS 安装到 `~/.local/bin/piper` 或 `~/biblemate/data/tts/piper/piper`（BibleMate 会优先检查这些路径并验证 `--help` 包含 `--model`）。
3. **可执行文件名错误（`sherpa-onnx` 与 `sherpa-onnx-offline-tts`）**
   - 名为 `sherpa-onnx` 的可执行文件是语音识别（ASR）工具；粤语朗读需要的是 **`sherpa-onnx-offline-tts`**。
   - **解决方法**：在同一 `bin/` 目录中找到 `sherpa-onnx-offline-tts`，并软链接到 `~/.local/bin/sherpa-onnx-offline-tts`。
4. **从桌面菜单启动时未加载 `~/.bashrc` 的 `PATH`**
   - 在终端启动正常，但点击桌面图标启动却回退到 `espeak`。
   - **解决方法**：将 `piper` 与 `sherpa-onnx-offline-tts` 软链接到 `~/.local/bin/`（BibleMate 会主动扫描 `~/.local/bin/`）。
5. **缺少配套模型文件**
   - 每个 Piper `.onnx` 文件旁都必须有对应的 `.onnx.json` 配置文件。
   - Sherpa-ONNX 粤语文件夹内必须同时包含 `vits-cantonese-hf-xiaomaiiwn.onnx`、`tokens.txt`、`lexicon.txt` 与 `rule.fst`。

#### Linux 快速诊断命令

在终端执行以下命令，即可独立验证可执行文件与模型是否正常：

```bash
# 1. 检查可执行文件路径与版本
which -a piper sherpa-onnx-offline-tts
piper --help 2>&1 | head -n 10

# 2. 检查模型文件（确认没有 __MACOSX 文件夹）
ls -lh ~/biblemate/data/tts/
ls -lh ~/biblemate/data/tts/vits-cantonese-hf-xiaomaiiwn/

# 3. 直接测试 Piper（英文与普通话）
echo "grace" | piper --model ~/biblemate/data/tts/en_US-lessac-high.onnx --output_file /tmp/test_en.wav && ls -lh /tmp/test_en.wav
echo "恩典" | piper --model ~/biblemate/data/tts/zh_CN-huayan-medium.onnx --output_file /tmp/test_zh.wav && ls -lh /tmp/test_zh.wav

# 4. 直接测试 Sherpa-ONNX（粤语）
sherpa-onnx-offline-tts \
  --vits-model=~/biblemate/data/tts/vits-cantonese-hf-xiaomaiiwn/vits-cantonese-hf-xiaomaiiwn.onnx \
  --vits-tokens=~/biblemate/data/tts/vits-cantonese-hf-xiaomaiiwn/tokens.txt \
  --vits-lexicon=~/biblemate/data/tts/vits-cantonese-hf-xiaomaiiwn/lexicon.txt \
  --tts-rule-fsts=~/biblemate/data/tts/vits-cantonese-hf-xiaomaiiwn/rule.fst \
  --output-filename=/tmp/test_yue.wav \
  "恩典" && ls -lh /tmp/test_yue.wav
```

### 2. 查询提示找不到词汇或没有结果

- 确认 `~/biblemate/data/lookup/` 中存在 `english.sqlite` 与 `chinese.sqlite`。
- 打开**设置 → 检查数据库更新**下载数据库，或手动放入后点击**重新扫描数据**。

### 3. macOS／Windows／手机口音不符或无声音

- 在**设置**确认 **英文口音** 与 **中文口音** 选项并点击**保存**。
- 确认操作系统的语音／辅助功能设置已下载对应语音包（如英式 `en-GB` 或香港粤语 `zh-HK`）。
