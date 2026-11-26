package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type StreamRequest struct {
	Backend     string    `json:"backend"` // openai, anthropic, gemini, ollama, groq, xai, deepseek, mistral, openrouter, custom
	Model       string    `json:"model"`
	Endpoint    string    `json:"endpoint"`
	APIKey      string    `json:"api_key"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens"`
	Temperature float64   `json:"temperature"`
}

type Client struct {
	mu     sync.Mutex
	cancel context.CancelFunc
}

func NewClient() *Client {
	return &Client{}
}

func (c *Client) Cancel() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
	}
}

func (c *Client) StreamChat(parentCtx context.Context, req StreamRequest, onChunk func(string)) (string, error) {
	c.Cancel()
	ctx, cancel := context.WithCancel(parentCtx)
	c.mu.Lock()
	c.cancel = cancel
	c.mu.Unlock()
	defer c.Cancel()

	if req.MaxTokens <= 0 {
		req.MaxTokens = 4096
	}
	backend := strings.ToLower(strings.TrimSpace(req.Backend))
	if backend == "" || backend == "default" {
		backend = "openai"
	}

	switch backend {
	case "anthropic":
		return streamAnthropic(ctx, req, onChunk)
	case "gemini", "googleai", "genai":
		return streamGemini(ctx, req, onChunk)
	case "ollama":
		return streamOllama(ctx, req, onChunk)
	default:
		return streamOpenAICompat(ctx, backend, req, onChunk)
	}
}

func resolveOpenAIEndpointAndModel(backend, endpoint, model string) (string, string) {
	if endpoint != "" {
		if !strings.HasSuffix(endpoint, "/chat/completions") {
			endpoint = strings.TrimRight(endpoint, "/") + "/chat/completions"
		}
		return endpoint, model
	}
	switch backend {
	case "groq":
		if model == "" {
			model = "llama-3.3-70b-versatile"
		}
		return "https://api.groq.com/openai/v1/chat/completions", model
	case "xai":
		if model == "" {
			model = "grok-3-latest"
		}
		return "https://api.x.ai/v1/chat/completions", model
	case "deepseek":
		if model == "" {
			model = "deepseek-chat"
		}
		return "https://api.deepseek.com/chat/completions", model
	case "mistral":
		if model == "" {
			model = "mistral-large-latest"
		}
		return "https://api.mistral.ai/v1/chat/completions", model
	case "openrouter":
		if model == "" {
			model = "openai/gpt-4o-mini"
		}
		return "https://openrouter.ai/api/v1/chat/completions", model
	default:
		if model == "" {
			model = "gpt-4o-mini"
		}
		return "https://api.openai.com/v1/chat/completions", model
	}
}

func streamOpenAICompat(ctx context.Context, backend string, req StreamRequest, onChunk func(string)) (string, error) {
	endpoint, model := resolveOpenAIEndpointAndModel(backend, req.Endpoint, req.Model)
	payload := map[string]any{
		"model":       model,
		"messages":    req.Messages,
		"max_tokens":  req.MaxTokens,
		"temperature": req.Temperature,
		"stream":      true,
	}
	body, _ := json.Marshal(payload)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if req.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+req.APIKey)
	}

	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(b))
	}

	var full strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var evt struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(data), &evt) == nil && len(evt.Choices) > 0 {
			chunk := evt.Choices[0].Delta.Content
			if chunk != "" {
				full.WriteString(chunk)
				onChunk(chunk)
			}
		}
	}
	return full.String(), scanner.Err()
}

func streamAnthropic(ctx context.Context, req StreamRequest, onChunk func(string)) (string, error) {
	model := req.Model
	if model == "" {
		model = "claude-3-7-sonnet-latest"
	}
	var sysPrompt string
	var msgs []Message
	for _, m := range req.Messages {
		if m.Role == "system" {
			sysPrompt = m.Content
		} else {
			msgs = append(msgs, m)
		}
	}
	payload := map[string]any{
		"model":       model,
		"max_tokens":  req.MaxTokens,
		"temperature": req.Temperature,
		"messages":    msgs,
		"stream":      true,
	}
	if sysPrompt != "" {
		payload["system"] = sysPrompt
	}
	body, _ := json.Marshal(payload)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", req.APIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(b))
	}

	var full strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		var evt struct {
			Type  string `json:"type"`
			Delta struct {
				Text string `json:"text"`
			} `json:"delta"`
		}
		if json.Unmarshal([]byte(data), &evt) == nil && evt.Delta.Text != "" {
			full.WriteString(evt.Delta.Text)
			onChunk(evt.Delta.Text)
		}
	}
	return full.String(), scanner.Err()
}

func streamGemini(ctx context.Context, req StreamRequest, onChunk func(string)) (string, error) {
	model := req.Model
	if model == "" {
		model = "gemini-2.5-flash"
	}
	var contents []map[string]any
	var sysInstr string
	for _, m := range req.Messages {
		if m.Role == "system" {
			sysInstr = m.Content
			continue
		}
		role := "user"
		if m.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, map[string]any{
			"role":  role,
			"parts": []map[string]string{{"text": m.Content}},
		})
	}
	payload := map[string]any{
		"contents": contents,
		"generationConfig": map[string]any{
			"temperature":     req.Temperature,
			"maxOutputTokens": req.MaxTokens,
		},
	}
	if sysInstr != "" {
		payload["systemInstruction"] = map[string]any{"parts": []map[string]string{{"text": sysInstr}}}
	}
	body, _ := json.Marshal(payload)
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:streamGenerateContent?alt=sse&key=%s", model, req.APIKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(b))
	}

	var full strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		var evt struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if json.Unmarshal([]byte(data), &evt) == nil && len(evt.Candidates) > 0 {
			for _, p := range evt.Candidates[0].Content.Parts {
				if p.Text != "" {
					full.WriteString(p.Text)
					onChunk(p.Text)
				}
			}
		}
	}
	return full.String(), scanner.Err()
}

