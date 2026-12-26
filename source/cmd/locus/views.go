package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/oneo-dev/locus/internal/library"
)

func paths(notes []*library.Note) []string {
	if len(notes) == 0 {
		return nil
	}
	out := make([]string, len(notes))
	for i, n := range notes {
		out[i] = n.Path
	}
	return out
}

func stringsToAny(items []string) []any {
	if len(items) == 0 {
		return nil
	}
	out := make([]any, len(items))
	for i, s := range items {
		out[i] = s
	}
	return out
}

func (a *application) rebuildIndex() {
	a.index = map[string]*library.Note{}
	a.children = map[string][]string{}
	a.roots = paths(a.model.Notes)
	var project func([]*library.Note)
	project = func(notes []*library.Note) {
		for _, n := range notes {
			a.index[n.Path] = n
			a.children[n.Path] = paths(n.Children)
			project(n.Children)
		}
	}
	project(a.model.Notes)
}

func (a *application) hasBlockingOverlay() bool {
	return a.settingsOpen || a.commandsOpen || a.galleryPreviewOpen || a.graphOpen || a.choosing
}

func (a *application) root(cx *core.Scope) core.Node {
	a.ensureScope(cx)
	a.flushNotices()

	cx.OnKey("f5", a.refresh)
	cx.OnKey("mod+f", func() {
		a.commandsOpen = !a.commandsOpen
		a.invalidate()
	})
	cx.OnKey("mod+[", func() {
		if !a.hasBlockingOverlay() {
			a.back(-1)
		}
	})
	cx.OnKey("mod+]", func() {
		if !a.hasBlockingOverlay() {
			a.back(1)
		}
	})
	cx.OnKey("alt+left", func() {
		if !a.hasBlockingOverlay() {
			a.back(-1)
		}
	})
	cx.OnKey("alt+right", func() {
		if !a.hasBlockingOverlay() {
			a.back(1)
		}
	})

	return core.View{
		TestID: "locus-root",
		Style:  ui.FillRest,
		OnMouseDown: func(e core.MouseButtonEvent) {
			if a.hasBlockingOverlay() {
				return
			}
			switch e.Button {
			case core.MouseButtonBack:
				a.back(-1)
			case core.MouseButtonForward:
				a.back(1)
			}
		},
		Children: []core.Node{
			core.Show{
				When: func() bool {
					a.track()
					return a.model.Root == ""
				},
				Then: a.libraryPicker,
				Else: a.workspace,
			},
			a.graphDialog(cx),
			a.galleryDialog(cx),
			a.commandDialog(cx),
			a.settingsDialog(cx),
			ui.Toasts{
				Toaster:    a.toaster,
				Placement:  ui.ToastTop,
				Inset:      ui.ShellHeaderHeight(cx),
				CloseLabel: a.msg().Close(),
				TestID:     "toasts",
			},
		},
	}
}

func (a *application) workspace(cx *core.Scope) core.Node {
	return ui.SidebarShell{
		TestID:       "workspace-shell",
		DefaultWidth: 252,
		MinWidth:     252,
		MaxWidth:     520,
		Open:         a.sidebarOpen.Get,
		OnOpenChange: func(open bool) { a.sidebarOpen.Set(open) },
		Width:        a.sidebarWidth.Get,
		OnWidthChange: func(w core.Points) {
			a.sidebarWidth.Set(w)
		},
		SidebarActions: a.navigation(cx),
		Sidebar:        []core.Node{a.left(cx)},
		SidebarFooter:  a.toolbar(cx),
		Header:         []core.Node{a.title(cx)},
		Actions:        a.headerActions(cx),
		Content:        []core.Node{a.workspaceBody(cx)},
	}
}

func (a *application) workspaceBody(cx *core.Scope) core.Node {
	return core.View{
		Style: core.Style{
			Direction: core.Row,
			FlexGrow:  1,
			MinWidth:  core.Pt(0),
			MinHeight: core.Pt(0),
			Width:     core.Pct(100),
			Height:    core.Pct(100),
		},
		Children: []core.Node{
			core.View{
				Style: ui.FillRest.Merge(core.Style{MinWidth: core.Pt(0), MinHeight: core.Pt(0)}),
				Children: []core.Node{
					a.content(cx),
				},
			},
			core.Show{
				When: func() bool { a.track(); return a.agentOpen },
				Then: a.agentDrawer,
			},
		},
	}
}

