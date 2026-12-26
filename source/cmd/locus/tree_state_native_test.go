package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-dev/locus/internal/preferences"
)

func TestNativeTreeExpansionReopen(t *testing.T) {
	if os.Getenv("LOCUS_NATIVE_SMOKE") != "1" {
		t.Skip("requires a native desktop session")
	}
	root := t.TempDir()
	for _, p := range []string{"parent/child/leaf", "other/leaf"} {
		if err := os.MkdirAll(filepath.Join(root, p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p, "index.md"), []byte("Note"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	otherRoot := t.TempDir()
	statePath := filepath.Join(t.TempDir(), "state.yaml")

	a := &application{cfg: preferences.Default(), statePath: statePath, stateWritable: true, historyIndex: -1}
	appA := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.start(cx, root)
		return a.root(cx)
	}, nsgotest.Size(980, 820))
	appA.WaitUntil(5*time.Second, func() bool { return a.treeRoot != "" && !a.model.Loading })
	appA.Post(func() {
		a.setExpanded("parent/child", true)
		a.setExpanded("other", true)
		a.focusNote("parent/child/leaf")
		a.saveState()
	})
	appA.Settle()

	state, err := preferences.LoadState(statePath)
	if err != nil {
		t.Fatal(err)
	}
	b := &application{cfg: preferences.Default(), state: state, restore: true, historyIndex: -1}
	appB := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		b.start(cx, root)
		return b.root(cx)
	}, nsgotest.Size(980, 820))
	appB.WaitUntil(5*time.Second, func() bool { return b.treeRoot != "" && !b.model.Loading && !b.restore })

	if b.isExpanded("parent") || !b.isExpanded("parent/child") || !b.isExpanded("other") {
		t.Error("native window did not restore saved expansion")
	}
	if b.model.Selected != "parent/child/leaf" || b.cursor != -1 {
		t.Error("restoring hidden selection changed the tree")
	}
	appB.Post(func() { b.openLibrary(otherRoot) })
	appB.WaitUntil(5*time.Second, func() bool { return b.treeRoot != "" && !b.model.Loading })
	if len(b.expanded) != 0 {
		t.Error("library switch inherited expansion")
	}
	appB.Post(func() { b.openLibrary(root) })
	appB.WaitUntil(5*time.Second, func() bool { return b.treeRoot == state.Library && !b.model.Loading })
	if b.isExpanded("parent") || !b.isExpanded("parent/child") || !b.isExpanded("other") {
		t.Error("switching back lost expansion")
	}
}
