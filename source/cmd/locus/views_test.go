package main

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/oneo-dev/locus/cmd/locus/locales"
	"github.com/oneo-dev/locus/internal/library"
	"github.com/oneo-dev/locus/internal/preferences"
	"go.yaml.in/yaml/v3"
)

func TestArticleHeaderFollowsScroll(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			a := &application{cfg: preferences.Default()}
			a.model.Root, a.model.Selected = "library", "one"
			a.model.Notes = []*library.Note{{Path: "one", Title: "Article"}, {Path: "two", Title: "Article"}}
			a.model.Document.Body = strings.Repeat("A paragraph to scroll.\n\n", 80)

			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				a.ensureScope(cx)
				if dark {
					cx.SetAppearance(core.AppearanceDark)
				} else {
					cx.SetAppearance(core.AppearanceLight)
				}
				return core.View{Style: ui.FillRest, Children: []core.Node{a.content(cx)}}
			}, nsgotest.Size(650, 400))

			if app.Exists("id:article-scroll-border") {
				t.Fatal("scroll border should not show at top")
			}

			readScrollY := func() core.Points {
				var y core.Points
				app.Post(func() { y = a.articleScrollY.GetUntracked() })
				app.Settle()
				return y
			}
			app.ScrollTo("id:article-scroll", core.Point{Y: 120})
			if readScrollY() <= 0 {
				t.Fatal("article did not scroll")
			}
			app.Find("id:article-scroll-border")

			app.ScrollTo("id:article-scroll", core.Point{Y: 0})
			if app.Exists("id:article-scroll-border") {
				t.Fatal("scroll border did not hide at top")
			}

			app.ScrollTo("id:article-scroll", core.Point{Y: 120})
			app.Find("id:article-scroll-border")

			app.Post(func() {
				a.model.Selected = "two"
				a.invalidate()
			})
			app.Settle()
			if readScrollY() != 0 || app.Exists("id:article-scroll-border") {
				t.Fatal("changing note did not reset scroll state")
			}

			app.ScrollTo("id:article-scroll", core.Point{Y: 120})
			app.Find("id:article-scroll-border")

			app.Post(func() {
				a.model.Root = "other-library"
				a.invalidate()
			})
			app.Settle()
			if readScrollY() != 0 || app.Exists("id:article-scroll-border") {
				t.Fatal("changing library did not reset scroll state")
			}
		})
	}
}

func TestSidebarSearchOpensCommands(t *testing.T) {
	a := &application{cfg: preferences.Default()}
	a.cfg.Language = "english"
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		return a.left(cx)
	}, nsgotest.Size(252, 600))
	app.Press("id:sidebar-search")
	if !a.commandsOpen {
		t.Fatal("search did not open command palette")
	}

	titleApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.cx = nil
		a.rev = nil
		a.iconsRev = nil
		a.ensureScope(cx)
		return core.View{Style: ui.FillRest, Children: []core.Node{a.title(cx)}}
	}, nsgotest.Size(650, 48))
	if !hasText(titleApp, "Locus") {
		t.Fatal("missing content title")
	}
	for _, label := range []string{"Back", "Forward", "Search notes"} {
		if titleApp.Exists("label:" + label) {
			t.Fatalf("%s still in content header", label)
		}
	}
}

func TestSidebarLayout(t *testing.T) {
	a := &application{cfg: preferences.Default(), historyIndex: -1}
	a.cfg.Language = "english"
	a.model.Root = "/private/library"
	a.model.Notes = []*library.Note{{Path: "one", Title: "First note", HasBody: true, Modified: true}, {Path: "two", Title: "Second note"}}
	a.resetTree()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		return a.left(cx)
	}, nsgotest.Size(252, 600))

	for _, label := range []string{"Open library", a.model.Root} {
		if hasText(app, label) {
			t.Fatalf("sidebar exposes %s", label)
		}
	}
	search := app.Find("id:sidebar-search")
	if search.Frame.Origin.X+search.Frame.Size.Width > 252 {
		t.Fatalf("search exceeds sidebar width: %+v", search.Frame)
	}
	tree := app.Find("id:doc-tree")
	if tree.Frame.Origin.X != 0 || tree.Frame.Size.Width != 252 {
		t.Fatalf("tree viewport must reach sidebar edges: %+v", tree.Frame)
	}
	marker := app.Find("label:Modified files")
	if marker.Frame.Size.Width != 5 || marker.Frame.Size.Height != 5 {
		t.Fatalf("expected a small fixed-size modification marker: %+v", marker.Frame)
	}
	first := app.Find("text:First note").WindowFrame()
	second := app.Find("text:Second note").WindowFrame()
	if gap := second.Origin.Y - first.Origin.Y; gap < 24 || gap > 40 {
		t.Fatalf("unexpected tree row spacing: %v (%+v %+v)", gap, first, second)
	}
}

