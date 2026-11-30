package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	repo   = "eliranwong/biblematedesktop"
	branch = "main"
)

// Status is what the window shows after looking at the published build.
type Status struct {
	State string `json:"state"`
	SHA   string `json:"sha"`
}

type record struct {
	SHA  string `json:"sha"`
	Path string `json:"path"`
}

type remoteFile struct {
	SHA         string `json:"sha"`
	DownloadURL string `json:"download_url"`
	Type        string `json:"type"`
}

var client = &http.Client{
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       30 * time.Second,
	},
}

func init() {
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("too many redirects")
		}
		switch req.URL.Host {
		case "github.com", "api.github.com", "raw.githubusercontent.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com":
			return nil
		default:
			return fmt.Errorf("redirect host %s", req.URL.Host)
		}
	}
}

// ArchiveFor is the published zip for an operating system.
func ArchiveFor(goos string) (string, bool) {
	switch goos {
	case "darwin":
		return "build/bin/macOS/BibleMateAI.zip", true
	case "windows":
		return "build/bin/Windows/BibleMateAI.exe.zip", true
	case "linux":
		return "build/bin/Linux/BibleMateAI.zip", true
	default:
		return "", false
	}
}

// Compare says whether the published file should replace this copy.
// An empty saved SHA is remembered and is not treated as an update.
func Compare(saved, remote string) string {
	if remote == "" {
		return "offline"
	}
	if saved == "" {
		return "recorded"
	}
	if saved == remote {
		return "current"
	}
	return "available"
}

// Check looks at the published zip for this system. The first time it sees a
// file, it remembers that file and leaves the running copy in place.
func Check(ctx context.Context, userDir string) Status {
	if _, _, ok := installTarget(); !ok {
		return Status{State: "skipped"}
	}
	remote, err := published(ctx)
	if err != nil || remote.SHA == "" {
		return Status{State: "offline"}
	}
	saved := loadRecord(userDir)
	state := Compare(saved.SHA, remote.SHA)
	if state == "recorded" {
		_ = saveRecord(userDir, record{SHA: remote.SHA, Path: saved.Path})
	}
	return Status{State: state, SHA: remote.SHA}
}

func published(ctx context.Context) (remoteFile, error) {
	rel, ok := ArchiveFor(runtime.GOOS)
	if !ok {
		return remoteFile{}, fmt.Errorf("no published build for %s", runtime.GOOS)
	}
	raw := fmt.Sprintf("https://api.github.com/repos/%s/contents/%s?ref=%s", repo, rel, branch)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return remoteFile{}, err
	}
	req.Header.Set("User-Agent", "BibleMateAI")
	req.Header.Set("Accept", "application/vnd.github+json")
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	} else if token := os.Getenv("GH_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := client.Do(req)
	if err != nil {
		return remoteFile{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return remoteFile{}, err
	}
	if res.StatusCode != http.StatusOK {
		return remoteFile{}, fmt.Errorf("github status %d", res.StatusCode)
	}
	var file remoteFile
	if err := json.Unmarshal(body, &file); err != nil {
		return remoteFile{}, err
	}
	if file.Type != "" && file.Type != "file" {
		return remoteFile{}, fmt.Errorf("published path is %s", file.Type)
	}
	if file.DownloadURL == "" {
		file.DownloadURL = "https://github.com/" + repo + "/raw/" + branch + "/" + rel
	}
	if !trustedDownload(file.DownloadURL) {
		return remoteFile{}, fmt.Errorf("unexpected download url")
	}
	return file, nil
}

func trustedDownload(raw string) bool {
	rel, ok := ArchiveFor(runtime.GOOS)
	if !ok {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	want := "/" + rel
	switch u.Host {
	case "github.com":
		return strings.HasPrefix(u.Path, "/"+repo+"/raw/") && strings.HasSuffix(u.Path, want)
	case "raw.githubusercontent.com":
		return strings.HasPrefix(u.Path, "/"+repo+"/") && strings.HasSuffix(u.Path, want)
	default:
		return false
	}
}

func recordPath(userDir string) string {
	return filepath.Join(userDir, ".app_release.json")
}

func loadRecord(userDir string) record {
	raw, err := os.ReadFile(recordPath(userDir))
	if err != nil {
		return record{}
	}
	var rec record
	_ = json.Unmarshal(raw, &rec)
	return rec
}

func saveRecord(userDir string, rec record) error {
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		return err
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return os.WriteFile(recordPath(userDir), append(raw, '\n'), 0o644)
}