func streamOllama(ctx context.Context, req StreamRequest, onChunk func(string)) (string, error) {
	endpoint := req.Endpoint
	if endpoint == "" {
		endpoint = "http://localhost:11434/api/chat"
	}
	model := req.Model
	if model == "" {
		model = "llama3.2"
	}
	payload := map[string]any{
		"model":    model,
		"messages": req.Messages,
		"stream":   true,
	}
	body, _ := json.Marshal(payload)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var full strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		var evt struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(scanner.Bytes(), &evt) == nil && evt.Message.Content != "" {
			full.WriteString(evt.Message.Content)
			onChunk(evt.Message.Content)
		}
	}
	return full.String(), scanner.Err()
}

// AvailableWorkspaceBackends checks ~/biblemate for agentic workspace scripts.
func AvailableWorkspaceBackends(workspaceDir string) map[string]string {
	candidates := map[string]string{
		"agy":        "web_app_agy.py",
		"claude":     "web_app_claude.py",
		"codex":      "web_app_codex.py",
		"grok":       "web_app_grok.py",
		"gemini_api": "web_app_gemini_api_key.py",
	}
	out := map[string]string{}
	for k, fn := range candidates {
		p := filepath.Join(workspaceDir, fn)
		if _, err := os.Stat(p); err == nil {
			out[k] = p
		}
	}
	return out
}

// StreamWorkspaceCLI runs an installed agentic CLI (agy, claude, codex, grok) and streams parsed events.
func (c *Client) StreamWorkspaceCLI(parentCtx context.Context, workspaceDir, backend, prompt string, onEvent func(kind, content string)) error {
	c.Cancel()
	ctx, cancel := context.WithCancel(parentCtx)
	c.mu.Lock()
	c.cancel = cancel
	c.mu.Unlock()
	defer c.Cancel()

	var cmd *exec.Cmd
	switch backend {
	case "claude":
		cmd = exec.CommandContext(ctx, "claude", "-p", "--output-format", "stream-json", "--verbose", prompt)
	case "codex":
		cmd = exec.CommandContext(ctx, "codex", "exec", "--skip-git-repo-check", "--json", prompt)
	case "grok":
		cmd = exec.CommandContext(ctx, "grok", "-p", prompt)
	default:
		cmd = exec.CommandContext(ctx, "agy", "-p", "--output-format", "stream-json", prompt)
	}
	cmd.Dir = workspaceDir

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		return err
	}

	if stderr != nil {
		go func() {
			sc := bufio.NewScanner(stderr)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if line != "" {
					onEvent("thinking", line+"\n")
				}
			}
		}()
	}

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 128*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "{") {
			onEvent("text", line+"\n")
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(line), &obj) != nil {
			onEvent("text", line+"\n")
			continue
		}
		parseStreamJSONEvent(obj, onEvent)
	}
	return cmd.Wait()
}

func parseStreamJSONEvent(obj map[string]any, onEvent func(kind, content string)) {
	// Direct thinking / thought fields
	if th, ok := obj["thinking"].(string); ok && th != "" {
		onEvent("thinking", th+"\n\n")
	}
	if th, ok := obj["thought"].(string); ok && th != "" {
		onEvent("thinking", th+"\n\n")
	}

	// Claude / Agy stream-json assistant or delta messages
	evType, _ := obj["type"].(string)
	if evType == "assistant" {
		if msg, ok := obj["message"].(map[string]any); ok {
			if parts, ok := msg["content"].([]any); ok {
				for _, p := range parts {
					pm, _ := p.(map[string]any)
					pt, _ := pm["type"].(string)
					switch pt {
					case "thinking":
						if t, _ := pm["thinking"].(string); t != "" {
							onEvent("thinking", t+"\n\n")
						}
					case "tool_use":
						name, _ := pm["name"].(string)
						onEvent("tool", fmt.Sprintf("Using tool: %s", name))
					case "text":
						if t, _ := pm["text"].(string); t != "" {
							onEvent("text", t)
						}
					}
				}
				return
			}
		}
	}

	if evType == "content_block_delta" {
		if delta, ok := obj["delta"].(map[string]any); ok {
			dt, _ := delta["type"].(string)
			if dt == "thinking_delta" {
				if t, _ := delta["thinking"].(string); t != "" {
					onEvent("thinking", t)
				}
				return
			}
			if dt == "text_delta" {
				if t, _ := delta["text"].(string); t != "" {
					onEvent("text", t)
				}
				return
			}
		}
	}

	if evType == "result" {
		if res, ok := obj["result"].(string); ok && res != "" {
			onEvent("replace_text", res)
			return
		}
	}

	// Codex JSON events
	if item, ok := obj["item"].(map[string]any); ok {
		it, _ := item["type"].(string)
		if it == "reasoning" {
			if t, _ := item["text"].(string); t != "" {
				onEvent("thinking", t+"\n\n")
			}
			return
		}
		if it == "agent_message" {
			if t, _ := item["text"].(string); t != "" {
				onEvent("text", t+"\n")
			}
			return
		}
	}

	if t, ok := obj["text"].(string); ok && t != "" {
		onEvent("text", t)
	} else if c, ok := obj["content"].(string); ok && c != "" {
		onEvent("text", c)
	}
}
