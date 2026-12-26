package main

import (
	"errors"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/oneo-dev/locus/internal/preferences"
)

func TestNoticesRenderAsToasts(t *testing.T) {
	a := &application{cfg: preferences.Default()}
	a.cfg.Language = "english"
	a.errorNotice("first line\nsecond line")
	a.successNotice("Saved")
	if len(a.notices) != 2 {
		t.Fatalf("queued %d notices, want 2", len(a.notices))
	}
	if a.notices[0].kind != ui.ToastError || a.notices[0].title != "first line" || a.notices[0].description != "second line" {
		t.Fatalf("error notice %+v", a.notices[0])
	}
	if a.notices[1].kind != ui.ToastSuccess || a.notices[1].title != "Saved" {
		t.Fatalf("success notice %+v", a.notices[1])
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return a.root(cx)
	}, nsgotest.Size(650, 400))

	if len(a.notices) != 0 {
		t.Fatalf("flush left %d notices queued", len(a.notices))
	}
	if !hasText(app, "first line") || !hasText(app, "second line") || !hasText(app, "Saved") {
		t.Fatalf("toasts missing after flush: %q", app.Texts())
	}
	app.Post(func() { a.errorNotice("") })
	app.Settle()
	if len(a.notices) != 0 {
		t.Fatal("an empty message queued a notice")
	}
}

func TestModelErrorReportsOnce(t *testing.T) {
	a := &application{cfg: preferences.Default()}
	a.model.Error = errors.New("scan failed")
	a.changed()
	a.changed()
	if len(a.notices) != 1 || a.notices[0].title != "scan failed" {
		t.Fatalf("repeated error queued %+v", a.notices)
	}
	a.model.Error = nil
	a.changed()
	a.model.Error = errors.New("scan failed")
	a.changed()
	if len(a.notices) != 2 {
		t.Fatalf("a cleared error did not report again: %+v", a.notices)
	}
}
