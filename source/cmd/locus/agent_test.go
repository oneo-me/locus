package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	agioagent "github.com/nsgo-dev/nsgo-agio/agent"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-dev/locus/internal/library"
	"github.com/oneo-dev/locus/internal/preferences"
)

func makeAgentTestLibrary(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	noteDir := filepath.Join(root, "welcome")
	if err := os.MkdirAll(noteDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(noteDir, "index.md"), []byte("---\ntitle: Welcome\n---\nHello notes.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestAgentDrawerUnconfiguredOpensSettings(t *testing.T) {
	libDir := makeAgentTestLibrary(t)
	a := &application{
		cfg:          preferences.Default(),
		dataDir:      t.TempDir(),
		cursor:       -1,
		historyIndex: -1,
	}
	a.cfg.Language = "en"
	a.model.Root = libDir
	a.model.Notes = []*library.Note{{Path: "welcome", Title: "Welcome", HasBody: true}}
	a.model.Selected = "welcome"
	a.model.Document.Body = "Hello notes."

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		a.model.Dispatch = func(fn func()) { a.post(fn) }
		a.model.Changed = a.changed
		cx.Cleanup(a.stop)
		return a.root(cx)
	}, nsgotest.Size(1100, 760))

	if app.Exists("id:agent-drawer") {
		t.Fatal("agent drawer should start closed")
	}
	if a.agentRuntime != nil {
		t.Fatal("agent runtime should remain nil until configured and opened")
	}

	app.Press("id:action-agent")
	app.Find("id:agent-drawer")
	app.Find("id:agent-unconfigured")
	if a.agentRuntime != nil {
		t.Fatal("unconfigured drawer should not start an agent runtime")
	}

	// Reading pane stays visible beside the docked right-side drawer.
	content := app.Find("id:content-area").WindowFrame()
	drawer := app.Find("id:agent-drawer").WindowFrame()
	if drawer.Origin.X < content.Origin.X+content.Size.Width {
		t.Fatalf("expected drawer to sit beside content area: content=%+v drawer=%+v", content, drawer)
	}

	app.Press("id:agent-open-settings")
	app.Find("id:settings-dialog")
	app.Find("id:setting-agent-url")
	app.Find("id:setting-agent-key")
	app.Find("id:setting-agent-model")
	var cat string
	app.Post(func() { cat = a.getSettingsCategory() })
	app.Settle()
	if cat != "agents" {
		t.Fatalf("settings category = %q, want agents", cat)
	}

	app.Post(func() { a.toggleSettings() })
	app.WaitUntil(2*time.Second, func() bool { return !app.Exists("id:settings-dialog") })
	app.Press("id:agent-close")
	if app.Exists("id:agent-drawer") {
		t.Fatal("agent drawer did not close")
	}
}

func TestAgentDrawerConfiguredSendAndReceive(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/v1/chat/completions" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		chunk := `{"id":"chatcmpl-ui-1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":"Reply from fake OpenAI."},"finish_reason":null}]}`
		done := `{"id":"chatcmpl-ui-1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`
		fmt.Fprintf(w, "data: %s\n\ndata: %s\n\ndata: [DONE]\n\n", chunk, done)
		if flusher != nil {
			flusher.Flush()
		}
	}))
	defer srv.Close()

	libDir := makeAgentTestLibrary(t)
	otherLibDir := makeAgentTestLibrary(t)

	a := &application{
		cfg:          preferences.Default(),
		dataDir:      t.TempDir(),
		agentClient:  srv.Client(),
		cursor:       -1,
		historyIndex: -1,
	}
	a.cfg.Language = "en"
	a.cfg.Agent = preferences.AgentConfig{
		BaseURL: srv.URL + "/v1",
		APIKey:  "test-key",
		Model:   "gpt-4.1-mini",
	}
	a.model.Root = libDir
	a.model.Notes = []*library.Note{{Path: "welcome", Title: "Welcome", HasBody: true}}
	a.model.Selected = "welcome"
	a.model.Document.Body = "Hello notes."

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		a.model.Dispatch = func(fn func()) { a.post(fn) }
		a.model.Changed = a.changed
		cx.Cleanup(a.stop)
		return a.root(cx)
	}, nsgotest.Size(1100, 760))

	if a.agentRuntime != nil || hits.Load() != 0 {
		t.Fatal("agent should stay lazy before opening")
	}

	app.Press("id:action-agent")
	app.Find("id:agent-drawer")
	app.Find("id:agent-conversation")
	app.Find("id:agent-composer")
	if hits.Load() != 0 {
		t.Fatalf("expected zero upstream calls before sending a message, got %d", hits.Load())
	}

	// Wait for in-memory model discovery to mark the backend ready.
	app.WaitUntil(3*time.Second, func() bool {
		return a.agentRuntime != nil && a.agentRuntime.Backend().State().Ready()
	})
	firstConv := a.agentConvID
	if firstConv == "" {
		t.Fatal("expected initial conversation ID")
	}

	// Type a prompt and submit it through the composer.
	app.Type("id:agent-composer-input", "Summarize welcome")
	app.Press("label:Send")

	app.WaitUntil(5*time.Second, func() bool {
		return hasText(app, "Reply from fake OpenAI.")
	})
	if hits.Load() == 0 {
		t.Fatal("expected fake OpenAI server to be called")
	}

	// Starting a new conversation resets the transcript cleanly.
	app.Press("id:agent-new-conversation")
	app.WaitUntil(2*time.Second, func() bool {
		return a.agentConvID != "" && a.agentConvID != firstConv && !hasText(app, "Reply from fake OpenAI.")
	})

	// Switching libraries closes the drawer and tears down the previous runtime.
	app.Post(func() { a.openLibrary(otherLibDir) })
	app.Settle()
	if a.agentOpen || a.agentRuntime != nil || a.agentConvID != "" {
		t.Fatalf("switching library did not clean up agent: open=%v rt=%v conv=%q", a.agentOpen, a.agentRuntime != nil, a.agentConvID)
	}
}

func TestAgentSettingsRefreshesModelDiscovery(t *testing.T) {
	libDir := makeAgentTestLibrary(t)
	a := &application{
		cfg:          preferences.Default(),
		dataDir:      t.TempDir(),
		cursor:       -1,
		historyIndex: -1,
	}
	a.cfg.Language = "en"
	a.model.Root = libDir
	a.model.Notes = []*library.Note{{Path: "welcome", Title: "Welcome", HasBody: true}}
	a.model.Selected = "welcome"
	a.agentOpen = true
	a.settingsOpen = true
	a.setSettingsCategory("agents")

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		a.model.Dispatch = func(fn func()) { a.post(fn) }
		a.model.Changed = a.changed
		cx.Cleanup(a.stop)
		return a.root(cx)
	}, nsgotest.Size(1100, 760))

	app.Type("id:setting-agent-url", "https://example.invalid/v1")
	app.Type("id:setting-agent-key", "sk-demo")
	app.Type("id:setting-agent-model", "gpt-4.1-mini")

	app.WaitUntil(3*time.Second, func() bool {
		return a.agentRuntime != nil && a.agentRuntime.Backend().State().Ready()
	})
	want := agioagent.Key(agioagent.Builtin, "gpt-4.1-mini")
	if got := a.agentRuntime.ModelKey(); got != want {
		t.Fatalf("ModelKey = %q, want %q", got, want)
	}
	if !strings.EqualFold(a.cfg.Agent.BaseURL, "https://example.invalid/v1") {
		t.Fatalf("unexpected BaseURL: %q", a.cfg.Agent.BaseURL)
	}
}
