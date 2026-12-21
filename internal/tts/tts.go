package tts

import (
	"bytes"
	"context"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

type SpeakResult struct {
	Mode        string `json:"mode"`                  // "wav", "native", "web", "error"
	AudioBase64 string `json:"audioBase64,omitempty"` // WAV payload when mode == "wav"
	Lang        string `json:"lang,omitempty"`        // "en-US" or "en-GB"
	Engine      string `json:"engine,omitempty"`      // "piper", "say", "espeak-ng", "spd-say", "web"
	Voice       string `json:"voice,omitempty"`
	Error       string `json:"error,omitempty"`
}

var (
	activeMu  sync.Mutex
	activeCmd *exec.Cmd

	macVoicesOnce sync.Once
	macVoices     map[string]string // voice name -> locale (e.g. "Daniel" -> "en_GB")
)

func normalizeAccent(accent string) (string, string) {
	if strings.EqualFold(strings.TrimSpace(accent), "british") {
		return "british", "en-GB"
	}
	return "american", "en-US"
}

func stopActiveNative() {
	activeMu.Lock()
	defer activeMu.Unlock()
	if activeCmd != nil && activeCmd.Process != nil {
		_ = activeCmd.Process.Kill()
		activeCmd = nil
	}
}

func startNative(cmd *exec.Cmd) error {
	stopActiveNative()
	if err := cmd.Start(); err != nil {
		return err
	}
	activeMu.Lock()
	activeCmd = cmd
	activeMu.Unlock()
	go func(c *exec.Cmd) {
		_ = c.Wait()
		activeMu.Lock()
		if activeCmd == c {
			activeCmd = nil
		}
		activeMu.Unlock()
	}(cmd)
	return nil
}

func findPiperBinary(dirs []string) string {
	names := []string{"piper"}
	if runtime.GOOS == "windows" {
		names = []string{"piper.exe", "piper"}
	}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		for _, name := range names {
			for _, sub := range []string{name, filepath.Join("piper", name), filepath.Join("bin", name)} {
				p := filepath.Join(dir, sub)
				if info, err := os.Stat(p); err == nil && !info.IsDir() {
					return p
				}
			}
		}
	}
	for _, name := range names {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func scorePiperModel(path, accent string) int {
	base := strings.ToLower(filepath.Base(path))
	if !strings.HasSuffix(base, ".onnx") {
		return -1
	}
	// Require an English voice model if clearly tagged with another language.
	isUS := strings.Contains(base, "en_us") || strings.Contains(base, "en-us")
	isGB := strings.Contains(base, "en_gb") || strings.Contains(base, "en-gb")
	isEN := isUS || isGB || strings.HasPrefix(base, "en_") || strings.HasPrefix(base, "en-")
	if !isEN {
		return 10
	}

	score := 100
	if accent == "british" {
		if isGB {
			score += 1000
		}
		switch {
		case strings.Contains(base, "cori"):
			score += 40
		case strings.Contains(base, "alba"):
			score += 35
		case strings.Contains(base, "alan"):
			score += 30
		case strings.Contains(base, "jenny_dioco"):
			score += 28
		case strings.Contains(base, "northern_english_male"):
			score += 25
		case strings.Contains(base, "semaine"):
			score += 20
		case strings.Contains(base, "aru"):
			score += 15
		}
	} else {
		if isUS {
			score += 1000
		}
		switch {
		case strings.Contains(base, "lessac"):
			score += 40
		case strings.Contains(base, "ryan"):
			score += 35
		case strings.Contains(base, "amy"):
			score += 30
		case strings.Contains(base, "libritts"):
			score += 25
		case strings.Contains(base, "kristin"):
			score += 20
		case strings.Contains(base, "joe"):
			score += 15
		}
	}

	switch {
	case strings.Contains(base, "high"):
		score += 300
	case strings.Contains(base, "medium"):
		score += 200
	case strings.Contains(base, "x_low"):
		score += 50
	case strings.Contains(base, "low"):
		score += 100
	}
	return score
}

// FindBestPiperModel scans candidate directories and picks the best matching
// American or British Piper .onnx voice model.
func FindBestPiperModel(dirs []string, accent string) string {
	accent, _ = normalizeAccent(accent)
	type cand struct {
		path  string
		score int
	}
	var cands []cand
	seen := map[string]bool{}

	scanDir := func(root string) {
		if root == "" {
			return
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			return
		}
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.IsDir() {
				rel, _ := filepath.Rel(root, p)
				if rel != "." && strings.Count(rel, string(filepath.Separator)) >= 2 {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(strings.ToLower(d.Name()), ".onnx") && !seen[p] {
				seen[p] = true
				s := scorePiperModel(p, accent)
				if s > 0 {
					cands = append(cands, cand{path: p, score: s})
				}
			}
			return nil
		})
	}

	for _, dir := range dirs {
		scanDir(dir)
	}
	if len(cands) == 0 {
		return ""
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].path < cands[j].path
	})
	return cands[0].path
}

