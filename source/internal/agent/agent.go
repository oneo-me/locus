// Package agent configures Agio's built-in OpenAI-compatible agent for a Locus
// library and exposes safe, rooted read-only library tools over loopback MCP.
package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	agio "github.com/nsgo-dev/nsgo-agio"
	agioagent "github.com/nsgo-dev/nsgo-agio/agent"
	"github.com/nsgo-dev/nsgo-agio/agent/builtin"
	"github.com/nsgo-dev/nsgo-agio/host"
	agiomcp "github.com/nsgo-dev/nsgo-agio/mcp"
	"github.com/oneo-dev/locus/internal/discovery"
	"github.com/oneo-dev/locus/internal/library"
	"github.com/oneo-dev/locus/internal/preferences"
	"github.com/oneo-dev/locus/resources"
)

// Options configure a Runtime bound to one open Locus library.
type Options struct {
	LibraryDir  string
	SessionsDir string
	// SkillsDir receives the bundled authoring skill, which the Agent reads
	// from disk; the copy there is replaced on every New.
	SkillsDir  string
	Config     preferences.AgentConfig
	HTTPClient *http.Client
}

// skillName is the bundled skill's directory name under Options.SkillsDir.
const skillName = "locus"

// Runtime owns a built-in agio host and its rooted loopback MCP tool server.
type Runtime struct {
	mu           sync.RWMutex
	cfg          preferences.AgentConfig
	libraryDir   string
	ephemeralDir string
	host         *host.Host
	mcpSrv       *agiomcp.Server
	closeOnce    sync.Once
	closeErr     error
}

// ReadInput is the JSON input for the read_article MCP tool.
type ReadInput struct {
	Path string `json:"path"`
}

// ReadResult is the JSON output for the read_article MCP tool.
type ReadResult struct {
	Path      string `json:"path"`
	Title     string `json:"title"`
	Summary   string `json:"summary,omitempty"`
	File      string `json:"file"`
	Directory string `json:"directory"`
	Body      string `json:"body"`
}

// New creates a lazy built-in Agent runtime for opts.LibraryDir. No model
// session or upstream API call starts until the user sends a message.
func New(opts Options) (*Runtime, error) {
	if strings.TrimSpace(opts.LibraryDir) == "" {
		return nil, errors.New("select a library first")
	}
	info, err := os.Stat(opts.LibraryDir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("library path is not a directory: %s", opts.LibraryDir)
	}

	sessionsDir := strings.TrimSpace(opts.SessionsDir)
	skillsDir := strings.TrimSpace(opts.SkillsDir)
	var ephemeralDir string
	if sessionsDir == "" || skillsDir == "" {
		ephemeralDir, err = os.MkdirTemp("", "locus-agent-*")
		if err != nil {
			return nil, err
		}
		if sessionsDir == "" {
			sessionsDir = filepath.Join(ephemeralDir, "sessions")
		}
		if skillsDir == "" {
			skillsDir = filepath.Join(ephemeralDir, "skills")
		}
	}

	skill, err := writeSkill(skillsDir)
	if err != nil {
		if ephemeralDir != "" {
			_ = os.RemoveAll(ephemeralDir)
		}
		return nil, fmt.Errorf("prepare the Locus skill: %w", err)
	}

	mcpSrv, err := startMCPServer(opts.LibraryDir)
	if err != nil {
		if ephemeralDir != "" {
			_ = os.RemoveAll(ephemeralDir)
		}
		return nil, err
	}

	r := &Runtime{
		cfg:          opts.Config,
		libraryDir:   opts.LibraryDir,
		ephemeralDir: ephemeralDir,
		mcpSrv:       mcpSrv,
	}

	env := os.Environ()
	driver := &builtin.Driver{
		Models:      r.models,
		SessionsDir: sessionsDir,
		Env:         env,
		Client:      opts.HTTPClient,
	}

	r.host = host.New(host.Options{
		Env:          env,
		Tools:        []agioagent.Tool{agioagent.Builtin},
		Drivers:      map[agioagent.Tool]agioagent.Driver{agioagent.Builtin: driver},
		Dir:          opts.LibraryDir,
		SystemPrompt: systemPrompt,
		Skills:       []string{skill},
		MCPServers:   []agioagent.MCPServer{mcpSrv.Agent()},
	})
	return r, nil
}