func (a *application) left(cx *core.Scope) core.Node {
	a.ensureScope(cx)
	colors := ui.ColorsOf(cx)
	a.rebuildIndex()

	cx.Effect(func() {
		cur := a.treeSelection.Cursor()
		p, ok := cur.(string)
		if !ok || p == "" {
			return
		}
		cx.Untrack(func() {
			if a.model.Selected != p && a.index[p] != nil {
				a.navigate(p)
			}
		})
	})

	return core.View{
		TestID: "sidebar-body",
		Style:  ui.FillRest.Merge(core.Style{Gap: 8}),
		Children: []core.Node{
			core.View{
				Style:    core.Style{Width: core.Pct(100), FlexShrink: core.NoShrink, Padding: core.Symmetric(0, 8)},
				Children: []core.Node{a.search(cx)},
			},
			ui.Tree{
				TestID:        "doc-tree",
				Label:         "Document tree",
				Selection:     a.treeSelection,
				EstimatedSize: 32,
				Style:         ui.FillRest.Merge(core.Style{Width: core.Pct(100)}),
				Roots: func() []any {
					a.trackTree()
					a.rebuildIndex()
					return stringsToAny(a.roots)
				},
				Children: func(key any) []any {
					a.trackTree()
					p, _ := key.(string)
					return stringsToAny(a.children[p])
				},
				Expanded: func(key any) bool {
					a.trackTree()
					p, _ := key.(string)
					return a.isExpanded(p)
				},
				OnExpand: func(key any, open bool) {
					if p, ok := key.(string); ok {
						a.setExpanded(p, open)
					}
				},
				RowLabel: func(key any) string {
					p, _ := key.(string)
					if n := a.index[p]; n != nil {
						return n.Title
					}
					return p
				},
				Row: func(cx *core.Scope, item ui.TreeItem) core.Node {
					return core.Dynamic(func(cx *core.Scope) core.Node {
						a.trackTree()
						a.trackIcons()
						p, _ := item.Key().(string)
						n := a.index[p]
						if n == nil {
							return core.View{}
						}
						children := []core.Node{
							a.noteIcon(cx, n, 14),
							core.Text{
								Content:   n.Title,
								MaxLines:  1,
								Style:     ui.TypeBody.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
								StyleFunc: ui.Colored(colors.Text),
							},
						}
						if n.Modified {
							children = append(children, core.View{
								Label: a.msg().ModifiedFiles(),
								Style: core.Style{
									Width:        core.Pt(5),
									Height:       core.Pt(5),
									CornerRadius: 2.5,
									FlexShrink:   core.NoShrink,
								},
								StyleFunc: ui.Filled(colors.Accent),
							})
						}
						return core.View{
							Style: core.Style{
								Direction:  core.Row,
								FlexGrow:   1,
								FlexShrink: core.Shrink(1),
								MinWidth:   core.Pt(0),
								MinHeight:  core.Pt(20),
								AlignItems: core.AlignCenter,
								Gap:        8,
							},
							Children: children,
						}
					})
				},
			},
		},
	}
}

