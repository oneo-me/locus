package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-dev/locus/internal/library"
	"github.com/oneo-dev/locus/internal/preferences"
)

func TestMain(m *testing.M) {
	nsgotest.Main(m)
}

func TestNativeReading(t *testing.T) {
	if os.Getenv("LOCUS_NATIVE_SMOKE") != "1" {
		t.Skip("requires a native desktop session")
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "note"), 0700); err != nil {
		t.Fatal(err)
	}
	body := "---\ntitle: 中文 Reading test\nsummary: Native Go and NSGo\nicon: 👩🏽‍💻\ntags: [native, 中文]\nstatus: draft\n---\n# Markdown\n\n中文与 English `inline code` and **bold text**.\n\n| Name | Value |\n| --- | --- |\n| 中文 | A table |\n\n```go\nfmt.Println(\"Locus\")\n```\n"
	body += "\n```gallery\n![Wide sample](assets/wide.png)\n![Tall sample](assets/tall.png)\n![Missing sample](assets/missing.png)\n```\n"
	if err := os.MkdirAll(filepath.Join(root, "note/assets"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"wide.png": iconPNG(t, 320, 180), "tall.png": iconPNG(t, 120, 240)} {
		if err := os.WriteFile(filepath.Join(root, "note/assets", name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	body += "\n```attachments\n[report.pdf](assets/report.pdf)\n[中文 文件.csv](assets/中文%20文件.csv)\n```\n"
	body += strings.Repeat("\nA paragraph for scrolling beneath the titlebar.\n", 60)
	if err := os.WriteFile(filepath.Join(root, "note/index.md"), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "picture/assets"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "picture/index.md"), []byte("---\ntitle: Picture icon\nicon: assets/icon.png\n---\nImage note"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "picture/assets/icon.png"), iconPNG(t, 64, 32), 0600); err != nil {
		t.Fatal(err)
	}

	a := &application{cfg: preferences.Default(), cursor: -1, historyIndex: -1}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.start(cx, root)
		return a.root(cx)
	}, nsgotest.Size(980, 820))

	app.WaitUntil(5*time.Second, func() bool { return !a.model.Loading && a.noteIcons["picture"] != nil })
	app.Post(func() { a.selectNote("note") })
	app.WaitUntil(5*time.Second, func() bool { return a.model.Document.Body != "" && len(a.images) == 2 })

	app.ScrollTo("id:article-scroll", core.Point{Y: 120})
	app.Find("id:article-scroll-border")
	app.ScrollTo("id:article-scroll", core.Point{Y: 0})

	app.Post(func() {
		a.galleryPreview = galleryItem{Target: "assets/wide.png", Alt: "Wide sample"}
		a.galleryPreviewOpen = true
		a.invalidate()
	})
	app.Settle()
	app.Find("id:gallery-close")

	app.Post(func() { a.selectNote("picture") })
	app.WaitUntil(5*time.Second, func() bool { return a.model.Document.Body == "Image note" && !a.galleryPreviewOpen })
	if a.noteIcons["picture"] == nil {
		t.Fatal("missing selected PNG icon")
	}

	source := filepath.Join(t.TempDir(), "upload.png")
	if err := os.WriteFile(source, iconPNG(t, 1200, 600), 0600); err != nil {
		t.Fatal(err)
	}
	prepared, err := library.PrepareIcon(source)
	if err != nil {
		t.Fatal(err)
	}
	lib, err := library.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	err = lib.SetIcon("note", prepared)
	lib.Close()
	if err != nil {
		t.Fatal(err)
	}
	app.WaitUntil(5*time.Second, func() bool { return a.noteIcons["note"] != nil && !a.model.Loading })
	if err := os.Remove(filepath.Join(root, "picture/assets/icon.png")); err != nil {
		t.Fatal(err)
	}
	// The recursive watcher must invalidate icons even when note text is unchanged.
	app.WaitUntil(5*time.Second, func() bool { return a.noteIcons["picture"] == nil && !a.model.Loading })
	if a.model.Error != nil {
		t.Error(a.model.Error)
	}
	app.Post(func() {
		a.sidebarOpen.Set(false)
		a.sidebarOpen.Set(true)
	})
	app.Settle()
}
