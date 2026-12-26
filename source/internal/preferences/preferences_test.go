package preferences

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPreserveAndConflict(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.yaml")
	original := []byte("library_path: '/tmp/中文'\nui_font_size: 18\nagent: 'pi'\n")
	if err := os.WriteFile(p, original, 0600); err != nil {
		t.Fatal(err)
	}
	cfg, store, err := Load(p)
	if err != nil || cfg.Library != "/tmp/中文" || cfg.Port != 2301 {
		t.Fatalf("load: %+v %v", cfg, err)
	}
	cfg.Theme = "dark"
	if err = store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), "ui_font_size: 18") {
		t.Fatal("unrelated field lost")
	}
	if err = os.WriteFile(p, []byte("theme: 'light'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = store.Save(cfg); err == nil {
		t.Fatal("external change overwritten")
	}
}
func TestMalformedAndSymlink(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.yaml")
	if err := os.WriteFile(p, []byte("invalid: ["), 0600); err != nil {
		t.Fatal(err)
	}
	if _, store, err := Load(p); err == nil || store != nil {
		t.Fatal("malformed file writable")
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(p, link); err == nil {
		if err := AtomicWrite(link, []byte("replacement")); err == nil {
			t.Fatal("symlink overwritten")
		}
	}
}
func TestYAMLRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.yaml")
	cfg, store, err := Load(p)
	if err != nil || cfg != Default() {
		t.Fatalf("defaults: %+v %v", cfg, err)
	}
	cfg.Library = "/tmp/中文: notes"
	cfg.Export = "/tmp/export"
	cfg.MCP, cfg.Port = true, 3456
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, store, err := Load(p)
	if err != nil || got != cfg {
		t.Fatalf("round trip: %+v %v", got, err)
	}
	cfg.Library, cfg.Export = "", ""
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, _, err = Load(p)
	if err != nil || got != cfg {
		t.Fatalf("clear optional fields: %+v %v", got, err)
	}
}