func (a *application) toolbar(cx *core.Scope) []core.Node {
	colors := ui.ColorsOf(cx)
	themeIcon := func() *core.SVG {
		a.track()
		switch a.cfg.Theme {
		case "light":
			return lucide.Sun()
		case "dark":
			return lucide.Moon()
		default:
			return lucide.Monitor()
		}
	}
	themeFace := core.View{
		Style: core.Style{
			Width:          core.Pt(28),
			Height:         core.Pt(28),
			CornerRadius:   8,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Hover:          &core.Style{Background: ui.Alpha(colors.Text(), 0.08)},
			Active:         &core.Style{Background: ui.Alpha(colors.Text(), 0.14)},
		},
		Children: []core.Node{
			ui.IconOf(themeIcon, 17, colors.Text),
		},
	}
	var themeItems []core.Node
	for _, mode := range []string{"system", "light", "dark"} {
		mode := mode
		themeItems = append(themeItems, ui.MenuItem{
			TestID:   "theme-" + mode,
			TextFunc: func() string { a.track(); return a.optionLabel(mode) },
			Checked:  func() bool { a.track(); return a.cfg.Theme == mode },
			OnSelect: func() {
				a.cfg.Theme = mode
				a.saveConfig()
				a.syncCanvasTheme()
				a.invalidate()
			},
		})
	}

	return []core.Node{
		ui.IconButton{
			TestID:    "toolbar-settings",
			Icon:      lucide.Settings,
			LabelFunc: func() string { a.track(); return a.msg().Settings() },
			Tint: func() core.Color {
				a.track()
				if a.updatePending() {
					return colors.Accent()
				}
				return colors.Text()
			},
			OnPress: a.toggleSettings,
		},
		ui.IconButton{
			TestID:    "toolbar-graph",
			Icon:      lucide.Network,
			IconSize:  16,
			LabelFunc: func() string { a.track(); return a.msg().RelationGraph() },
			Disabled:  func() bool { a.track(); return a.model.Root == "" },
			OnPress:   a.toggleGraph,
		},
		core.Show{
			When: func() bool { a.track(); return a.model.Loading },
			Then: func(cx *core.Scope) core.Node {
				return core.Text{
					ContentFunc: func() string { a.track(); return a.msg().Loading() },
					Style:       ui.TypeCaption,
					StyleFunc:   ui.Colored(colors.Muted),
				}
			},
		},
		ui.Spacer{},
		ui.IconButton{
			TestID: "toolbar-mcp",
			Icon:   lucide.Radio,
			Label:  "MCP",
			Tint: func() core.Color {
				a.track()
				if a.mcpError != "" {
					return colors.Danger()
				}
				if a.service != nil {
					return colors.Accent()
				}
				return colors.Text()
			},
			OnPress: a.openMCPSettings,
		},
		ui.Menu{
			TestID:    "toolbar-theme",
			LabelFunc: func() string { a.track(); return a.msg().Theme() },
			Face:      themeFace,
			Placement: core.PlaceTop,
			Align:     core.AlignEnd,
			Children:  themeItems,
		},
	}
}

func (a *application) openMCPSettings() {
	a.setSettingsCategory("mcp")
	a.setSettingsQuery("")
	if !a.settingsOpen {
		a.toggleSettings()
	} else {
		a.invalidate()
	}
}

func (a *application) navigation(cx *core.Scope) []core.Node {
	return []core.Node{
		ui.IconButton{
			TestID:    "nav-back",
			Icon:      lucide.ArrowLeft,
			LabelFunc: func() string { a.track(); return a.msg().Back() },
			Disabled:  func() bool { a.track(); return a.historyIndex <= 0 },
			OnPress:   func() { a.back(-1) },
		},
		ui.IconButton{
			TestID:    "nav-forward",
			Icon:      lucide.ArrowRight,
			LabelFunc: func() string { a.track(); return a.msg().Forward() },
			Disabled:  func() bool { a.track(); return a.historyIndex+1 >= len(a.history) },
			OnPress:   func() { a.back(1) },
		},
	}
}

func (a *application) search(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	shortcut := "Ctrl F"
	if runtime.GOOS == "darwin" {
		shortcut = "⌘ F"
	}
	return base.Button{
		TestID:    "sidebar-search",
		LabelFunc: func() string { a.track(); return a.msg().SearchNotes() },
		OnPress: func(core.PressEvent) {
			a.commandsOpen = true
			a.invalidate()
		},
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Width:        core.Pct(100),
			MinWidth:     core.Pt(0),
			Height:       core.Pt(32),
			FlexShrink:   core.NoShrink,
			Gap:          6,
			Padding:      core.Symmetric(0, 10),
			CornerRadius: ui.RadiusControl,
			BorderWidth:  1,
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background:   ui.Alpha(colors.Surface(), 0.5),
				BorderColor:  colors.Border(),
				Color:        colors.Muted(),
				Hover:        &core.Style{BorderColor: ui.Mix(colors.Border(), colors.Text(), 0.25)},
				FocusVisible: ui.FocusRing(cx, 0),
			}
		},
		Children: []core.Node{
			ui.Icon(lucide.Search, 15, colors.Muted),
			core.Text{
				ContentFunc: func() string { a.track(); return a.msg().SearchNotes() },
				MaxLines:    1,
				Style:       ui.TypeBody.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
				StyleFunc:   ui.Colored(colors.Muted),
			},
			core.Text{
				Content:   shortcut,
				MaxLines:  1,
				Style:     ui.TypeCaption.Merge(core.Style{FlexShrink: core.NoShrink}),
				StyleFunc: ui.Colored(colors.Faint),
			},
		},
	}
}

