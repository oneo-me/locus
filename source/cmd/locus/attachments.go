package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/oneo-dev/locus/internal/library"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type attachmentItem struct{ name, resource string }
type attachmentBlock struct {
	items   []attachmentItem
	invalid bool
}

// Parse only the legacy link-only syntax. Filesystem checks belong to activation,
// outside frame construction, and are repeated even for previously used links.
func parseAttachments(source string) attachmentBlock {
	data := []byte(source)
	doc := goldmark.New().Parser().Parse(text.NewReader(data))
	result := attachmentBlock{}
	invalid := func() attachmentBlock { return attachmentBlock{invalid: true} }
	for p := doc.FirstChild(); p != nil; p = p.NextSibling() {
		if _, ok := p.(*ast.TextBlock); ok && p.ChildCount() == 0 {
			continue
		}
		// Reference definitions resolve links and images but render nothing.
		if _, ok := p.(*ast.LinkReferenceDefinition); ok {
			continue
		}
		if _, ok := p.(*ast.Paragraph); !ok {
			return invalid()
		}
		for n := p.FirstChild(); n != nil; n = n.NextSibling() {
			if t, ok := n.(*ast.Text); ok && strings.TrimSpace(string(t.Segment.Value(data))) == "" {
				continue
			}
			link, ok := n.(*ast.Link)
			if !ok {
				return invalid()
			}
			target := string(link.Destination)
			if !strings.HasPrefix(target, "assets/") {
				return invalid()
			}
			resource, err := library.DecodeResource(target)
			if err != nil {
				return invalid()
			}
			parts := strings.Split(resource, "/")
			if len(parts) != 2 || parts[1] == "icon.png" {
				return invalid()
			}
			// Link labels may contain emphasis, but never embedded images or HTML.
			valid := true
			ast.Walk(link, func(child ast.Node, entering bool) (ast.WalkStatus, error) {
				if entering {
					switch child.(type) {
					case *ast.Link, *ast.Text, *ast.String, *ast.Emphasis, *ast.CodeSpan:
					default:
						valid = false
					}
				}
				return ast.WalkContinue, nil
			})
			if !valid || strings.TrimSpace(string(link.Text(data))) != parts[1] {
				return invalid()
			}
			result.items = append(result.items, attachmentItem{parts[1], resource})
		}
	}
	if len(result.items) == 0 {
		return invalid()
	}
	return result
}

func prepareAttachments(source string) map[string]attachmentBlock {
	data := []byte(source)
	doc := goldmark.New().Parser().Parse(text.NewReader(data))
	blocks := map[string]attachmentBlock{}
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if block, ok := n.(*ast.FencedCodeBlock); entering && ok && string(block.Language(data)) == "attachments" {
			code := normalizeFenceCode(string(block.Lines().Value(data)))
			blocks[code] = parseAttachments(code)
		}
		return ast.WalkContinue, nil
	})
	return blocks
}

func (a *application) renderAttachments(cx *core.Scope, code string) core.Node {
	colors := ui.ColorsOf(cx)
	key := normalizeFenceCode(code)
	parsed, ok := a.attachmentBlocks[key]
	if !ok {
		parsed = parseAttachments(key)
	}
	if parsed.invalid {
		return core.View{
			Style: core.Style{Width: core.Pct(100), MinWidth: core.Pt(0), Gap: 2},
			Children: []core.Node{
				core.Text{
					Content:   a.msg().CouldNotShowAttachments(),
					Style:     ui.TypeBody,
					StyleFunc: ui.Colored(colors.Danger),
				},
				core.Text{
					Content:   a.msg().UseOnlyAssetsLinks(),
					Style:     ui.TypeCaption,
					StyleFunc: ui.Colored(colors.Muted),
				},
			},
		}
	}
	rows := make([]core.Node, 0, len(parsed.items))
	for _, item := range parsed.items {
		item := item
		rows = append(rows, ui.Press{
			Label: item.name,
			Scale: 0.99,
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyStart,
				Gap:            8,
				Width:          core.Pct(100),
				MinWidth:       core.Pt(0),
				MinHeight:      core.Pt(32),
				Padding:        core.Symmetric(6, 12),
				CornerRadius:   8,
				BorderCurve:    core.BorderCurveContinuous,
				BorderWidth:    1,
			},
			StyleFunc: func() core.Style {
				return core.Style{
					BorderColor: colors.Border(),
					Background:  colors.Field(),
				}
			},
			OnPress: func() { a.revealAttachment(item) },
			Children: []core.Node{
				ui.Icon(lucide.File, 16, colors.Muted),
				core.Text{
					Content:   item.name,
					Style:     ui.TypeBody.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
					StyleFunc: ui.Colored(colors.Text),
				},
			},
		})
	}
	return core.View{
		Style: core.Style{
			Width:    core.Pct(100),
			MinWidth: core.Pt(0),
			Gap:      4,
		},
		Children: rows,
	}
}

func (a *application) revealAttachment(item attachmentItem) {
	root, note := a.model.Root, a.model.Selected
	go func() {
		lib, err := library.Open(root)
		var target string
		if err == nil {
			var notePath string
			notePath, err = lib.ResolvePath(note)
			if err == nil && !lib.Exists(note+"/"+item.resource) {
				err = fmt.Errorf("attachment is missing or unsafe: %s", item.name)
			}
			if err == nil {
				target = filepath.Join(notePath, filepath.FromSlash(item.resource))
			}
			lib.Close()
		}
		a.post(func() {
			if err != nil {
				if a.model.Root == root && a.model.Selected == note {
					a.errorNotice(err.Error())
				}
				return
			}
			if a.cx != nil && !a.cx.Disposed() {
				desktop.RevealFile(a.cx, target, func(revealErr error) {
					if revealErr != nil {
						a.errorNotice(revealErr.Error())
					}
				})
			}
		})
	}()
}
