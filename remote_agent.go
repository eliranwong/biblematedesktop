package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) isRemoteAgentMode() bool {
	return strings.TrimSpace(a.cfg.GetSettings().AgentMode) == "remote"
}

func (a *App) hasRemoteAgent() (string, string) {
	if !a.isRemoteAgentMode() {
		return "", ""
	}
	s := a.cfg.GetSettings()
	base := strings.TrimRight(strings.TrimSpace(s.RemoteAgentURL), "/")
	if base != "" && !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "http://" + base
	}
	tok := strings.TrimSpace(s.RemoteAgentToken)
	return base, tok
}

func remoteRPC[T any](ctx context.Context, baseURL, token, method string, args ...any) (T, error) {
	return remoteRPCWithTimeout[T](ctx, 20*time.Second, baseURL, token, method, args...)
}

func remoteRPCWithTimeout[T any](ctx context.Context, timeout time.Duration, baseURL, token, method string, args ...any) (T, error) {
	var zero T
	payload, err := json.Marshal(map[string]any{"args": args})
	if err != nil {
		return zero, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/rpc/"+method, bytes.NewReader(payload))
	if err != nil {
		return zero, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, err
	}
	var env struct {
		Result T      `json:"result"`
		Error  string `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return zero, fmt.Errorf("remote %s invalid response (%d): %s", method, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if env.Error != "" {
		return zero, fmt.Errorf("%s", env.Error)
	}
	if resp.StatusCode >= 400 {
		return zero, fmt.Errorf("remote %s HTTP %d", method, resp.StatusCode)
	}
	return env.Result, nil
}

func remoteEventsWSURL(baseURL, token string) (string, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		u.Scheme = "wss"
	default:
		u.Scheme = "ws"
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/events"
	if token != "" {
		q := u.Query()
		q.Set("token", token)
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}

func (a *App) streamRemoteAgent(streamID, baseURL, token, backend, prompt, persona, skill string) error {
	wsURL, err := remoteEventsWSURL(baseURL, token)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.remoteCancelMu.Lock()
	if a.remoteCancel != nil {
		a.remoteCancel()
	}
	a.remoteCancel = cancel
	a.remoteCancelMu.Unlock()
	defer func() {
		cancel()
		a.remoteCancelMu.Lock()
		a.remoteCancel = nil
		a.remoteCancelMu.Unlock()
	}()

	headers := http.Header{}
	if token != "" {
		headers.Set("Authorization", "Bearer "+token)
	}
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, headers)
	if err != nil {
		errStr := fmt.Sprintf("Remote Agent connection failed: %v", err)
		runtime.EventsEmit(a.ctx, "workspace:event", map[string]string{"id": streamID, "kind": "done", "content": errStr})
		return err
	}
	defer conn.Close()

	var sawDone atomic.Bool
	doneCh := make(chan struct{})
	go func() {
		defer close(doneCh)
		for {
			var msg struct {
				Event string `json:"event"`
				Args  []struct {
					ID      string `json:"id"`
					Kind    string `json:"kind"`
					Content string `json:"content"`
				} `json:"args"`
			}
			if err := conn.ReadJSON(&msg); err != nil {
				return
			}
			if msg.Event != "workspace:event" || len(msg.Args) == 0 {
				continue
			}
			ev := msg.Args[0]
			if ev.ID != streamID {
				continue
			}
			if ev.Kind == "done" {
				sawDone.Store(true)
			}
			runtime.EventsEmit(a.ctx, "workspace:event", map[string]string{
				"id":      ev.ID,
				"kind":    ev.Kind,
				"content": ev.Content,
			})
			if ev.Kind == "done" {
				return
			}
		}
	}()

	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	_, rpcErr := remoteRPCWithTimeout[any](ctx, 0, baseURL, token, "StreamWorkspacePrompt", streamID, backend, prompt, persona, skill)
	if rpcErr != nil {
		if !sawDone.Swap(true) {
			runtime.EventsEmit(a.ctx, "workspace:event", map[string]string{"id": streamID, "kind": "done", "content": rpcErr.Error()})
		}
		return rpcErr
	}
	select {
	case <-doneCh:
	case <-time.After(2 * time.Second):
	case <-ctx.Done():
	}
	if !sawDone.Swap(true) {
		runtime.EventsEmit(a.ctx, "workspace:event", map[string]string{"id": streamID, "kind": "done", "content": ""})
	}
	return nil
}