func (a *application) title(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return core.Dynamic(func(cx *core.Scope) core.Node {
		a.track()
		a.trackIcons()
		note := library.Find(a.model.Notes, a.model.Selected)
		title := "Locus"
		var children []core.Node
		if note != nil {
			title = note.Title
			children = append(children, core.View{
				Style:    core.Style{FlexShrink: core.NoShrink, Padding: core.Edges{Right: 4}},
				Children: []core.Node{a.noteIcon(cx, note, 16)},
			})
		}
		children = append(children, core.Text{
			Content:   title,
			MaxLines:  1,
			Role:      core.RoleHeader,
			Style:     ui.TypeLabel.Merge(core.Style{FontWeight: ui.Bold, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
			StyleFunc: ui.Colored(colors.Text),
		})
		return core.View{
			TestID: "content-title",
			Style: core.Style{
				Direction:  core.Row,
				AlignItems: core.AlignCenter,
				FlexGrow:   1,
				FlexShrink: core.Shrink(1),
				MinWidth:   core.Pt(0),
				Gap:        4,
			},
			Children: children,
		}
	})
}

func (a *application) headerActions(cx *core.Scope) []core.Node {
	colors := ui.ColorsOf(cx)
	hasNoteBody := func() bool {
		a.track()
		note := library.Find(a.model.Notes, a.model.Selected)
		return note != nil && note.HasBody
	}
	moreFace := core.View{
		Style: core.Style{
			Width:          core.Pt(28),
			Height:         core.Pt(28),
			CornerRadius:   8,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Hover:          &core.Style{Background: ui.Alpha(colors.Text(), 0.08)},
			Active:         &core.Style{Background: ui.Alpha(colors.Text(), 0.14)},
		},
		Children: []core.Node{
			ui.Icon(lucide.Ellipsis, 17, colors.Text),
		},
	}

	return []core.Node{
		core.Show{
			When: hasNoteBody,
			Then: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
					Children: []core.Node{
						ui.IconButton{
							TestID:    "action-copy-ref",
							Icon:      lucide.Link,
							LabelFunc: func() string { a.track(); return a.msg().CopyReference() },
							OnPress: func() {
								if note := library.Find(a.model.Notes, a.model.Selected); note != nil && a.cx != nil && !a.cx.Disposed() {
									a.cx.SetClipboard(library.Address(note.Path))
								}
							},
						},
						ui.IconButton{
							TestID:    "action-edit-note",
							Icon:      lucide.Pencil,
							LabelFunc: func() string { a.track(); return a.msg().EditNote() },
							OnPress: func() {
								if note := library.Find(a.model.Notes, a.model.Selected); note != nil {
									a.fileAction(note.Path, true)
								}
							},
						},
						ui.IconButton{
							TestID:    "action-open-dir",
							Icon:      lucide.Folder,
							LabelFunc: func() string { a.track(); return a.msg().OpenDirectory() },
							OnPress: func() {
								if note := library.Find(a.model.Notes, a.model.Selected); note != nil {
									a.fileAction(note.Path, false)
								}
							},
						},
					},
				}
			},
		},
		a.agentButton(cx),
		core.Show{
			When: hasNoteBody,
			Then: func(cx *core.Scope) core.Node {
				return ui.Menu{
					TestID:    "action-more",
					LabelFunc: func() string { a.track(); return a.msg().MoreActions() },
					Face:      moreFace,
					Placement: core.PlaceBottom,
					Align:     core.AlignEnd,
					Children: []core.Node{
						ui.MenuItem{
							TestID:   "more-upload-icon",
							TextFunc: func() string { a.track(); return a.msg().UploadIcon() },
							Disabled: func() bool { a.track(); return a.choosing },
							OnSelect: func() {
								if note := library.Find(a.model.Notes, a.model.Selected); note != nil {
									a.uploadIcon(note.Path)
								}
							},
						},
						core.Show{
							When: func() bool {
								a.track()
								note := library.Find(a.model.Notes, a.model.Selected)
								return note != nil && note.Canvas != ""
							},
							Then: func(cx *core.Scope) core.Node {
								return ui.MenuItem{
									TestID:   "more-export-canvas",
									TextFunc: func() string { a.track(); return a.msg().ExportCanvas() },
									Disabled: func() bool { a.track(); return a.session == nil || a.exporting },
									OnSelect: a.exportCanvas,
								}
							},
						},
					},
				}
			},
		},
	}
}

