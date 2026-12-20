package main

import (
	"net/url"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type galleryItem struct{ Target, Alt string }
type galleryBlock struct {
	Items []galleryItem
	Error string
}

func decodeMarkdown(value []byte) string {
	return string(util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(value))))
}

// Gallery resources stay inside the selected note's assets directory. Bare
// filenames retain the old syntax while using the current attachment layout.
func galleryTarget(target string) string {
	u, err := url.Parse(target)
	if err != nil || u.Scheme != "" || u.Host != "" || u.RawQuery != "" || u.ForceQuery || strings.Contains(target, "#") {
		return ""
	}
	p, err := url.PathUnescape(u.EscapedPath())
	if err != nil || strings.ContainsAny(p, "\\\x00") {
		return ""
	}
	if !strings.Contains(p, "/") {
		p = "assets/" + p
	}
	if !strings.HasPrefix(p, "assets/") {
		return ""
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." {
			return ""
		}
	}
	return (&url.URL{Path: p}).String()
}

func parseGallery(source string) galleryBlock {
	data := []byte(source)
	root := goldmark.New().Parser().Parse(text.NewReader(data))
	result := galleryBlock{}
	invalid := func() galleryBlock {
		return galleryBlock{Error: "Include only local images with alt text in the gallery."}
	}
	for block := root.FirstChild(); block != nil; block = block.NextSibling() {
		if _, ok := block.(*ast.TextBlock); ok && block.FirstChild() == nil {
			continue
		}
		// Reference definitions resolve links and images but render nothing.
		if _, ok := block.(*ast.LinkReferenceDefinition); ok {
			continue
		}
		if _, ok := block.(*ast.Paragraph); !ok {
			return invalid()
		}
		for node := block.FirstChild(); node != nil; node = node.NextSibling() {
			if whitespace, ok := node.(*ast.Text); ok && strings.TrimSpace(string(whitespace.Segment.Value(data))) == "" {
				continue
			}
			im, ok := node.(*ast.Image)
			if !ok {
				return invalid()
			}
			target, alt := galleryTarget(decodeMarkdown(im.Destination)), decodeMarkdown(im.Text(data))
			if target == "" || strings.TrimSpace(alt) == "" {
				return invalid()
			}
			result.Items = append(result.Items, galleryItem{target, alt})
		}
	}
	if len(result.Items) == 0 {
		result.Error = "Include at least one image in the gallery."
	}
	return result
}

func normalizeFenceCode(code string) string {
	return strings.TrimSuffix(strings.ReplaceAll(code, "\r\n", "\n"), "\n")
}

// Fenced galleries are keyed by their normalized fence content so that
// rendering matches parsed blocks without depending on block indices.
func markdownResources(body string) (map[string]galleryBlock, []string) {
	data := []byte(body)
	root := goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser().Parse(text.NewReader(data))
	galleries := map[string]galleryBlock{}
	var targets []string
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Image:
			targets = append(targets, decodeMarkdown(n.Destination))
		case *ast.FencedCodeBlock:
			var language string
			if n.Info != nil {
				if fields := strings.Fields(decodeMarkdown(n.Info.Text(data))); len(fields) > 0 {
					language = fields[0]
				}
			}
			if language == "gallery" {
				code := normalizeFenceCode(string(n.Lines().Value(data)))
				gallery := parseGallery(code)
				galleries[code] = gallery
				for _, item := range gallery.Items {
					targets = append(targets, item.Target)
				}
			}
		}
		return ast.WalkContinue, nil
	})
	return galleries, targets
}

