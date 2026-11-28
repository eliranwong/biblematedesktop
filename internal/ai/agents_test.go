package ai

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParsePersonas(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "agents.md")
	body := "# AI Team\n\n## Passionate Evangelist\nSpeak plainly.\n### Role\nPreacher\n\n## Context Analyst\nTrace the setting.\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got := ParsePersonas(path)
	if len(got) != 3 || got[0].Name != "Auto" || got[1].Name != "Passionate Evangelist" {
		t.Fatalf("personas = %#v", got)
	}
	if !strings.Contains(got[1].Description, "Speak plainly") || strings.Contains(got[1].Description, "Preacher") {
		t.Fatalf("description = %q", got[1].Description)
	}
}

func TestPlanWorkspaceLaunch(t *testing.T) {
	args, stdin, err := PlanWorkspaceLaunch("codex", "/ws", "hello", "", "")
	if err != nil || stdin != "hello" || !containsArg(args, "exec") || containsArg(args, "resume") {
		t.Fatalf("codex args=%v stdin=%q err=%v", args, stdin, err)
	}
	args, stdin, err = PlanWorkspaceLaunch("codex", "/ws", "hello", "sess", "")
	if err != nil || stdin != "hello" || !containsArg(args, "resume") {
		t.Fatalf("codex resume args=%v err=%v", args, err)
	}

	args, stdin, err = PlanWorkspaceLaunch("grok", "/ws", "hello", "sess", "/tmp/p.txt")
	if err != nil || stdin != "" || !containsArg(args, "--prompt-file") || !containsArg(args, "--resume") {
		t.Fatalf("grok args=%v err=%v", args, err)
	}
	if _, _, err := PlanWorkspaceLaunch("grok", "/ws", "hello", "", ""); err == nil {
		t.Fatal("grok without a prompt file should fail")
	}

	args, _, err = PlanWorkspaceLaunch("claude", "/ws", "hello", "", "")
	if err != nil || len(args) < 2 || args[len(args)-2] != "--" || args[len(args)-1] != "hello" {
		t.Fatalf("claude args=%v err=%v", args, err)
	}
	args, _, err = PlanWorkspaceLaunch("agy", "/ws", "hello", "conv", "")
	if err != nil || !containsArg(args, "--conversation") || !containsArg(args, "conv") {
		t.Fatalf("agy args=%v err=%v", args, err)
	}
	if _, _, err := PlanWorkspaceLaunch("gemini_api", "/ws", "hello", "", ""); err == nil {
		t.Fatal("gemini api backend should be rejected")
	}
}

func TestComposeAgentPromptIncludesSkill(t *testing.T) {
	got := ComposeAgentPrompt("/tmp/missing", "claude", "Auto", "bible", "> John 3:16\n\nExplain the quote.")
	if !strings.Contains(got, ".claude/skills/bible/SKILL.md") || !strings.Contains(got, "> John 3:16") {
		t.Fatalf("prompt = %s", got)
	}
	if strings.Contains(got, "Adopt this persona") {
		t.Fatal("Auto should not force a persona")
	}
}

func TestAgentCommandEnvIncludesInstallDirs(t *testing.T) {
	env := agentCommandEnv()
	var path string
	for _, entry := range env {
		if strings.HasPrefix(entry, "PATH=") {
			path = entry
			break
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(home, ".local", "bin"), filepath.Join(home, ".grok", "bin")} {
		if !strings.Contains(path, dir) {
			t.Fatalf("PATH missing %s: %s", dir, path)
		}
	}
}

func containsArg(args []string, want string) bool {
	for _, arg := range args {
		if arg == want {
			return true
		}
	}
	return false
}
