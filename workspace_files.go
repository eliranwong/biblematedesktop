package main

import (
	"encoding/base64"
	"fmt"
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

// WorkspaceDoc is a file opened from that tree.
type WorkspaceDoc struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Text  string `json:"text"`
	Image string `json:"image"`
}

func (a *App) ListWorkspaceFiles() []WorkspaceNode {
	nodes := listWorkspaceTree(a.cfg.UserDir)
	if nodes == nil {
		return []WorkspaceNode{}
	}
	return nodes
}

func (a *App) ReadWorkspaceFile(rel string) (WorkspaceDoc, error) {
	return readWorkspaceDoc(a.cfg.UserDir, rel)
}

func (a *App) SaveWorkspaceFile(rel, content string) error {
	return saveWorkspaceMarkdown(a.cfg.UserDir, rel, content)
}

func (a *App) ExportWorkspaceFile(rel string) (string, error) {
	full, err := workspaceFile(a.cfg.UserDir, rel)
	if err != nil {
		return "", err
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
