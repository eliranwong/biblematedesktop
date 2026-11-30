package main

import (
	"encoding/base64"
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// WorkspaceNode is one file or folder in the agent study tree.
type WorkspaceNode struct {
	ID       string          `json:"id"`
	Label    string          `json:"label"`
	Dir      bool            `json:"dir,omitempty"`
	Children []WorkspaceNode `json:"children,omitempty"`
}

// WorkspaceDoc is a file opened from that tree or from a link in an Agents reply.
// Path is relative to ~/biblemate when the file lives there.
type WorkspaceDoc struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Text  string `json:"text"`
	Image string `json:"image"`
	Path  string `json:"path"`
}

func (a *App) ListWorkspaceFiles() []WorkspaceNode {
	nodes := listWorkspaceTree(a.cfg.UserDir)
	if nodes == nil {
		return []WorkspaceNode{}
	}
	return nodes
}

func (a *App) ReadWorkspaceFile(rel string) (WorkspaceDoc, error) {
	doc, err := readWorkspaceDoc(a.cfg.UserDir, rel)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	doc.Path = filepath.ToSlash(rel)
	return doc, nil
}

// ReadAgentFileLink opens a path from an Agents reply in the same reader as the file tree.
// A relative path starts at ~/biblemate. An absolute path or a file URL names the file itself.
func (a *App) ReadAgentFileLink(href string) (WorkspaceDoc, error) {
	return readAgentFileLink(a.cfg.UserDir, href)
}

func (a *App) SaveWorkspaceFile(rel, content string) error {
	return saveWorkspaceMarkdown(a.cfg.UserDir, rel, content)
}