func (a *application) renderGallery(cx *core.Scope, code string) core.Node {
	colors := ui.ColorsOf(cx)
	key := normalizeFenceCode(code)
	return core.Dynamic(func(cx *core.Scope) core.Node {
		a.trackImages()
		gallery, ok := a.galleries[key]
		if !ok {
			gallery = parseGallery(key)
		}
		if gallery.Error != "" {
			return core.Text{
				Content:   a.galleryErrorText(gallery.Error),
				Style:     ui.TypeBody,
				StyleFunc: ui.Colored(colors.Danger),
			}
		}
		children := make([]core.Node, 0, len(gallery.Items))
		for _, item := range gallery.Items {
			item := item
			bitmap := a.images[item.Target]
			width := core.Points(180)
			if bitmap != nil {
				w, h := bitmap.Size()
				if h > 0 {
					width = min(360, max(120, 180*core.Points(w)/core.Points(h)))
				}
			}
			var inner core.Node
			if bitmap != nil {
				inner = core.Image{
					Source:     bitmap.source,
					ResizeMode: core.Cover,
					Label:      item.Alt,
					Style:      core.Style{Width: core.Pct(100), Height: core.Pct(100)},
				}
			} else {
				inner = core.View{
					Style: core.Style{
						Width:          core.Pct(100),
						Height:         core.Pct(100),
						Padding:        core.All(10),
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
					},
					StyleFunc: ui.Filled(colors.Inset),
					Children: []core.Node{
						core.Text{
							Content:   item.Alt + "\n" + a.msg().ImageUnavailable(),
							Style:     ui.TypeCaption.Merge(core.Style{TextAlign: core.TextAlignCenter}),
							StyleFunc: ui.Colored(colors.Muted),
						},
					},
				}
			}
			disabled := bitmap == nil
			children = append(children, base.Button{
				Label:    item.Alt,
				Disabled: func() bool { return disabled },
				OnPress: func(core.PressEvent) {
					a.galleryPreview = item
					a.galleryPreviewOpen = true
					a.invalidate()
				},
				Style: core.Style{
					FlexBasis:    core.Pt(width),
					MaxWidth:     core.Pct(100),
					MinWidth:     core.Pt(0),
					Height:       core.Pt(180),
					CornerRadius: 8,
					Overflow:     core.Hidden,
				},
				Children: []core.Node{inner},
			})
		}
		return core.View{
			Style: core.Style{
				Direction: core.Row,
				Width:     core.Pct(100),
				MinWidth:  core.Pt(0),
				Wrap:      core.Wrap,
				Gap:       8,
			},
			Children: children,
		}
	})
}

// floatingDiscButton builds a translucent dark circular icon button using
// NSGo's filled IconButton so it stays legible over dimmed image previews and
// the dark relation graph in both themes.
func floatingDiscButton(icon func() *core.SVG, label string, onPress func(), testID string) ui.IconButton {
	return ui.IconButton{
		Icon:     icon,
		Label:    label,
		Variant:  ui.IconButtonFilled,
		Size:     36,
		IconSize: 18,
		Fill:     ui.Fixed(core.RGBA(0x000000, 0.55)),
		Tint:     ui.Fixed(core.RGB(0xFFFFFF)),
		OnPress:  onPress,
		TestID:   testID,
	}
}

// galleryDialog shows the activated thumbnail full-window over a dimmed
// backdrop. Clicking the backdrop or pressing Escape dismisses it.
func (a *application) galleryDialog(cx *core.Scope) core.Node {
	env := cx.Env()
	open := func() bool {
		a.track()
		a.trackImages()
		if !a.galleryPreviewOpen {
			return false
		}
		bm := a.images[a.galleryPreview.Target]
		if bm == nil {
			return false
		}
		iw, ih := bm.Size()
		return iw > 0 && ih > 0
	}
	closeDialog := func() {
		a.galleryPreviewOpen = false
		a.invalidate()
	}
	return base.Dialog{
		Open: open,
		OnOpenChange: func(next bool, _ base.Reason) {
			a.galleryPreviewOpen = next
			a.invalidate()
		},
		Animation:     core.ModalNone,
		LabelFunc:     func() string { a.track(); return a.galleryPreview.Alt },
		TestID:        "gallery-dialog",
		BackdropStyle: core.Style{Background: core.RGBA(0x000000, 0.72)},
		PopupStyleFunc: func() core.Style {
			a.track()
			a.trackImages()
			bm := a.images[a.galleryPreview.Target]
			if bm == nil {
				return core.Style{}
			}
			iw, ih := bm.Size()
			if iw <= 0 || ih <= 0 {
				return core.Style{}
			}
			win := env.Window()
			scale := min(max(core.Points(1), win.Width-96)/core.Points(iw), max(core.Points(1), win.Height-140)/core.Points(ih))
			return core.Style{
				Width:  core.Pt(core.Points(iw) * scale),
				Height: core.Pt(core.Points(ih) * scale),
			}
		},
		After: []core.Node{
			core.View{
				Style: core.Style{
					Position: core.Absolute,
					Top:      core.Pt(16),
					Right:    core.Pt(16),
					ZIndex:   2,
				},
				Children: []core.Node{
					floatingDiscButton(lucide.X, a.msg().Close(), closeDialog, "gallery-close"),
				},
			},
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				a.track()
				a.trackImages()
				bm := a.images[a.galleryPreview.Target]
				if bm == nil {
					return nil
				}
				return core.Image{
					Source:     bm.source,
					ResizeMode: core.Contain,
					Label:      a.galleryPreview.Alt,
					Style:      core.Style{Width: core.Pct(100), Height: core.Pct(100)},
				}
			}),
		},
	}
}