// Backend returns the agio.Backend for chat views.
func (r *Runtime) Backend() agio.Backend {
	return r.host
}

// LibraryDir returns the library directory this runtime is bound to.
func (r *Runtime) LibraryDir() string {
	return r.libraryDir
}

// MCPServer returns the loopback MCP server exposing rooted library tools.
func (r *Runtime) MCPServer() *agiomcp.Server {
	return r.mcpSrv
}

// UpdateConfig replaces the OpenAI-compatible model configuration and refreshes
// host model discovery.
func (r *Runtime) UpdateConfig(cfg preferences.AgentConfig) {
	r.mu.Lock()
	r.cfg = cfg
	r.mu.Unlock()
	r.host.Discover()
}

// ModelKey returns the agio model key for the currently configured model, or "".
func (r *Runtime) ModelKey() string {
	r.mu.RLock()
	cfg := r.cfg
	r.mu.RUnlock()
	if !cfg.Configured() {
		return ""
	}
	return agioagent.Key(agioagent.Builtin, strings.TrimSpace(cfg.Model))
}

// Close shuts down the host, closes the loopback MCP server, and cleans up any
// ephemeral directory.
func (r *Runtime) Close() error {
	if r == nil {
		return nil
	}
	r.closeOnce.Do(func() {
		var errs []error
		if r.host != nil {
			if err := r.host.Close(); err != nil {
				errs = append(errs, err)
			}
		}
		if r.mcpSrv != nil {
			if err := r.mcpSrv.Close(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errs = append(errs, err)
			}
		}
		if r.ephemeralDir != "" {
			if err := os.RemoveAll(r.ephemeralDir); err != nil {
				errs = append(errs, err)
			}
		}
		r.closeErr = errors.Join(errs...)
	})
	return r.closeErr
}

func (r *Runtime) models() []builtin.ModelConfig {
	r.mu.RLock()
	cfg := r.cfg
	r.mu.RUnlock()
	if !cfg.Configured() {
		return nil
	}
	model := strings.TrimSpace(cfg.Model)
	return []builtin.ModelConfig{{
		ID:       model,
		Name:     model,
		Provider: "OpenAI",
		API:      builtin.APIChat,
		BaseURL:  cfg.ResolvedBaseURL(),
		APIKey:   strings.TrimSpace(cfg.APIKey),
		Model:    model,
		// Explicit empty slice hides the reasoning-effort picker and prevents
		// sending reasoning_effort to incompatible OpenAI-compatible endpoints.
		Efforts: []string{},
	}}
}

const systemPrompt = `You are the built-in Locus notebook assistant working inside the user's open Markdown library.
Use the locus MCP tools (list_articles, search_articles, resolve_article, read_article) to inspect notes safely before answering or making changes.
Keep responses concise and faithful to the notes' content facts, frontmatter, attachments, gallery, and canvas conventions.`

// writeSkill replaces dir's copy of the bundled authoring skill, so it always
// matches this build, and returns the absolute skill directory.
func writeSkill(dir string) (string, error) {
	bundled, err := resources.LocusSkillFS()
	if err != nil {
		return "", err
	}
	skill, err := filepath.Abs(filepath.Join(dir, skillName))
	if err != nil {
		return "", err
	}
	if err := os.RemoveAll(skill); err != nil {
		return "", err
	}
	if err := os.CopyFS(skill, bundled); err != nil {
		return "", err
	}
	return skill, nil
}

