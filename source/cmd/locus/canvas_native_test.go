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

func TestNativeCanvas(t *testing.T) {
	if os.Getenv("LOCUS_NATIVE_SMOKE") != "1" {
		t.Skip("requires a native desktop session")
	}
	root := t.TempDir()
	for p, body := range map[string]string{
		"template/index.md":          "---\ntitle: Template\n---\n",
		"template/canvas/index.html": "<main class=\"p-6\"><button id=\"counter\">Ready</button><div id=\"data\"></div></main>",
		"template/canvas/main.js":    `export async function main(data) { document.querySelector('#counter').textContent=data.message; const response=await fetch('locus://template/canvas/data.json'); document.querySelector('#data').textContent=(await response.json()).value; document.querySelector('#counter').onclick=()=>document.querySelector('#counter').textContent='Clicked'; }`,
		"template/canvas/data.json":  `{"value":"Local resource"}`,
		"caller/index.md":            "---\ntitle: Canvas 调用\nsummary: Canvas summary with comfortable spacing. 画布概要与下方内容分隔。\n---\n",
		"caller/canvas/index.json":   `{"template":"locus://template","data":{"message":"Template input"}}`,
		"ordinary/index.md":          "Ordinary Markdown",
	} {
		target := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a := &application{cfg: preferences.Default(), cursor: -1, historyIndex: -1}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.start(cx, root)
		return a.root(cx)
	}, nsgotest.Size(980, 820))

	app.WaitUntil(5*time.Second, func() bool { return !a.model.Loading })
	app.Post(func() { a.selectNote("caller") })
	app.WaitUntil(5*time.Second, func() bool { return a.session != nil || a.canvasError != "" })
	if a.canvasError != "" {
		t.Fatal(a.canvasError)
	}
	if a.session == nil {
		t.Fatal("canvas session was not created")
	}
	app.Find("id:canvas-webview")

	// Opening Settings keeps the live canvas mounted.
	app.Post(func() { a.toggleSettings() })
	app.Settle()
	app.Find("id:canvas-webview")
	app.Post(func() { a.toggleSettings() })
	app.Settle()

	// Leaving a canvas unmounts the WebView and closes the session.
	app.Post(func() { a.selectNote("ordinary") })
	app.Settle()
	if a.session != nil || a.getCanvasURL() != "" || app.Exists("id:canvas-webview") {
		t.Fatal("leaving a canvas did not release browser and session")
	}
}