// rewriteLocusBlocks turns case-sensitive gallery and attachments fenced code
// blocks into textview.Custom nodes so ui.TextView renders them full-width via
// RenderCustom while leaving all ordinary code blocks untouched.
func rewriteLocusBlocks(blocks []textview.Block) []textview.Block {
	if len(blocks) == 0 {
		return blocks
	}
	out := make([]textview.Block, len(blocks))
	for i, b := range blocks {
		switch blk := b.(type) {
		case textview.CodeBlock:
			if blk.Language == "gallery" || blk.Language == "attachments" {
				out[i] = textview.Custom{Name: blk.Language, Text: blk.Code}
			} else {
				out[i] = blk
			}
		case textview.Blockquote:
			blk.Children = rewriteLocusBlocks(blk.Children)
			out[i] = blk
		case textview.List:
			items := make([]textview.ListItem, len(blk.Items))
			for j, it := range blk.Items {
				it.Children = rewriteLocusBlocks(it.Children)
				items[j] = it
			}
			blk.Items = items
			out[i] = blk
		case textview.Details:
			blk.Children = rewriteLocusBlocks(blk.Children)
			out[i] = blk
		default:
			out[i] = b
		}
	}
	return out
}

func parseLocusMarkdown(body string) textview.Document {
	doc := textview.Parse(body)
	doc.Blocks = rewriteLocusBlocks(doc.Blocks)
	return doc
}

func (a *application) renderCustomBlock(cx *core.Scope, node textview.Custom) core.Node {
	switch node.Name {
	case "gallery":
		return a.renderGallery(cx, node.Text)
	case "attachments":
		return a.renderAttachments(cx, node.Text)
	default:
		return nil
	}
}

func (a *application) ensureDocumentParsed() {
	key := a.model.Root + "\x00" + a.model.Selected + "\x00" + a.model.Document.Body
	if a.documentKey == key {
		return
	}
	a.documentKey = key
	a.renderedSource = a.model.Document.Body
	a.parsedDoc = parseLocusMarkdown(a.renderedSource)
	a.galleries, _ = markdownResources(a.renderedSource)
	a.attachmentBlocks = prepareAttachments(a.renderedSource)
}

