package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-dev/locus/internal/preferences"
)

// TestRetainWindowOnClose pins the development and packaged close behavior
// without opening a window.
func TestRetainWindowOnClose(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("window retention is macOS-only")
	}
	devTrue, devFalse := true, false
	a := &application{devOverride: &devTrue}
	if a.retainWindowOnClose() {
		t.Error("development runs should quit instead of keeping the window hidden")
	}
	a.devOverride = &devFalse
	if !a.retainWindowOnClose() {
		t.Error("packaged runs should retain the hidden window")
	}
	a.quitting = true
	if a.retainWindowOnClose() {
		t.Error("an explicit quit should not retain the window")
	}
}

func TestNativeWindowCloseAndReopen(t *testing.T) {
	if os.Getenv("LOCUS_NATIVE_SMOKE") != "1" || runtime.GOOS != "darwin" {
		t.Skip("requires LOCUS_NATIVE_SMOKE=1 on macOS")
	}
	devFalse := false
	root := t.TempDir()
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "index.md"), []byte("Retained document"), 0600); err != nil {
		t.Fatal(err)
	}
	a := &application{
		cfg:           preferences.Default(),
		statePath:     filepath.Join(t.TempDir(), "state.yaml"),
		stateWritable: true,
		devOverride:   &devFalse,
		historyIndex:  -1,
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.start(cx, root)
		if w := desktop.MainWindow(cx); w != nil {
			w.OnClosing(cx, func(e *desktop.WindowClosing) {
				a.saveState()
				if a.retainWindowOnClose() {
					e.Cancel()
					w.Hide()
				}
			})
			w.OnClose(cx, a.stop)
		}
		return a.root(cx)
	}, nsgotest.Size(980, 820))

	app.WaitUntil(5*time.Second, func() bool { return !a.model.Loading && a.treeRoot != "" })
	app.Post(func() { a.sidebarOpen.Set(false) })
	app.Settle()

	if closed := app.CloseWindow(); closed {
		t.Fatal("closing should cancel close and retain the workspace")
	}
	if a.closing || a.watchCancel == nil {
		t.Error("closing should retain the workspace")
	}
	state, err := preferences.LoadState(a.statePath)
	if err != nil {
		t.Fatal(err)
	}
	if !state.Collapsed || state.Library != root {
		t.Fatal("closing did not save presentation state")
	}

	app.Post(func() { a.showWindow() })
	app.Settle()
	if a.sidebarOpen.GetUntracked() {
		t.Error("reopening did not preserve collapsed sidebar state")
	}
	app.Post(func() { a.quitting = true })
	app.Settle()
	if closed := app.CloseWindow(); !closed {
		t.Error("explicit quit should allow window close")
	}
}