func synthPiper(piperBin, modelPath, text string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, piperBin, "--model", modelPath, "--output_file", "-")
	cmd.Stdin = strings.NewReader(text + "\n")
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func loadMacVoices() map[string]string {
	macVoicesOnce.Do(func() {
		macVoices = map[string]string{}
		out, err := exec.Command("say", "-v", "?").Output()
		if err != nil {
			return
		}
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			// Find locale token like en_US or en_GB
			localeIdx := -1
			for i := 1; i < len(fields); i++ {
				if len(fields[i]) == 5 && fields[i][2] == '_' {
					localeIdx = i
					break
				}
			}
			if localeIdx > 0 {
				name := strings.Join(fields[:localeIdx], " ")
				macVoices[name] = fields[localeIdx]
			}
		}
	})
	return macVoices
}

func pickMacVoice(accent string) string {
	voices := loadMacVoices()
	if len(voices) == 0 {
		return ""
	}
	var preferred []string
	var wantLocale string
	if accent == "british" {
		wantLocale = "en_GB"
		preferred = []string{"Daniel", "Serena", "Kate", "Oliver", "Arthur", "Martha"}
	} else {
		wantLocale = "en_US"
		preferred = []string{"Samantha", "Ava", "Allison", "Alex", "Nicky", "Tom"}
	}
	for _, name := range preferred {
		if loc, ok := voices[name]; ok && loc == wantLocale {
			return name
		}
	}
	for name, loc := range voices {
		if loc == wantLocale {
			return name
		}
	}
	return ""
}

// SpeakEnglish synthesizes or speaks an English word/phrase offline using:
// 1. Piper (if binary + .onnx voice model is found in ttsDirs or system paths),
// 2. macOS `say` on Darwin,
// 3. `espeak-ng` / `spd-say` fallback on Linux, or
// 4. WebView speechSynthesis (`mode: "web"`) on Windows (WebView2 OneCore voices) / fallback.
func SpeakEnglish(text, accent string, ttsDirs []string) SpeakResult {
	text = strings.TrimSpace(text)
	accent, lang := normalizeAccent(accent)
	if text == "" {
		return SpeakResult{Mode: "error", Lang: lang, Error: "empty text"}
	}

	searchDirs := append([]string{}, ttsDirs...)
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		searchDirs = append(searchDirs,
			filepath.Join(home, ".local", "share", "piper"),
			filepath.Join(home, ".local", "share", "piper-voices"),
		)
	}
	if runtime.GOOS == "linux" {
		searchDirs = append(searchDirs, "/usr/share/piper-voices", "/usr/local/share/piper-voices")
	}

	// 1. Piper (primary on Linux, optional override on macOS/Windows if installed)
	if piperBin := findPiperBinary(searchDirs); piperBin != "" {
		if modelPath := FindBestPiperModel(searchDirs, accent); modelPath != "" {
			if wav, err := synthPiper(piperBin, modelPath, text); err == nil && len(wav) > 44 {
				return SpeakResult{
					Mode:        "wav",
					AudioBase64: base64.StdEncoding.EncodeToString(wav),
					Lang:        lang,
					Engine:      "piper",
					Voice:       filepath.Base(modelPath),
				}
			}
		}
	}

	// 2. macOS built-in `say`
	if runtime.GOOS == "darwin" {
		voice := pickMacVoice(accent)
		args := []string{}
		if voice != "" {
			args = append(args, "-v", voice)
		}
		args = append(args, text)
		if err := startNative(exec.Command("say", args...)); err == nil {
			return SpeakResult{
				Mode:   "native",
				Lang:   lang,
				Engine: "say",
				Voice:  voice,
			}
		}
	}

	// 3. Linux offline fallback (`espeak-ng` -> WAV, or `spd-say`)
	if runtime.GOOS == "linux" {
		if bin, err := exec.LookPath("espeak-ng"); err == nil {
			v := "en-us"
			if accent == "british" {
				v = "en-gb"
			}
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			if wav, runErr := exec.CommandContext(ctx, bin, "-v", v, "--stdout", text).Output(); runErr == nil && len(wav) > 44 {
				return SpeakResult{
					Mode:        "wav",
					AudioBase64: base64.StdEncoding.EncodeToString(wav),
					Lang:        lang,
					Engine:      "espeak-ng",
					Voice:       v,
				}
			}
		}
		if bin, err := exec.LookPath("spd-say"); err == nil {
			if err := startNative(exec.Command(bin, "-l", lang, text)); err == nil {
				return SpeakResult{
					Mode:   "native",
					Lang:   lang,
					Engine: "spd-say",
					Voice:  lang,
				}
			}
		}
	}

	// 4. Windows WebView2 OneCore speechSynthesis (or fallback)
	return SpeakResult{
		Mode:   "web",
		Lang:   lang,
		Engine: "web",
	}
}

func normalizeChineseAccent(accent string) (string, string) {
	if strings.EqualFold(strings.TrimSpace(accent), "cantonese") {
		return "cantonese", "zh-HK"
	}
	return "mandarin", "zh-CN"
}