func (a *application) content(cx *core.Scope) core.Node {
	a.ensureScope(cx)
	colors := ui.ColorsOf(cx)

	return core.View{
		TestID: "content-area",
		Style:  ui.FillRest.Merge(core.Style{Position: core.Relative}),
		Children: []core.Node{
			core.Show{
				When: func() bool {
					a.track()
					note := library.Find(a.model.Notes, a.model.Selected)
					return note != nil && note.Canvas != ""
				},
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: ui.FillRest,
						Children: []core.Node{
							core.Show{
								When: func() bool {
									a.track()
									note := library.Find(a.model.Notes, a.model.Selected)
									return note != nil && note.Summary != ""
								},
								Then: func(cx *core.Scope) core.Node {
									return core.View{
										Style: core.Style{Width: core.Pct(100), FlexShrink: core.NoShrink},
										Children: []core.Node{
											core.Text{
												ContentFunc: func() string {
													a.track()
													if note := library.Find(a.model.Notes, a.model.Selected); note != nil {
														return note.Summary
													}
													return ""
												},
												Style:     ui.TypeBody.Merge(core.Style{Padding: core.Edges{Right: 16, Bottom: 12, Left: 16}}),
												StyleFunc: ui.Colored(colors.Text),
											},
											core.View{
												Style:     core.Style{Width: core.Pct(100), Height: core.Pt(1), FlexShrink: core.NoShrink},
												StyleFunc: ui.Filled(colors.Border),
											},
										},
									}
								},
							},
							a.canvasView(cx),
						},
					}
				},
				Else: func(cx *core.Scope) core.Node {
					return core.Dynamic(func(cx *core.Scope) core.Node {
						a.track()
						note := library.Find(a.model.Notes, a.model.Selected)
						if note == nil {
							return core.View{Style: ui.FillRest}
						}
						if a.articleScrollRoot != a.model.Root || a.articleScrollNote != a.model.Selected {
							a.articleScrollRoot, a.articleScrollNote = a.model.Root, a.model.Selected
							cx.Untrack(func() { a.articleScrollY.Set(0) })
						}
						a.ensureDocumentParsed()
						title := note.Title
						summary := note.Summary
						meta := a.model.Document.Metadata
						doc := a.parsedDoc

						return core.View{
							Style: ui.FillRest.Merge(core.Style{Position: core.Relative}),
							Children: []core.Node{
								core.Scroll{
									TestID: "article-scroll",
									Style:  ui.FillRest,
									OnScroll: func(e core.ScrollEvent) {
										a.articleScrollY.Set(e.Offset.Y)
									},
									Children: []core.Node{
										core.View{
											Style: core.Style{
												Width:      core.Pct(100),
												MinWidth:   core.Pt(0),
												MinHeight:  core.Pt(core.Points(atmosphereHeight)),
												AlignItems: core.AlignCenter,
												Position:   core.Relative,
											},
											Children: []core.Node{
												core.Canvas{
													TestID: "article-atmosphere",
													Style: core.Style{
														Position:      core.Absolute,
														Top:           core.Pt(0),
														Left:          core.Pt(0),
														Right:         core.Pt(0),
														Height:        core.Pt(core.Points(atmosphereHeight)),
														PointerEvents: core.PointerEventsNone,
													},
													Draw: func(d *core.Drawing, size core.Size) {
														atmo := deriveNoteAtmosphere(title, cx.Dark())
														atmo.draw(drawingAtmospherePainter{d: d}, atmosphereBounds{
															W: float32(size.Width),
															H: float32(size.Height),
														})
													},
												},
												core.View{
													Style: core.Style{
														Width:    core.Pct(100),
														MaxWidth: core.Pt(core.Points(noteMaxWidth)),
														MinWidth: core.Pt(0),
														Padding:  core.Edges{Top: 16, Right: 16, Bottom: 56, Left: 16},
														Gap:      22,
													},
													Children: []core.Node{
														core.Dynamic(func(cx *core.Scope) core.Node {
															atmo := deriveNoteAtmosphere(title, cx.Dark())
															return noteMetadataPanel(cx, summary, meta, atmo.panel.ui())
														}),
														ui.TextView{
															TestID:       "article-markdown",
															Document:     doc,
															Selectable:   true,
															OnLinkPress:  func(e textview.LinkPressEvent) { a.openLink(e.URL) },
															RenderImage:  a.renderMarkdownImage,
															RenderCustom: a.renderCustomBlock,
														},
													},
												},
											},
										},
									},
								},
								core.Show{
									When: func() bool { return a.articleScrollY.Get() > 0 },
									Then: func(cx *core.Scope) core.Node {
										return core.View{
											TestID:        "article-scroll-border",
											PointerEvents: core.PointerEventsNone,
											Style: core.Style{
												Position: core.Absolute,
												Top:      core.Pt(0),
												Left:     core.Pt(0),
												Right:    core.Pt(0),
												Height:   core.Pt(1),
												ZIndex:   1,
											},
											StyleFunc: ui.Filled(colors.Border),
										}
									},
								},
							},
						}
					})
				},
			},
		},
	}
}

