package main

import (
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-dev/locus/internal/library"
	"github.com/oneo-dev/locus/internal/preferences"
)

func navigationFixture() *application {
	a := &application{cfg: preferences.Default(), history: []string{"one", "removed", "two"}, historyIndex: 2}
	a.cfg.Language = "english"
	a.model.Root = "library"
	a.model.Notes = []*library.Note{{Path: "one", Title: "One"}, {Path: "two", Title: "Two"}}
	a.model.Selected = "two"
	a.resetTree()
	return a
}

func TestMouseNavigationButtons(t *testing.T) {
	a := navigationFixture()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return a.root(cx)
	}, nsgotest.Size(800, 600))

	for _, step := range []struct {
		button core.MouseButton
		index  int
		path   string
	}{
		{core.MouseButtonForward, 2, "two"}, // End of history.
		{core.MouseButtonBack, 0, "one"},    // Skip the deleted note.
		{core.MouseButtonBack, 0, "one"},    // Start of history.
		{core.MouseButtonForward, 2, "two"},
	} {
		app.MouseDown("id:locus-root", step.button)
		app.MouseUp("id:locus-root", step.button)
		if a.historyIndex != step.index || a.model.Selected != step.path {
			t.Fatalf("button %v: index=%d selected=%q", step.button, a.historyIndex, a.model.Selected)
		}
	}
	if !reflect.DeepEqual(a.history, []string{"one", "removed", "two"}) {
		t.Fatalf("navigation rewrote history: %v", a.history)
	}
}

func TestMouseNavigationBlockedByDialogs(t *testing.T) {
	for _, dialog := range []string{"settings", "commands", "picker"} {
		t.Run(dialog, func(t *testing.T) {
			a := navigationFixture()
			switch dialog {
			case "settings":
				a.settingsOpen = true
			case "commands":
				a.commandsOpen = true
			case "picker":
				a.choosing = true
			}
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return a.root(cx)
			}, nsgotest.Size(800, 600))
			app.Key("alt+left")
			if a.historyIndex != 2 || a.model.Selected != "two" {
				t.Fatal("navigation shortcut fired behind a dialog")
			}
		})
	}
}

func TestMouseNavigationWithoutHistory(t *testing.T) {
	a := &application{cfg: preferences.Default(), historyIndex: -1}
	a.cfg.Language = "english"
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return a.root(cx)
	}, nsgotest.Size(800, 600))
	app.MouseDown("id:locus-root", core.MouseButtonBack)
	app.MouseUp("id:locus-root", core.MouseButtonBack)
	app.MouseDown("id:locus-root", core.MouseButtonForward)
	app.MouseUp("id:locus-root", core.MouseButtonForward)
	if a.historyIndex != -1 || a.model.Selected != "" {
		t.Fatal("empty history changed")
	}
}
