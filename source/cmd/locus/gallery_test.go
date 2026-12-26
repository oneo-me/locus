package main

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/oneo-dev/locus/internal/preferences"
)

func hasText(app *nsgotest.App, want string) bool {
	for _, text := range app.Texts() {
		if text == want || strings.Contains(text, want) {
			return true
		}
	}
	return false
}

func TestGallerySyntax(t *testing.T) {
	for _, body := range []string{
		"![Sea](sea.png)\n![Coast](assets/coast.png)",
		"![Sea](sea.png)\n\n![Coast](assets/coast.png)",
		"![Sea][a]\n![Coast](assets/coast.png)\n\n[a]: sea.png",
	} {
		got := parseGallery(body)
		want := []galleryItem{{"assets/sea.png", "Sea"}, {"assets/coast.png", "Coast"}}
		if got.Error != "" || !reflect.DeepEqual(got.Items, want) {
			t.Fatalf("%q: %+v", body, got)
		}
	}
	for _, body := range []string{"", "![](assets/a.png)", "Text ![A](assets/a.png)", "- ![A](assets/a.png)", "![A](https://example.com/a.png)", "![A](../a.png)", "![A](assets/%2e%2e/a.png)", "![A](/assets/a.png)", "![A](locus://other/assets/a.png)", "![A](assets/a.png?query)", "[![A](assets/a.png)](https://example.com)"} {
		if got := parseGallery(body); got.Error == "" || len(got.Items) != 0 {
			t.Errorf("accepted invalid gallery %q: %+v", body, got)
		}
	}
	got := parseGallery("![A &amp; B](assets/a%20b.png)")
	if got.Error != "" || got.Items[0] != (galleryItem{"assets/a%20b.png", "A & B"}) {
		t.Fatal(got)
	}
}

func TestGalleryFenceDiscovery(t *testing.T) {
	body := "![Outside](assets/out.png)\n\n```go\n![Not an image](assets/code.png)\n```\n\n> ```gallery\n> ![One](one.png)\n> ```\n\n~~~gallery\n![Two](assets/two.png)\n~~~\n\n```Gallery\n![Case sensitive](assets/no.png)\n```"
	galleries, targets := markdownResources(body)
	alts := map[string]bool{}
	for _, gallery := range galleries {
		for _, item := range gallery.Items {
			alts[item.Alt] = true
		}
	}
	if len(galleries) != 2 || !alts["One"] || !alts["Two"] {
		t.Fatal(galleries)
	}
	if !reflect.DeepEqual(targets, []string{"assets/out.png", "assets/one.png", "assets/two.png"}) {
		t.Fatal(targets)
	}
}

func TestGalleryPreview(t *testing.T) {
	bitmap, _, err := decodeGalleryImage(iconPNG(t, 320, 180), 320*180, imageMaxPixels)
	if err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		a := &application{
			cfg:    preferences.Default(),
			images: map[string]*decodedBitmap{"assets/one.png": bitmap},
		}
		a.cfg.Language = "english"
		body := "```gallery\n![One](one.png)\n![Missing](missing.png)\n```"
		a.galleries, _ = markdownResources(body)
		doc := parseLocusMarkdown(body)

		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			a.ensureScope(cx)
			if dark {
				cx.SetAppearance(core.AppearanceDark)
			} else {
				cx.SetAppearance(core.AppearanceLight)
			}
			return core.View{
				Style: ui.FillRest,
				Children: []core.Node{
					ui.TextView{
						Document:     doc,
						RenderCustom: a.renderCustomBlock,
					},
					a.galleryDialog(cx),
				},
			}
		}, nsgotest.Size(420, 600))

		if !hasText(app, "Missing\nImage unavailable") {
			t.Fatalf("missing image fallback absent: %v", app.Texts())
		}
		app.Press("label:One")
		if !a.galleryPreviewOpen {
			t.Fatal("preview did not open")
		}
		closeBtn := app.Find("id:gallery-close")
		closeFrame := closeBtn.WindowFrame()
		if closeFrame.Origin.X < 300 || closeFrame.Origin.Y > 80 {
			t.Fatalf("close control is not in the window's top-right: %+v", closeFrame)
		}
		app.Press("id:gallery-close")
		if a.galleryPreviewOpen {
			t.Fatal("preview did not close")
		}
		app.Press("label:One")
		if !a.galleryPreviewOpen {
			t.Fatal("preview did not reopen")
		}
		app.Key("escape")
		if a.galleryPreviewOpen {
			t.Fatal("Escape did not close preview")
		}
	}
}

var _ = slices.Contains[[]string, string]