func startMCPServer(root string) (*agiomcp.Server, error) {
	return agiomcp.Listen(agiomcp.Options{
		Name:         "locus",
		Version:      "1",
		Instructions: "Read-only tools for browsing, searching, resolving, and reading notes in the open Locus Markdown library.",
		Tools: []agiomcp.Tool{
			{
				Name:        "list_articles",
				Description: "List direct child notes and organizing directories in the open Locus library.",
				InputSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"parent": map[string]any{"type": "string", "description": "Optional parent note path or locus:// address. Empty lists the library root."},
						"cursor": map[string]any{"type": "string", "description": "Optional pagination cursor returned by a previous call."},
						"limit":  map[string]any{"type": "integer", "description": "Maximum results (1..200, default 50)."},
					},
				},
			},
			{
				Name:        "search_articles",
				Description: "Search visible note paths, titles, summaries, and Markdown bodies.",
				InputSchema: map[string]any{
					"type":     "object",
					"required": []string{"query"},
					"properties": map[string]any{
						"query": map[string]any{"type": "string", "description": "Case-insensitive search text."},
						"limit": map[string]any{"type": "integer", "description": "Maximum results (1..100, default 20)."},
					},
				},
			},
			{
				Name:        "resolve_article",
				Description: "Resolve a library-relative note path or locus:// address to its real file and directory paths.",
				InputSchema: map[string]any{
					"type":     "object",
					"required": []string{"path"},
					"properties": map[string]any{
						"path": map[string]any{"type": "string", "description": "Note path or locus:// address, optionally ending in /index.md."},
					},
				},
			},
			{
				Name:        "read_article",
				Description: "Read a visible note's metadata and Markdown body safely within the open Locus library.",
				InputSchema: map[string]any{
					"type":     "object",
					"required": []string{"path"},
					"properties": map[string]any{
						"path": map[string]any{"type": "string", "description": "Note path or locus:// address, optionally ending in /index.md."},
					},
				},
			},
		},
		Call: func(ctx context.Context, name string, arguments json.RawMessage) (string, bool) {
			return callTool(ctx, root, name, arguments)
		},
	})
}

func callTool(ctx context.Context, root, name string, arguments json.RawMessage) (string, bool) {
	switch name {
	case "list_articles":
		var in discovery.ListInput
		if err := json.Unmarshal(arguments, &in); err != nil {
			return err.Error(), true
		}
		out, err := discovery.List(root, in)
		return marshalToolResult(out, err)
	case "search_articles":
		var in discovery.SearchInput
		if err := json.Unmarshal(arguments, &in); err != nil {
			return err.Error(), true
		}
		out, err := discovery.Search(ctx, root, in)
		return marshalToolResult(out, err)
	case "resolve_article":
		var in discovery.ResolveInput
		if err := json.Unmarshal(arguments, &in); err != nil {
			return err.Error(), true
		}
		out, err := discovery.Resolve(root, in)
		return marshalToolResult(out, err)
	case "read_article":
		var in ReadInput
		if err := json.Unmarshal(arguments, &in); err != nil {
			return err.Error(), true
		}
		out, err := ReadArticle(root, in)
		return marshalToolResult(out, err)
	default:
		return "unknown tool: " + name, true
	}
}

// ReadArticle reads a single visible note within root using internal/library's
// rooted file boundaries.
func ReadArticle(root string, in ReadInput) (ReadResult, error) {
	article, err := discovery.Resolve(root, discovery.ResolveInput{Path: in.Path})
	if err != nil {
		return ReadResult{}, err
	}
	lib, err := library.Open(root)
	if err != nil {
		return ReadResult{}, err
	}
	defer lib.Close()
	doc, err := lib.Read(article.Path)
	if err != nil {
		return ReadResult{}, err
	}
	return ReadResult{
		Path:      article.Path,
		Title:     article.Title,
		Summary:   article.Summary,
		File:      article.File,
		Directory: article.Directory,
		Body:      doc.Body,
	}, nil
}

func marshalToolResult(v any, err error) (string, bool) {
	if err != nil {
		return err.Error(), true
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err.Error(), true
	}
	return string(b), false
}