func scorePiperChineseModel(path, accent string) int {
	base := strings.ToLower(filepath.Base(path))
	if !strings.HasSuffix(base, ".onnx") {
		return -1
	}
	isCantonese := strings.Contains(base, "zh_hk") || strings.Contains(base, "zh-hk") || strings.Contains(base, "yue")
	isMandarin := strings.Contains(base, "zh_cn") || strings.Contains(base, "zh-cn") || strings.Contains(base, "zh_tw") || strings.Contains(base, "zh-tw")
	if accent == "cantonese" {
		if !isCantonese {
			return -1
		}
	} else {
		if !isMandarin {
			return -1
		}
	}
	score := 1000
	switch {
	case strings.Contains(base, "high"):
		score += 300
	case strings.Contains(base, "medium"):
		score += 200
	case strings.Contains(base, "x_low"):
		score += 50
	case strings.Contains(base, "low"):
		score += 100
	}
	return score
}

func FindBestPiperChineseModel(dirs []string, accent string) string {
	accent, _ = normalizeChineseAccent(accent)
	type cand struct {
		path  string
		score int
	}
	var cands []cand
	seen := map[string]bool{}
	for _, root := range dirs {
		if root == "" {
			continue
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.IsDir() {
				rel, _ := filepath.Rel(root, p)
				if rel != "." && strings.Count(rel, string(filepath.Separator)) >= 2 {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(strings.ToLower(d.Name()), ".onnx") && !seen[p] {
				seen[p] = true
				if s := scorePiperChineseModel(p, accent); s > 0 {
					cands = append(cands, cand{path: p, score: s})
				}
			}
			return nil
		})
	}
	if len(cands) == 0 {
		return ""
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].path < cands[j].path
	})
	return cands[0].path
}

func pickMacChineseVoice(accent string) string {
	voices := loadMacVoices()
	if len(voices) == 0 {
		return ""
	}
	if accent == "cantonese" {
		for _, name := range []string{"Sinji", "Sin-ji"} {
			if loc, ok := voices[name]; ok && loc == "zh_HK" {
				return name
			}
		}
		for name, loc := range voices {
			if loc == "zh_HK" {
				return name
			}
		}
		return ""
	}
	for _, name := range []string{"Tingting", "Ting-Ting", "Meijia", "Mei-Jia", "Li-mu", "Yu-shu"} {
		if loc, ok := voices[name]; ok && (loc == "zh_CN" || loc == "zh_TW") {
			return name
		}
	}
	for name, loc := range voices {
		if loc == "zh_CN" || loc == "zh_TW" {
			return name
		}
	}
	return ""
}

// SpeakChinese pronounces a Chinese word/phrase offline in Mandarin (zh-CN) or Cantonese (zh-HK).
func SpeakChinese(text, accent string, ttsDirs []string) SpeakResult {
	text = strings.TrimSpace(text)
	accent, lang := normalizeChineseAccent(accent)
	if text == "" {
		return SpeakResult{Mode: "error", Lang: lang, Error: "empty text"}
	}

	searchDirs := append([]string{}, ttsDirs...)
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		searchDirs = append(searchDirs,
			filepath.Join(home, ".local", "share", "piper"),
			filepath.Join(home, ".local", "share", "piper-voices"),
		)
	}
	if runtime.GOOS == "linux" {
		searchDirs = append(searchDirs, "/usr/share/piper-voices", "/usr/local/share/piper-voices")
	}

	if piperBin := findPiperBinary(searchDirs); piperBin != "" {
		if modelPath := FindBestPiperChineseModel(searchDirs, accent); modelPath != "" {
			if wav, err := synthPiper(piperBin, modelPath, text); err == nil && len(wav) > 44 {
				return SpeakResult{
					Mode:        "wav",
					AudioBase64: base64.StdEncoding.EncodeToString(wav),
					Lang:        lang,
					Engine:      "piper",
					Voice:       filepath.Base(modelPath),
				}
			}
		}
	}

	if runtime.GOOS == "darwin" {
		voice := pickMacChineseVoice(accent)
		args := []string{}
		if voice != "" {
			args = append(args, "-v", voice)
		}
		args = append(args, text)
		if err := startNative(exec.Command("say", args...)); err == nil {
			return SpeakResult{
				Mode:   "native",
				Lang:   lang,
				Engine: "say",
				Voice:  voice,
			}
		}
	}

	if runtime.GOOS == "linux" {
		if bin, err := exec.LookPath("espeak-ng"); err == nil {
			v := "cmn"
			if accent == "cantonese" {
				v = "yue"
			}
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			if wav, runErr := exec.CommandContext(ctx, bin, "-v", v, "--stdout", text).Output(); runErr == nil && len(wav) > 44 {
				return SpeakResult{
					Mode:        "wav",
					AudioBase64: base64.StdEncoding.EncodeToString(wav),
					Lang:        lang,
					Engine:      "espeak-ng",
					Voice:       v,
				}
			}
		}
		if bin, err := exec.LookPath("spd-say"); err == nil {
			if err := startNative(exec.Command(bin, "-l", lang, text)); err == nil {
				return SpeakResult{
					Mode:   "native",
					Lang:   lang,
					Engine: "spd-say",
					Voice:  lang,
				}
			}
		}
	}

	return SpeakResult{
		Mode:   "web",
		Lang:   lang,
		Engine: "web",
	}
}
