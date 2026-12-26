package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-dev/locus/internal/preferences"
)

func TestNativeAtmosphere(t *testing.T) {
	if os.Getenv("LOCUS_NATIVE_SMOKE") != "1" {
		t.Skip("requires a native desktop session")
	}
	root := t.TempDir()
	var fixtures []atmosphereReference
	for _, f := range atmosphereReferences(t) {
		if !f.Dark && f.Title != "" {
			fixtures = append(fixtures, f)
		}
	}
	for i, f := range fixtures {
		dir := filepath.Join(root, fmt.Sprintf("note-%d", i))
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf("---\ntitle: %q\nsummary: A quiet, title-derived atmosphere. 中文描述。\nstatus: draft\ncontacts:\n  website: https://example.com\ntargets: [macOS, Windows]\n---\n# Reference article\n\nReadable content below the shared metadata panel.\n", f.Title)
		if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a := &application{cfg: preferences.Default(), cursor: -1, historyIndex: -1}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.start(cx, root)
		return a.root(cx)
	}, nsgotest.Size(980, 820))

	app.WaitUntil(5*time.Second, func() bool { return !a.model.Loading })
	for i := range fixtures {
		idx := i
		app.Post(func() { a.selectNote(fmt.Sprintf("note-%d", idx)) })
		app.WaitUntil(5*time.Second, func() bool { return a.model.Document.Body != "" })
		canvas := app.Find("id:article-atmosphere")
		if canvas.Drawing == nil || len(canvas.Drawing.Ops) == 0 {
			t.Fatalf("missing atmosphere drawing for %q", fixtures[i].Title)
		}
	}
}
