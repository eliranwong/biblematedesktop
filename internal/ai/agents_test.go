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

func TestStreamEventsFromEachCLI(t *testing.T) {
	var kinds []string
	on := func(kind, content string) {
		if content == "" {
			t.Fatalf("empty %s", kind)
		}
		kinds = append(kinds, kind+":"+content)
	}
	parseStreamJSONEvent(map[string]any{"type": "thought", "data": "weighing the verse"}, on)
	parseStreamJSONEvent(map[string]any{"type": "text", "data": "The verse says"}, on)
	parseStreamJSONEvent(map[string]any{"type": "tool_call", "toolName": "bash", "rawInput": map[string]any{"command": "rg love"}}, on)
	parseStreamJSONEvent(map[string]any{
		"event": "step_update",
		"step_update": map[string]any{
			"step_type":      "agent_response",
			"text_delta":     "In the beginning",
			"thinking_delta": "opening line",
		},
	}, on)
	parseStreamJSONEvent(map[string]any{
		"type": "item.completed",
		"item": map[string]any{"type": "reasoning", "text": []any{map[string]any{"text": "the author is Paul"}}},
	}, on)
	joined := strings.Join(kinds, "\n")
	for _, want := range []string{"thinking:weighing the verse", "text:The verse says", "tool:Executing: bash", "text:In the beginning", "thinking:opening line", "thinking_item:reasoning\nthe author is Paul"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %s in %s", want, joined)
		}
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

func TestAgyTranscriptThinking(t *testing.T) {
	dir := t.TempDir()
	logs := filepath.Join(dir, "brain", "conv-1", ".system_generated", "logs")
	if err := os.MkdirAll(logs, 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"type":"PLANNER_RESPONSE","step_index":2,"thinking":"weigh the verse","tool_calls":[{"name":"view_file","args":{"path":"John.txt"}}]}` + "\n"
	if err := os.WriteFile(filepath.Join(logs, "transcript.jsonl"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	steps := readAgyTranscript("conv-1", []string{dir})
	if len(steps) != 1 || steps[0].Thinking != "weigh the verse" || !strings.Contains(steps[0].Tool, "view_file") || !strings.Contains(steps[0].Tool, "John.txt") {
		t.Fatalf("steps = %#v", steps)
	}
}

func TestCodexFinalDropsMatchingProgress(t *testing.T) {
	board := &thoughtBoard{text: map[string]string{}, pending: map[string]string{}}
	board.set("r1", "checking the lexicon", false)
	board.set("m1", "John 3:16 means love.", true)
	left := board.dropMatching("John 3:16 means love.")
	if left != "checking the lexicon" {
		t.Fatalf("left = %q", left)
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