func TestNestedYAMLFields(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.yaml")
	if err := os.WriteFile(p, []byte("custom:\n  list: [one, two]\n  enabled: true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, store, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	_, store, err = Load(p)
	if err != nil {
		t.Fatal(err)
	}
	custom := store.fields["custom"].(map[string]any)
	if custom["enabled"] != true || len(custom["list"].([]any)) != 2 {
		t.Fatalf("unknown nested fields lost: %+v", custom)
	}
}

func TestRemovedLegacyNetworkField(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.yaml")
	if err := os.WriteFile(p, []byte("mcp_enabled: true\nmcp_local_network: true\nmcp_port: 3456\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, store, err := Load(p)
	if err != nil || !cfg.MCP || cfg.Port != 3456 {
		t.Fatalf("load: %+v %v", cfg, err)
	}
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "mcp_local_network") {
		t.Fatalf("legacy field retained: %s", b)
	}
}

func TestInvalidYAML(t *testing.T) {
	for _, input := range []string{"theme: [", "theme: dark\ntheme: light\n", "mcp_port: wrong\n", "- dark\n", "theme: dark\n---\ntheme: light\n"} {
		t.Run(input, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "settings.yaml")
			if err := os.WriteFile(p, []byte(input), 0600); err != nil {
				t.Fatal(err)
			}
			if _, store, err := Load(p); err == nil || store != nil {
				t.Fatal("invalid YAML writable")
			}
			b, err := os.ReadFile(p)
			if err != nil || string(b) != input {
				t.Fatal("invalid YAML changed")
			}
		})
	}
}

func TestStateYAML(t *testing.T) {
	p := filepath.Join(t.TempDir(), "state.yaml")
	if got, err := LoadState(p); err != nil || !reflect.DeepEqual(got, State{}) {
		t.Fatalf("missing state: %+v %v", got, err)
	}
	want := State{Library: "/tmp/中文", Selected: "note", SidebarWidth: 234.5, Collapsed: true, ExpandedNodes: map[string][]string{"/tmp/中文": {"parent", "parent/child"}, "/tmp/empty": {}}}
	if err := SaveState(p, want); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadState(p); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("state round trip: %+v %v", got, err)
	}
	for _, input := range []string{"sidebar_width: [", "library: notes\n---\nselected: note\n"} {
		if err := os.WriteFile(p, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadState(p); err == nil {
			t.Fatal("invalid state accepted")
		}
	}
}

func TestWriterFlush(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.yaml")
	cfg, store, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	failures := make(chan error, 100)
	w := NewWriter(store, func(err error) {
		if err != nil {
			failures <- err
		}
	})
	for _, theme := range []string{"light", "dark", "system"} {
		cfg.Theme = theme
		w.Submit(cfg)
	}
	w.Close()
	close(failures)
	for err := range failures {
		t.Error(err)
	}
	result, _, err := Load(p)
	if err != nil || result.Theme != "system" {
		t.Fatalf("final state: %+v %v", result, err)
	}
}

func TestLegacyUpdateChoicesLeaveOnceAdopted(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.yaml")
	if err := os.WriteFile(p, []byte("theme: dark\nupdate_checks: false\nupdate_downloads: true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, store, err := Load(p)
	if err != nil || cfg.UpdateChecks == nil || *cfg.UpdateChecks || cfg.UpdateDownloads == nil || !*cfg.UpdateDownloads {
		t.Fatalf("legacy choices: %+v %v", cfg, err)
	}
	// Saving another preference first keeps what is not adopted yet.
	if err = store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if cfg, store, err = Load(p); err != nil || cfg.UpdateChecks == nil || cfg.UpdateDownloads == nil {
		t.Fatalf("unadopted choices: %+v %v", cfg, err)
	}
	cfg.UpdateChecks, cfg.UpdateDownloads = nil, nil
	if err = store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil || strings.Contains(string(b), "update_") {
		t.Fatalf("adopted choices stayed: %s %v", b, err)
	}
}

func TestAgentPreferencesAndLegacyTerminalSurvival(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.yaml")
	legacy := []byte("theme: dark\nterminal: system\nagent: codex\nagent_shell: zsh\n")
	if err := os.WriteFile(p, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	cfg, store, err := Load(p)
	if err != nil {
		t.Fatalf("load with legacy terminal keys: %v", err)
	}
	if cfg.Agent.Configured() {
		t.Fatalf("expected unconfigured agent by default, got %+v", cfg.Agent)
	}
	if got := cfg.Agent.ResolvedBaseURL(); got != DefaultAgentBaseURL {
		t.Fatalf("default base URL = %q, want %q", got, DefaultAgentBaseURL)
	}

	cfg.Agent = AgentConfig{
		BaseURL: "https://example.invalid/v1",
		APIKey:  "test-key",
		Model:   "gpt-4.1-mini",
	}
	if !cfg.Agent.Configured() {
		t.Fatal("expected agent to be configured")
	}
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"terminal: system", "agent: codex", "agent_shell: zsh", "agent_base_url:", "agent_api_key:", "agent_model:"} {
		if !strings.Contains(string(b), want) {
			t.Fatalf("expected %q in saved YAML:\n%s", want, b)
		}
	}

	got, store, err := Load(p)
	if err != nil || got != cfg {
		t.Fatalf("round trip: got=%+v want=%+v err=%v", got, cfg, err)
	}

	// Clearing optional agent fields removes them while keeping legacy unknown keys.
	cfg.Agent = AgentConfig{}
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	b, err = os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"agent_base_url", "agent_api_key", "agent_model"} {
		if strings.Contains(string(b), gone) {
			t.Fatalf("cleared field %q remained in YAML:\n%s", gone, b)
		}
	}
	for _, kept := range []string{"terminal: system", "agent: codex", "agent_shell: zsh"} {
		if !strings.Contains(string(b), kept) {
			t.Fatalf("legacy unknown key %q lost:\n%s", kept, b)
		}
	}
}