func TestHeaderMoreActions(t *testing.T) {
	for _, canvasKind := range []string{"", "html"} {
		t.Run("canvas="+canvasKind, func(t *testing.T) {
			a := &application{cfg: preferences.Default()}
			a.cfg.Language = "english"
			a.model.Root = "library"
			a.model.Notes = []*library.Note{{Path: "note", Title: "Note", HasBody: true, Canvas: canvasKind}}
			a.model.Selected = "note"
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				a.ensureScope(cx)
				return core.View{
					Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Width: core.Pct(100), Gap: 4},
					Children: append([]core.Node{a.title(cx)}, a.headerActions(cx)...),
				}
			}, nsgotest.Size(650, 48))

			more := app.Find("id:action-more")
			for _, id := range []string{"id:action-copy-ref", "id:action-edit-note", "id:action-open-dir", "id:action-agent"} {
				btn := app.Find(id)
				if btn.Frame.Origin.X+btn.Frame.Size.Width > more.Frame.Origin.X {
					t.Fatalf("expected %s before more actions: %+v vs %+v", id, btn.Frame, more.Frame)
				}
			}
			for _, label := range []string{"Upload icon", "Export canvas"} {
				if app.Exists("text:" + label) {
					t.Fatalf("%s should be inside the menu, not a header button", label)
				}
			}
		})
	}
}

func TestSettingsWithoutArchive(t *testing.T) {
	for _, language := range languageOptions {
		if language == "system" {
			continue
		}
		t.Run(language, func(t *testing.T) {
			a := &application{cfg: preferences.Default()}
			a.cfg.Language = language
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				a.ensureScope(cx)
				return a.settings(cx, func() bool { return false })
			}, nsgotest.Size(900, 700))

			m := locales.In(language)
			for _, label := range []string{m.General(), m.Appearance(), m.Agents(), "MCP"} {
				if !hasText(app, label) {
					t.Fatalf("missing settings category %s in %v", label, app.Texts())
				}
			}
			for _, label := range []string{"Archived notes", "已归档笔记", "Restore", "恢复"} {
				if hasText(app, label) {
					t.Fatalf("settings still exposes %s", label)
				}
			}
		})
	}
}

func TestArchivedMetadataIsCustomProperty(t *testing.T) {
	var node yaml.Node
	if err := yaml.Unmarshal([]byte("title: Note\narchived: true\n"), &node); err != nil {
		t.Fatal(err)
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return noteMetadataPanel(cx, "", &node, ui.ColorsOf(cx).Surface())
	}, nsgotest.Size(500, 300))

	if !hasText(app, "archived") || !hasText(app, "true") {
		t.Fatalf("legacy archived field should be displayed as custom metadata: %v", app.Texts())
	}
}

func TestSidebarFooter(t *testing.T) {
	a := &application{cfg: preferences.Default(), settingsOpen: true}
	a.cfg.Language = "english"
	a.setSettingsQuery("old query")
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		return core.View{
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Width: core.Pct(100), Gap: 4, Padding: core.All(8)},
			Children: a.toolbar(cx),
		}
	}, nsgotest.Size(252, 48))

	for _, label := range []string{"Refresh", "Open Agent"} {
		if app.Exists("label:" + label) {
			t.Fatalf("unexpected footer action %s", label)
		}
	}
	theme := app.Find("id:toolbar-theme")
	mcp := app.Find("id:toolbar-mcp")
	if mcp.Frame.Origin.X+mcp.Frame.Size.Width > theme.Frame.Origin.X || theme.Frame.Origin.X < 200 {
		t.Fatalf("expected MCP before trailing theme button: MCP=%+v theme=%+v", mcp.Frame, theme.Frame)
	}
	if mcp.Frame.Size.Width != theme.Frame.Size.Width || mcp.Frame.Size.Height != theme.Frame.Size.Height {
		t.Fatalf("MCP and theme should have matching icon-button hit targets: MCP=%+v theme=%+v", mcp.Frame, theme.Frame)
	}
	app.Press("id:toolbar-mcp")
	var cat, query string
	app.Post(func() {
		cat = a.getSettingsCategory()
		query = a.settingsQuery.GetUntracked()
	})
	app.Settle()
	if cat != "mcp" || query != "" {
		t.Fatalf("MCP did not select unfiltered settings category: cat=%q query=%q", cat, query)
	}
}
