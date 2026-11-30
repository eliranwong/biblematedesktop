# Prebuilt Binaries (`build/bin`)

Choose the archive that matches your operating system, download it, and unzip it before running **BibleMate AI**.

## Quick Download Guide

| Operating System | Architecture | Download File | What's Inside |
| :--- | :--- | :--- | :--- |
| **Windows** | `x86-64` (64-bit) | [`Windows/BibleMateAI.exe.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Windows/BibleMateAI.exe.zip) | `BibleMateAI.exe` |
| **Windows (ARM64)** | `arm64` | [`Windows-arm/BibleMateAI.exe.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Windows-arm/BibleMateAI.exe.zip) | `BibleMateAI.exe` |
| **macOS** | Universal (`x86_64` Intel + `arm64` Apple Silicon) | [`macOS/BibleMateAI.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/macOS/BibleMateAI.zip) | `BibleMateAI.app` |
| **Linux** | `x86-64` (64-bit) | [`Linux/BibleMateAI.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Linux/BibleMateAI.zip) | `BibleMateAI` |
| **Linux (ARM64)** | `arm64` / `aarch64` | [`Linux-arm/BibleMateAI.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Linux-arm/BibleMateAI.zip) | `BibleMateAI` |

---

## How to Run

### Windows users
1. Download and unzip [`Windows/BibleMateAI.exe.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Windows/BibleMateAI.exe.zip) (`x86-64`) or [`Windows-arm/BibleMateAI.exe.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Windows-arm/BibleMateAI.exe.zip) (`arm64`).
2. Double-click `BibleMateAI.exe` to launch the app.

### macOS users
1. Download and unzip [`BibleMateAI.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/macOS/BibleMateAI.zip).
2. Move `BibleMateAI.app` to `/Applications` (optional) and double-click to open it.
   - If macOS blocks the app because it is self-signed, right-click `BibleMateAI.app` → **Open** (or allow it in **System Settings → Privacy & Security**).

### Linux users (Ubuntu / Desktop)

#### Option 1: One-line install script (Recommended)
Run the installer script to automatically download `BibleMateAI.zip`, extract `BibleMateAI` to `~/.local/bin/`, install the app icon and Ubuntu desktop entry (`BibleMateAI.desktop`), and check whether `~/.local/bin` is in your `PATH`:

- **Linux (`x86-64`)** — [`Linux/install.sh`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Linux/install.sh):
  ```bash
  curl -fsSL https://raw.githubusercontent.com/eliranwong/biblematedesktop/main/build/bin/Linux/install.sh | bash
  ```
- **Linux (`arm64` / `aarch64`)** — [`Linux-arm/install.sh`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Linux-arm/install.sh):
  ```bash
  curl -fsSL https://raw.githubusercontent.com/eliranwong/biblematedesktop/main/build/bin/Linux-arm/install.sh | bash
  ```

*(If `curl` is not installed, you can use `wget -qO- <URL> | bash`.)*

#### Option 2: Manual installation
1. Download and unzip [`Linux/BibleMateAI.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Linux/BibleMateAI.zip) (`x86-64`) or [`Linux-arm/BibleMateAI.zip`](https://github.com/eliranwong/biblematedesktop/blob/main/build/bin/Linux-arm/BibleMateAI.zip) (`arm64` / `aarch64`).
2. Move `BibleMateAI` to `~/.local/bin/` and make it executable:
   ```bash
   mkdir -p ~/.local/bin
   mv BibleMateAI ~/.local/bin/
   chmod +x ~/.local/bin/BibleMateAI
   ```
3. Run `~/.local/bin/BibleMateAI` (or `BibleMateAI` if `~/.local/bin` is in your `PATH`).

---

## What Is Inside `build/bin/`?

This directory holds both **distributable zip archives** (in platform subfolders) and the **raw Wails build outputs** (at the root of `build/bin/`):

- **`Windows/BibleMateAI.exe.zip`** — Compressed archive containing `BibleMateAI.exe` for Windows (`x86-64`).
- **`Windows-arm/BibleMateAI.exe.zip`** — Compressed archive containing `BibleMateAI.exe` for Windows ARM (`arm64`).
- **`macOS/BibleMateAI.zip`** — Compressed archive containing `BibleMateAI.app` for macOS (Universal: Intel `x86_64` + Apple Silicon `arm64`).
- **`Linux/BibleMateAI.zip`** — Compressed archive containing `BibleMateAI` for Linux (`x86-64`).
- **`Linux/BibleMateAI.desktop`** — Ubuntu/FreeDesktop `.desktop` launcher entry (expects the binary at `~/.local/bin/BibleMateAI` and icon at `~/.local/share/icons/biblemateai.png`).
- **`Linux/install.sh`** — Automated Linux (`x86-64`) installer script that downloads `BibleMateAI.zip`, extracts it to `~/.local/bin/`, installs the icon and `.desktop` file, and checks `PATH`.
- **`Linux-arm/BibleMateAI.zip`** — Compressed archive containing `BibleMateAI` for Linux ARM (`arm64` / `aarch64`).
- **`Linux-arm/BibleMateAI.desktop`** — Ubuntu/FreeDesktop `.desktop` launcher entry for Linux ARM.
- **`Linux-arm/install.sh`** — Automated Linux ARM (`arm64` / `aarch64`) installer script.
- **`BibleMateAI.exe`** — Uncompressed Windows executable (`PE32+ executable (GUI) Aarch64` from `wails build -platform windows/arm64`, or `x86-64` when built with `windows/amd64`).
- **`BibleMateAI.app/`** — Uncompressed macOS application bundle (Universal `x86_64` + `arm64`) generated by `wails build -platform darwin/universal`.
