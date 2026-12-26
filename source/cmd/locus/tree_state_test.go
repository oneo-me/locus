package main

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-dev/locus/internal/library"
	"github.com/oneo-dev/locus/internal/preferences"
)

func expansionFixture(root string) *application {
	a := &application{cfg: preferences.Default()}
	a.cfg.Language = "english"
	a.model.Root = root
	a.model.Notes = []*library.Note{
		{Path: "parent", Title: "Parent", Children: []*library.Note{
			{Path: "parent/child", Title: "Child", Children: []*library.Note{{Path: "parent/child/leaf", Title: "Leaf"}}},
		}},
		{Path: "other", Title: "Other", Children: []*library.Note{{Path: "other/leaf", Title: "Other leaf"}}},
	}
	a.resetTree()
	return a
}

func TestTreeExpansionRoundTrip(t *testing.T) {
	a := expansionFixture("/library/one")
	a.restoreTreeExpansion()
	a.setExpanded("parent/child", true) // Retain a hidden child's state.
	a.setExpanded("other", true)
	a.rememberTreeExpansion()
	path := filepath.Join(t.TempDir(), "state.yaml")
	if err := preferences.SaveState(path, a.state); err != nil {
		t.Fatal(err)
	}
	b := expansionFixture(a.model.Root)
	var err error
	b.state, err = preferences.LoadState(path)
	if err != nil {
		t.Fatal(err)
	}
	b.restoreTreeExpansion()
	if b.isExpanded("parent") || !b.isExpanded("parent/child") || !b.isExpanded("other") {
		t.Fatal("expansion was not restored exactly")
	}
	b.focusNote("parent/child/leaf")
	if b.isExpanded("parent") || b.cursor != -1 || b.model.Selected != "parent/child/leaf" {
		t.Fatal("restoring selection opened a collapsed ancestor")
	}
	b.selectNote("parent/child/leaf")
	if !b.isExpanded("parent") || b.cursor != 2 {
		t.Fatal("explicit navigation must reveal the note")
	}
}

func TestTreeExpansionLibraryIsolationAndRefresh(t *testing.T) {
	a := expansionFixture("/library/one")
	a.restoreTreeExpansion()
	a.setExpanded("parent", true)
	a.setExpanded("parent/child", true)
	a.rememberTreeExpansion()
	a.resetTree()
	a.model.Root = "/library/two"
	a.restoreTreeExpansion()
	if len(a.expanded) != 0 {
		t.Fatal("another library inherited expansion")
	}
	a.rememberTreeExpansion() // All collapsed is a saved state.
	a.resetTree()
	a.model.Root = "/library/one"
	a.restoreTreeExpansion()
	if !a.isExpanded("parent") || !a.isExpanded("parent/child") {
		t.Fatal("switching back lost expansion")
	}
	a.model.Notes[0].Children[0].Children = nil
	a.restoreTreeExpansion()
	if !a.isExpanded("parent") || a.isExpanded("parent/child") {
		t.Fatal("refresh did not retain valid branches and discard removed branches")
	}
	a.rememberTreeExpansion()
	want := map[string][]string{"/library/one": {"parent"}, "/library/two": nil}
	if !reflect.DeepEqual(a.state.ExpandedNodes, want) {
		t.Fatalf("saved expansion: %#v", a.state.ExpandedNodes)
	}
	a.resetTree()
	a.rememberTreeExpansion()
	if !reflect.DeepEqual(a.state.ExpandedNodes, want) {
		t.Fatal("an unfinished open overwrote saved state")
	}
}

func TestTreeKeyboardExpansionPersists(t *testing.T) {
	a := expansionFixture("/library")
	a.restoreTreeExpansion()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		return a.left(cx)
	}, nsgotest.Size(252, 600))

	app.Press("text:Parent")
	app.Key("right")
	a.rememberTreeExpansion()
	if !a.isExpanded("parent") {
		t.Fatal("keyboard did not expand parent")
	}
	app.Key("left")
	a.rememberTreeExpansion()
	if len(a.state.ExpandedNodes[a.model.Root]) != 0 {
		t.Fatal("keyboard collapse was not saved")
	}
}
