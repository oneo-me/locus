package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/oneo-dev/locus/internal/library"
	"github.com/oneo-dev/locus/internal/preferences"
)

func TestNoteEmoji(t *testing.T) {
	for _, value := range []string{"😀", "👩🏽‍💻", "🇨🇳", "❤️", "1️⃣"} {
		if noteEmoji(value) != value {
			t.Errorf("lost emoji %q", value)
		}
	}
	for _, value := range []string{"", "assets/icon.png", "https://host/icon.png", "../icon.png", "title", "123", "😀\n"} {
		if noteEmoji(value) != "" {
			t.Errorf("accepted %q", value)
		}
	}
}

func iconPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	src := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			src.Set(x, y, color.NRGBA{R: 240, A: 255})
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, src); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func TestDecodeNoteIcon(t *testing.T) {
	if decodeNoteIcon(iconPNG(t, 64, 32)) == nil {
		t.Fatal("valid PNG rejected")
	}
	for _, data := range [][]byte{nil, []byte("not PNG"), iconPNG(t, 1001, 1000), make([]byte, (4<<20)+1)} {
		if decodeNoteIcon(data) != nil {
			t.Fatal("invalid or oversized PNG accepted")
		}
	}
}

func TestSidebarNoteIcons(t *testing.T) {
	a := &application{cfg: preferences.Default()}
	a.cfg.Language = "english"
	a.model.Root = "library"
	a.model.Notes = []*library.Note{
		{Path: "emoji", Title: "Emoji note", HasBody: true, Icon: "👩🏽‍💻"},
		{Path: "image", Title: "Image note", HasBody: true, Icon: "assets/icon.png"},
		{Path: "missing", Title: "Missing icon", HasBody: true, Icon: "assets/icon.png"},
	}
	a.noteIcons = map[string]*decodedBitmap{"image": decodeNoteIcon(iconPNG(t, 32, 32))}
	a.resetTree()

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		return a.left(cx)
	}, nsgotest.Size(252, 600))

	if !hasText(app, "👩🏽‍💻") {
		t.Fatalf("missing emoji in sidebar: %v", app.Texts())
	}
	for _, n := range a.model.Notes {
		if !hasText(app, n.Title) {
			t.Fatalf("lost row %s", n.Path)
		}
	}
	icon := app.Find("label:Note icon")
	if icon.Frame.Size.Width != 14 || icon.Frame.Size.Height != 14 {
		t.Fatalf("expected 14-pixel sidebar icon: %+v", icon.Frame)
	}

	a.model.Selected = "emoji"
	titleApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.cx = nil
		a.rev = nil
		a.iconsRev = nil
		a.ensureScope(cx)
		return core.View{Style: ui.FillRest, Children: []core.Node{a.title(cx)}}
	}, nsgotest.Size(650, 48))
	if !hasText(titleApp, "👩🏽‍💻") || !hasText(titleApp, "Emoji note") {
		t.Fatalf("title lost note icon: %v", titleApp.Texts())
	}

	titleApp.Post(func() {
		a.model.Selected = "image"
		a.invalidate()
	})
	titleApp.Settle()
	titleIcon := titleApp.Find("label:Note icon")
	if titleIcon.Frame.Size.Width != 16 || titleIcon.Frame.Size.Height != 16 {
		t.Fatalf("expected unchanged 16-pixel title icon: %+v", titleIcon.Frame)
	}
	label := titleApp.Find("text:Image note")
	if gap := label.Frame.Origin.X - (titleIcon.Frame.Origin.X + titleIcon.Frame.Size.Width); gap != 8 {
		t.Fatalf("expected 8-pixel icon/title gap: got %v (icon=%+v title=%+v)", gap, titleIcon.Frame, label.Frame)
	}

	n := &library.Note{Path: "note", HasBody: true}
	for _, value := range []string{"assets/icon.png", "icon.png"} {
		n.Icon = value
		if iconImagePath(n) != "note/assets/icon.png" {
			t.Fatal("incorrect image path")
		}
	}
	n.Icon = "../icon.png"
	if iconImagePath(n) != "" {
		t.Fatal("unsafe image reference accepted")
	}
}