func (a *App) ExportWorkspaceFile(rel string) (string, error) {
	full, err := workspaceFile(a.cfg.UserDir, rel)
	if err != nil {
		home, _ := os.UserHomeDir()
		gotRel, gotFull, rerr := resolveAgentFile(a.cfg.UserDir, rel, home)
		if rerr != nil {
			return "", err
		}
		if gotRel != "" {
			full, err = workspaceFile(a.cfg.UserDir, gotRel)
			if err != nil {
				return "", err
			}
		} else {
			full = gotFull
		}
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return "", err
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: filepath.Base(full),
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, os.WriteFile(path, data, 0o644)
}

func listWorkspaceTree(root string) []WorkspaceNode {
	var nodes []WorkspaceNode
	for _, folder := range []string{"biblemate", "bibles", "images", "export", "docs", "notes"} {
		full := filepath.Join(root, folder)
		info, err := os.Stat(full)
		if err != nil || !info.IsDir() {
			continue
		}
		if node, ok := workspaceNode(root, folder); ok {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

func workspaceNode(root, rel string) (WorkspaceNode, bool) {
	full := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Stat(full)
	if err != nil {
		return WorkspaceNode{}, false
	}
	name := filepath.Base(rel)
	if info.IsDir() {
		entries, err := os.ReadDir(full)
		if err != nil {
			return WorkspaceNode{}, false
		}
		var children []WorkspaceNode
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			childRel := filepath.ToSlash(filepath.Join(rel, entry.Name()))
			if child, ok := workspaceNode(root, childRel); ok {
				children = append(children, child)
			}
		}
		sortWorkspaceNodes(children, strings.HasPrefix(rel, "biblemate"))
		return WorkspaceNode{ID: filepath.ToSlash(rel), Label: name, Dir: true, Children: children}, true
	}
	if !workspaceFileVisible(rel) {
		return WorkspaceNode{}, false
	}
	return WorkspaceNode{ID: filepath.ToSlash(rel), Label: name}, true
}

func workspaceFileVisible(rel string) bool {
	rel = filepath.ToSlash(rel)
	base := strings.ToLower(filepath.Base(rel))
	top := rel
	if i := strings.IndexByte(rel, '/'); i >= 0 {
		top = rel[:i]
	}
	switch top {
	case "images":
		return strings.HasSuffix(base, ".png") || strings.HasSuffix(base, ".jpg") || strings.HasSuffix(base, ".jpeg") || strings.HasSuffix(base, ".md")
	case "export":
		return strings.HasSuffix(base, ".md") || strings.HasSuffix(base, ".docx")
	case "docs", "biblemate", "bibles", "notes":
		return strings.HasSuffix(base, ".md")
	default:
		return false
	}
}

func sortWorkspaceNodes(nodes []WorkspaceNode, reverse bool) {
	sort.SliceStable(nodes, func(i, j int) bool {
		if reverse {
			return nodes[i].Label > nodes[j].Label
		}
		return nodes[i].Label < nodes[j].Label
	})
}

func readWorkspaceDoc(root, rel string) (WorkspaceDoc, error) {
	full, err := workspaceFile(root, rel)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		return WorkspaceDoc{}, fmt.Errorf("file not found")
	}
	if info.Size() > 12<<20 {
		return WorkspaceDoc{}, fmt.Errorf("file is too large to open here")
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	return docFromFile(full, data)
}

func docFromFile(full string, data []byte) (WorkspaceDoc, error) {
	name := filepath.Base(full)
	lower := strings.ToLower(name)
	doc := WorkspaceDoc{Name: name}
	switch {
	case strings.HasSuffix(lower, ".md"):
		doc.Kind = "md"
		doc.Text = string(data)
	case strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg"):
		mime := "image/jpeg"
		if strings.HasSuffix(lower, ".png") {
			mime = "image/png"
		}
		doc.Kind = "image"
		doc.Image = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
	case strings.HasSuffix(lower, ".docx"):
		doc.Kind = "docx"
	default:
		return WorkspaceDoc{}, fmt.Errorf("this file cannot be opened here")
	}
	return doc, nil
}

func readAgentFileLink(root, href string) (WorkspaceDoc, error) {
	home, _ := os.UserHomeDir()
	rel, full, err := resolveAgentFile(root, href, home)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	if rel != "" {
		doc, err := readWorkspaceDoc(root, rel)
		if err != nil {
			return WorkspaceDoc{}, err
		}
		doc.Path = rel
		return doc, nil
	}
	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		return WorkspaceDoc{}, fmt.Errorf("file not found")
	}
	if info.Size() > 12<<20 {
		return WorkspaceDoc{}, fmt.Errorf("file is too large to open here")
	}
	if !agentFileKind(full) {
		return WorkspaceDoc{}, fmt.Errorf("this file cannot be opened here")
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	doc, err := docFromFile(full, data)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	doc.Path = full
	return doc, nil
}

func agentFileKind(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") || strings.HasSuffix(lower, ".docx")
}

// resolveAgentFile turns a reply link into a workspace-relative path, or an absolute file.
// rel is set when the file is inside root. full is always the file to read.
func resolveAgentFile(root, href, home string) (rel, full string, err error) {
	href = strings.TrimSpace(html.UnescapeString(href))
	href = strings.Trim(href, `"'`)
	href = strings.ReplaceAll(href, "\\", "/")
	lower := strings.ToLower(href)
	if href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(href, "//") {
		return "", "", fmt.Errorf("file not found")
	}
	if strings.HasPrefix(lower, "file:") {
		u, perr := url.Parse(href)
		if perr != nil || u.Path == "" {
			return "", "", fmt.Errorf("file not found")
		}
		href = u.Path
	} else if i := strings.IndexAny(href, "?#"); i >= 0 {
		href = href[:i]
	}
	if decoded, derr := url.PathUnescape(href); derr == nil {
		href = decoded
	}
	href = strings.TrimSpace(href)
	if href == "~" || strings.HasPrefix(href, "~/") {
		if home == "" {
			return "", "", fmt.Errorf("file not found")
		}
		if href == "~" {
			href = home
		} else {
			href = filepath.Join(home, href[2:])
		}
	}
	root = filepath.Clean(root)
	if filepath.IsAbs(href) {
		full = filepath.Clean(href)
		if rel, ok := pathInside(root, full); ok {
			return rel, full, nil
		}
		return "", full, nil
	}
	rel = strings.TrimPrefix(filepath.ToSlash(filepath.Clean(href)), "/")
	rel = strings.TrimPrefix(rel, "./")
	if rel == "" || rel == "." || rel == ".." || strings.HasPrefix(rel, "../") || strings.Contains(rel, "/../") {
		return "", "", fmt.Errorf("file not found")
	}
	full = filepath.Join(root, filepath.FromSlash(rel))
	rel, ok := pathInside(root, full)
	if !ok {
		return "", "", fmt.Errorf("file not found")
	}
	return rel, full, nil
}

func pathInside(root, full string) (string, bool) {
	root = filepath.Clean(root)
	full = filepath.Clean(full)
	if full == root {
		return "", false
	}
	sep := string(os.PathSeparator)
	if !strings.HasPrefix(full, root+sep) {
		return "", false
	}
	return filepath.ToSlash(strings.TrimPrefix(full, root+sep)), true
}

func saveWorkspaceMarkdown(root, rel, content string) error {
	if !workspaceEditable(rel) {
		return fmt.Errorf("this file cannot be edited")
	}
	full, err := workspaceFile(root, rel)
	if err != nil {
		return err
	}
	if !strings.HasSuffix(strings.ToLower(full), ".md") {
		return fmt.Errorf("only a markdown file can be edited")
	}
	return os.WriteFile(full, []byte(content), 0o644)
}

func workspaceEditable(rel string) bool {
	rel = filepath.ToSlash(strings.TrimSpace(rel))
	if rel == "" || strings.Contains(rel, "..") {
		return false
	}
	base := strings.ToLower(filepath.Base(rel))
	if base == "readme.md" {
		return false
	}
	lower := strings.ToLower(rel)
	if lower == "docs" || strings.HasPrefix(lower, "docs/") {
		return false
	}
	if lower == "images/timelines" || strings.HasPrefix(lower, "images/timelines/") {
		return false
	}
	protected := map[string]bool{
		"biblemate": true, "bibles": true, "export": true, "export/md": true, "export/docx": true,
		"images": true, "notes": true,
	}
	if protected[lower] {
		return false
	}
	for _, root := range []string{"biblemate/", "bibles/", "export/", "images/", "notes/"} {
		if strings.HasPrefix(lower, root) && strings.HasSuffix(lower, ".md") {
			return true
		}
	}
	return false
}

func workspaceFile(root, rel string) (string, error) {
	rel = filepath.ToSlash(strings.TrimSpace(rel))
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" || strings.Contains(rel, "..") || !workspaceFileVisible(rel) {
		return "", fmt.Errorf("file not found")
	}
	full := filepath.Join(root, filepath.FromSlash(rel))
	cleanRoot := filepath.Clean(root)
	cleanFull := filepath.Clean(full)
	if cleanFull != cleanRoot && !strings.HasPrefix(cleanFull, cleanRoot+string(os.PathSeparator)) {
		return "", fmt.Errorf("file not found")
	}
	return cleanFull, nil
}