func (a *application) selectNote(p string) {
	a.graphOpen = false
	parts := strings.Split(p, "/")
	for i := 1; i < len(parts); i++ {
		if a.expanded == nil {
			a.expanded = map[string]bool{}
		}
		a.expanded[strings.Join(parts[:i], "/")] = true
	}
	a.bumpTree()
	a.focusNote(p)
}

func (a *application) isNoteVisible(p string) bool {
	parts := strings.Split(p, "/")
	for i := 1; i < len(parts); i++ {
		if !a.expanded[strings.Join(parts[:i], "/")] {
			return false
		}
	}
	return library.Find(a.model.Notes, p) != nil
}

func (a *application) focusNote(p string) {
	a.cursor = -1
	row := 0
	var walk func([]*library.Note)
	walk = func(notes []*library.Note) {
		for _, n := range notes {
			if n.Path == p {
				a.cursor = row
			}
			row++
			if a.expanded[n.Path] {
				walk(n.Children)
			}
		}
	}
	walk(a.model.Notes)
	if a.treeSelection != nil {
		if a.cursor >= 0 {
			a.treeSelection.Set(p)
		} else {
			a.treeSelection.Clear()
		}
	}
	a.model.Select(p)
	a.invalidate()
}

func (a *application) commandDialog(cx *core.Scope) core.Node {
	return ui.CommandDialog{
		TestID: "command-dialog",
		Open: func() bool {
			a.track()
			return a.commandsOpen
		},
		OnOpenChange: func(open bool, _ base.Reason) {
			a.commandsOpen = open
			a.invalidate()
		},
		Command: ui.Command{
			TestID:          "command-palette",
			Label:           a.msg().SearchNotes(),
			PlaceholderFunc: func() string { a.track(); return a.msg().SearchNotes() },
			Items: func() []base.CommandItem {
				a.track()
				m := a.msg()
				items := []base.CommandItem{
					{ID: "@settings", Label: m.Settings()},
					{ID: "@open", Label: m.OpenLibrary()},
					{ID: "@refresh", Label: m.Refresh()},
					{ID: "@agent", Label: m.Agent(), Disabled: a.model.Root == ""},
					{ID: "@graph", Label: m.RelationGraph(), Disabled: a.model.Root == ""},
					{ID: "@updates", Label: m.CheckForUpdates()},
				}
				var walk func([]*library.Note)
				walk = func(notes []*library.Note) {
					for _, n := range notes {
						items = append(items, base.CommandItem{
							ID:       "note/" + n.Path,
							Label:    n.Title,
							Keywords: []string{n.Path, n.Summary},
						})
						walk(n.Children)
					}
				}
				walk(a.model.Notes)
				return items
			},
			OnSelect: func(id string) {
				a.commandsOpen = false
				switch id {
				case "@settings":
					a.toggleSettings()
				case "@open":
					a.chooseLibrary()
				case "@refresh":
					a.refresh()
				case "@agent":
					a.toggleAgent()
				case "@graph":
					a.toggleGraph()
				case "@updates":
					a.checkForUpdates()
				default:
					p := strings.TrimPrefix(id, "note/")
					a.navigate(p)
					a.selectNote(p)
				}
				a.invalidate()
			},
		},
	}
}

func (a *application) fileAction(note string, edit bool) {
	root, editor := a.model.Root, a.cfg.Editor
	go func() {
		lib, err := library.Open(root)
		var target string
		if err == nil {
			var dir string
			dir, err = lib.ResolvePath(note)
			lib.Close()
			if err == nil {
				target = dir
				if edit {
					target = filepath.Join(dir, "index.md")
				}
				if edit && editor == "visual-studio-code" {
					err = exec.Command("code", target).Run()
					target = ""
				}
			}
		}
		if err != nil {
			a.post(func() { a.errorNotice(err.Error()) })
			return
		}
		if target != "" {
			a.post(func() {
				if a.cx != nil && !a.cx.Disposed() {
					a.cx.OpenFile(core.SharedFile{Path: target}, func(_ bool, openErr error) {
						if openErr != nil {
							a.errorNotice(openErr.Error())
						}
					})
				}
			})
		}
	}()
}
