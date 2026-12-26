package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	agio "github.com/nsgo-dev/nsgo-agio"
	agioagent "github.com/nsgo-dev/nsgo-agio/agent"
	"github.com/nsgo-dev/nsgo-agio/transcript"
	"github.com/oneo-dev/locus/internal/preferences"
	"github.com/oneo-dev/locus/resources"
)

func makeTestLibrary(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	mustWrite := func(rel, content string) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("welcome/index.md", "---\ntitle: Welcome\nsummary: Intro note\n---\nHello from Locus.\n")
	mustWrite("projects/alpha/index.md", "---\ntitle: Alpha\nsummary: Project plan\n---\nAlpha body with keyword zebra.\n")
	return root
}

func waitState(t *testing.T, b agio.Backend, timeout time.Duration, pred func(agio.State) bool) agio.State {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		s := b.State()
		if pred(s) {
			return s
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for backend state; last state: %+v", s)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestSkillReplacesStaleCopyAndIsComplete(t *testing.T) {
	skillsDir := filepath.Join(t.TempDir(), "skills")
	stale := filepath.Join(skillsDir, "locus", "stale.md")
	if err := os.MkdirAll(filepath.Dir(stale), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	libDir := makeTestLibrary(t)
	// The second start replaces the copy the first one wrote.
	for range 2 {
		rt, err := New(Options{LibraryDir: libDir, SessionsDir: t.TempDir(), SkillsDir: skillsDir})
		if err != nil {
			t.Fatal(err)
		}
		if err := rt.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale skill file survived: %v", err)
	}
	bundled, err := resources.LocusSkillFS()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"SKILL.md", "references/attachments.md", "references/canvas.md"} {
		want, err := fs.ReadFile(bundled, name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(skillsDir, "locus", filepath.FromSlash(name)))
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("skill file %s differs from the bundled one: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(libDir, ".agents")); !os.IsNotExist(err) {
		t.Fatalf("skill leaked into the library: %v", err)
	}
}

func TestRuntimeLazyAndDynamicConfigAndChat(t *testing.T) {
	var hits atomic.Int32
	var gotAuth atomic.Value
	var gotModel atomic.Value
	var hasReasoningEffort atomic.Bool
	var gotRequest atomic.Value

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/v1/chat/completions" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		gotAuth.Store(r.Header.Get("Authorization"))
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		raw, _ := json.Marshal(payload)
		gotRequest.Store(string(raw))
		if m, ok := payload["model"].(string); ok {
			gotModel.Store(m)
		}
		if _, ok := payload["reasoning_effort"]; ok {
			hasReasoningEffort.Store(true)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		chunk := `{"id":"chatcmpl-1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":"Hello from fake OpenAI."},"finish_reason":null}]}`
		done := `{"id":"chatcmpl-1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`
		fmt.Fprintf(w, "data: %s\n\ndata: %s\n\ndata: [DONE]\n\n", chunk, done)
		if flusher != nil {
			flusher.Flush()
		}
	}))
	defer srv.Close()

	libDir := makeTestLibrary(t)
	sessionsDir := filepath.Join(t.TempDir(), "sessions")
	skillsDir := filepath.Join(t.TempDir(), "skills")

	rt, err := New(Options{
		LibraryDir:  libDir,
		SessionsDir: sessionsDir,
		SkillsDir:   skillsDir,
		Config:      preferences.AgentConfig{},
		HTTPClient:  srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	// Unconfigured initially: discovery finishes with no models and zero HTTP calls.
	s := waitState(t, rt.Backend(), 3*time.Second, func(s agio.State) bool { return !s.Discovering })
	if s.Ready() || len(s.Models()) != 0 {
		t.Fatalf("expected unconfigured runtime to offer no models, got %+v", s.Models())
	}
	if len(s.Tools) != 1 || s.Tools[0].Tool != agioagent.Builtin {
		t.Fatalf("expected only Builtin tool, got %+v", s.Tools)
	}
	if hits.Load() != 0 {
		t.Fatalf("expected zero upstream calls before Send, got %d", hits.Load())
	}

	// UpdateConfig refreshes model discovery dynamically.
	rt.UpdateConfig(preferences.AgentConfig{
		BaseURL: srv.URL + "/v1",
		APIKey:  "sk-test-secret",
		Model:   "gpt-4.1-mini",
	})
	s = waitState(t, rt.Backend(), 3*time.Second, func(s agio.State) bool {
		return !s.Discovering && s.Ready()
	})
	models := s.Models()
	if len(models) != 1 || models[0].ID != "gpt-4.1-mini" || models[0].Tool != agioagent.Builtin {
		t.Fatalf("unexpected models: %+v", models)
	}
	if len(models[0].Efforts) != 0 {
		t.Fatalf("expected empty Efforts so effort picker is hidden, got %+v", models[0].Efforts)
	}
	if rt.ModelKey() != agioagent.Key(agioagent.Builtin, "gpt-4.1-mini") {
		t.Fatalf("ModelKey = %q", rt.ModelKey())
	}

	// Creating a conversation is still lazy (no HTTP call, no session dir created yet).
	convID, err := rt.Backend().Create(agio.Create{Dir: libDir})
	if err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 0 {
		t.Fatalf("expected zero upstream calls after Create, got %d", hits.Load())
	}

	// Sending a message invokes the OpenAI-compatible endpoint and completes the turn.
	if err := rt.Backend().Send(convID, agio.Message{Text: "Say hello"}); err != nil {
		t.Fatal(err)
	}
	s = waitState(t, rt.Backend(), 5*time.Second, func(s agio.State) bool {
		c := s.Conversation(convID)
		return c != nil && len(c.Turns) == 1 && c.Turns[0].Status == transcript.Completed
	})
	c := s.Conversation(convID)
	final := c.Turns[0].Final()
	if final == nil || final.Text != "Hello from fake OpenAI." {
		t.Fatalf("unexpected final reply: %+v (err=%q)", final, c.Turns[0].Err)
	}
	if gotAuth.Load() != "Bearer sk-test-secret" {
		t.Fatalf("unexpected Authorization header: %v", gotAuth.Load())
	}
	// agio offers the skill by its file and the library tools by MCP name.
	request, _ := gotRequest.Load().(string)
	skillFile, _ := json.Marshal(filepath.Join(skillsDir, "locus", "SKILL.md"))
	for _, want := range []string{strings.Trim(string(skillFile), `"`), "mcp__locus__read_article", "mcp__locus__search_articles"} {
		if !strings.Contains(request, want) {
			t.Errorf("request does not offer %q", want)
		}
	}
	if gotModel.Load() != "gpt-4.1-mini" {
		t.Fatalf("unexpected model in request: %v", gotModel.Load())
	}
	if hasReasoningEffort.Load() {
		t.Fatal("reasoning_effort should not be sent when Efforts is empty")
	}

	// Changing model updates discovery again.
	rt.UpdateConfig(preferences.AgentConfig{
		BaseURL: srv.URL + "/v1",
		APIKey:  "sk-test-secret",
		Model:   "custom-local-model",
	})
	s = waitState(t, rt.Backend(), 3*time.Second, func(s agio.State) bool {
		ms := s.Models()
		return !s.Discovering && len(ms) == 1 && ms[0].ID == "custom-local-model"
	})
	if len(s.Models()) != 1 || s.Models()[0].ID != "custom-local-model" {
		t.Fatalf("model did not refresh: %+v", s.Models())
	}

	if err := rt.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	// Idempotent close.
	if err := rt.Close(); err != nil {
		t.Fatalf("second Close failed: %v", err)
	}
}

func TestRuntimeMCPToolsAndAuth(t *testing.T) {
	libDir := makeTestLibrary(t)
	rt, err := New(Options{
		LibraryDir:  libDir,
		SessionsDir: filepath.Join(t.TempDir(), "sessions"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	mcpCfg := rt.MCPServer().Agent()
	authHeader := mcpCfg.Headers["Authorization"]
	if !strings.HasPrefix(authHeader, "Bearer ") {
		t.Fatalf("expected Bearer auth header, got %q", authHeader)
	}

	// Unauthorized request must be rejected.
	req, _ := http.NewRequest(http.MethodPost, mcpCfg.URL, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", resp.StatusCode)
	}

	callRPC := func(method string, params any) map[string]any {
		t.Helper()
		body, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  method,
			"params":  params,
		})
		req, err := http.NewRequest(http.MethodPost, mcpCfg.URL, bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", authHeader)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("RPC %s status = %d", method, resp.StatusCode)
		}
		var out map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	callTool := func(name string, args map[string]any) (string, bool) {
		t.Helper()
		res := callRPC("tools/call", map[string]any{"name": name, "arguments": args})
		result := res["result"].(map[string]any)
		content := result["content"].([]any)
		text := content[0].(map[string]any)["text"].(string)
		isErr, _ := result["isError"].(bool)
		return text, isErr
	}

	// list_articles
	text, isErr := callTool("list_articles", map[string]any{})
	if isErr || !strings.Contains(text, "welcome") || !strings.Contains(text, "projects") {
		t.Fatalf("list_articles failed: isErr=%v text=%s", isErr, text)
	}

	// search_articles
	text, isErr = callTool("search_articles", map[string]any{"query": "zebra"})
	if isErr || !strings.Contains(text, "projects/alpha") {
		t.Fatalf("search_articles failed: isErr=%v text=%s", isErr, text)
	}

	// resolve_article
	text, isErr = callTool("resolve_article", map[string]any{"path": "locus://welcome"})
	if isErr || !strings.Contains(text, "welcome") {
		t.Fatalf("resolve_article failed: isErr=%v text=%s", isErr, text)
	}

	// read_article
	text, isErr = callTool("read_article", map[string]any{"path": "locus://projects/alpha/index.md"})
	if isErr {
		t.Fatalf("read_article failed: %s", text)
	}
	var readOut ReadResult
	if err := json.Unmarshal([]byte(text), &readOut); err != nil {
		t.Fatal(err)
	}
	if readOut.Title != "Alpha" || !strings.Contains(readOut.Body, "zebra") {
		t.Fatalf("unexpected read_article output: %+v", readOut)
	}

	// Path traversal must fail safely.
	_, isErr = callTool("read_article", map[string]any{"path": "../escape"})
	if !isErr {
		t.Fatal("expected traversal path to fail")
	}

	// Closing runtime shuts down MCP server cleanly.
	if err := rt.Close(); err != nil {
		t.Fatal(err)
	}
	req2, _ := http.NewRequest(http.MethodPost, mcpCfg.URL, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	req2.Header.Set("Authorization", authHeader)
	if resp2, err := http.DefaultClient.Do(req2); err == nil {
		resp2.Body.Close()
		t.Fatal("expected MCP server to be closed")
	}
}
