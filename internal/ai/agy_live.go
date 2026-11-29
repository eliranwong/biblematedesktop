package ai

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// watchAgyLive reads the Antigravity transcript while a turn is running.
// The CLI writes PLANNER_RESPONSE steps there, including the thinking
// monologue and the tool it is about to run. The stream itself often
// arrives only after the step is finished.
func watchAgyLive(ctx context.Context, conversationID func() string, onEvent func(kind, content string)) {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	lastThinking := ""
	lastTool := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			id := strings.TrimSpace(conversationID())
			if id == "" {
				continue
			}
			steps := readAgyTranscript(id, agyDataDirs())
			var thoughts []string
			tool := ""
			for _, step := range steps {
				if step.Thinking != "" {
					thoughts = append(thoughts, step.Thinking)
				}
				if step.Tool != "" {
					tool = step.Tool
				}
			}
			joined := strings.Join(thoughts, "\n\n")
			if joined != "" && joined != lastThinking {
				lastThinking = joined
				onEvent("replace_thinking", joined)
			}
			if tool != "" && tool != lastTool {
				lastTool = tool
				onEvent("tool", tool)
				onEvent("log", "tool "+tool+"\n")
			}
		}
	}
}

func agyDataDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return []string{
		filepath.Join(home, ".gemini", "antigravity-cli"),
		filepath.Join(home, ".gemini", "antigravity"),
	}
}

type agyStep struct {
	Index    int
	Thinking string
	Tool     string
}

func readAgyTranscript(conversationID string, dirs []string) []agyStep {
	if conversationID == "" || strings.ContainsAny(conversationID, `/\`) {
		return nil
	}
	var path string
	for _, base := range dirs {
		logs := filepath.Join(base, "brain", conversationID, ".system_generated", "logs")
		for _, name := range []string{"transcript_full.jsonl", "transcript.jsonl"} {
			candidate := filepath.Join(logs, name)
			if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
				path = candidate
				break
			}
		}
		if path != "" {
			break
		}
	}
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var steps []agyStep
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		var obj map[string]any
		if json.Unmarshal(sc.Bytes(), &obj) != nil {
			continue
		}
		if obj["type"] != "PLANNER_RESPONSE" {
			continue
		}
		idx, _ := obj["step_index"].(float64)
		thinking, _ := obj["thinking"].(string)
		if thinking == "" {
			thinking, _ = obj["thought"].(string)
		}
		tool := ""
		if calls, ok := obj["tool_calls"].([]any); ok && len(calls) > 0 {
			if call, ok := calls[0].(map[string]any); ok {
				name, _ := call["name"].(string)
				detail := toolDetail(call["args"])
				tool = strings.TrimSpace(name)
				if detail != "" {
					if tool != "" {
						tool += " — "
					}
					tool += detail
				}
			}
		}
		if strings.TrimSpace(thinking) == "" && tool == "" {
			continue
		}
		steps = append(steps, agyStep{Index: int(idx), Thinking: strings.TrimSpace(thinking), Tool: tool})
	}
	return steps
}
