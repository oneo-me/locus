package main

import (
	"math"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/oneo-dev/locus/internal/library"
	locusui "github.com/oneo-dev/locus/internal/ui"
)

// graphHierarchyOpacity keeps structural parent-child edges behind explicit
// note links while keeping the tree visible.
const graphHierarchyOpacity = 0.12

// graphAttachmentOpacity keeps a note's files visible without competing with
// note-to-note links.
const graphAttachmentOpacity = 0.35

// graphAttachmentGroup is a reserved group name. Note paths never contain an
// assets segment, so attachments start in their own sector of the layout.
const graphAttachmentGroup = "assets"

// graphBackdropOpacity dims the workspace deeply so the graph stays legible
// over the content behind it, while a little translucency still shows through.
const graphBackdropOpacity = 0.82

// Attachment nodes use yellow rather than a group color so files read as a
// distinct kind, independent of the note groups around them. Graph groups skip
// the matching hue band so no note group can be mistaken for a file.
var (
	graphAttachmentFill  = core.RGB(0xf0c23c)
	graphAttachmentLabel = core.RGB(0xf7e7a9)
)

const (
	graphAttachmentHueStart = 28.0
	graphAttachmentHueEnd   = 96.0
)

// graphDarkPalette returns the graph's fixed dark palette. The graph ignores
// the workspace appearance and always uses the dark palette; the background
// stays transparent so the dialog's dimmed backdrop shows through.
func graphDarkPalette() *locusui.GraphPalette {
	palette := locusui.DefaultGraphPalette(true)
	return &palette
}

// graphGroupColor assigns the fixed dark graph's group colors. It reserves the
// attachment yellow band and keeps fills as saturated mid-tones, so note
// groups stay distinct over the dimmed workspace instead of washing out.
func graphGroupColor(group string, index, count int, _ bool) (core.Color, core.Color) {
	hue := graphGroupHue(index, count)
	return graphHSL(hue, 66, 58), graphHSL(hue, 36, 85)
}

// graphGroupHue spaces group hues evenly around the wheel while skipping the
// attachment yellow band. The allowed arc starts just after the band and wraps
// through 0, so no two samples can collide at the seam.
func graphGroupHue(index, count int) float64 {
	const firstHue = 205.0
	span := 360 - (graphAttachmentHueEnd - graphAttachmentHueStart)
	start := math.Mod(firstHue-graphAttachmentHueEnd, span)
	t := math.Mod(start+float64(index)*span/float64(max(1, count)), span)
	return math.Mod(graphAttachmentHueEnd+t, 360)
}

// graphHSL converts an HSL color to sRGB.
func graphHSL(hue, saturation, lightness float64) core.Color {
	h := math.Mod(math.Mod(hue, 360)+360, 360) / 60
	s := max(0, min(saturation/100, 1))
	l := max(0, min(lightness/100, 1))
	chroma := (1 - math.Abs(2*l-1)) * s
	second := chroma * (1 - math.Abs(math.Mod(h, 2)-1))
	var r, g, b float64
	switch {
	case h < 1:
		r, g = chroma, second
	case h < 2:
		r, g = second, chroma
	case h < 3:
		g, b = chroma, second
	case h < 4:
		g, b = second, chroma
	case h < 5:
		r, b = second, chroma
	default:
		r, b = chroma, second
	}
	m := l - chroma/2
	channel := func(v float64) uint32 { return uint32(uint8(math.Round((v + m) * 255))) }
	return core.RGB(channel(r)<<16 | channel(g)<<8 | channel(b))
}

// toggleGraph shows the relation graph as a full-window dialog over the
// workspace. Opening resets the camera and recomputes link edges.
func (a *application) toggleGraph() {
	if a.graphOpen {
		a.closeGraph()
		return
	}
	if a.model.Root == "" {
		return
	}
	a.graphOpen = true
	if a.graphState != nil {
		a.graphState.ResetCamera()
	}
	a.loadGraphRelations()
	a.invalidate()
}

func (a *application) closeGraph() {
	if !a.graphOpen {
		return
	}
	a.graphOpen = false
	a.invalidate()
}

// invalidateGraphRelations forces the next load to recompute links and drops
// any in-flight result from the previous scan.
func (a *application) invalidateGraphRelations() {
	a.graphLinksKey = ""
	a.graphTicket++
}

// loadGraphRelations reads link edges in the background once per library scan.
// The hierarchy and nodes stay available immediately; link edges appear when
// the read finishes.
func (a *application) loadGraphRelations() {
	root := a.model.Root
	if root == "" || a.graphLinksKey == root {
		return
	}
	a.graphLinksKey = root
	a.graphLinks = nil
	a.graphAttachments = nil
	a.graphDirty = true
	a.graphTicket++
	ticket := a.graphTicket
	notes := a.model.Notes
	go func() {
		lib, err := library.Open(root)
		if err != nil {
			return
		}
		relations := lib.Relations(notes)
		attachments := lib.Attachments(notes)
		lib.Close()
		a.post(func() {
			if ticket == a.graphTicket && a.model.Root == root {
				a.graphLinks = relations
				a.graphAttachments = attachments
				a.graphDirty = true
				a.invalidate()
			}
		})
	}()
}

// openGraphNote leaves the graph and selects the double-clicked note.
func (a *application) openGraphNote(p string) {
	if library.Find(a.model.Notes, p) == nil {
		return
	}
	a.graphOpen = false
	a.navigate(p)
	a.selectNote(p)
	a.invalidate()
}

// graphDialog shows the relation graph full-window over a dimmed backdrop,
// with floating options and close controls in the top trailing corner.
func (a *application) graphDialog(cx *core.Scope) core.Node {
	if a.graphState == nil {
		a.graphState = locusui.NewGraphState(cx)
	}
	open := func() bool {
		a.track()
		return a.graphOpen && a.model.Root != ""
	}
	optionsFace := core.View{
		Style: core.Style{
			Width:          core.Pt(36),
			Height:         core.Pt(36),
			CornerRadius:   18,
			Background:     core.RGBA(0x000000, 0.55),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Hover:          &core.Style{Background: core.RGBA(0x000000, 0.7)},
			Active:         &core.Style{Background: core.RGBA(0x000000, 0.8)},
		},
		Children: []core.Node{
			ui.Icon(lucide.SlidersHorizontal, 18, ui.Fixed(core.RGB(0xFFFFFF))),
		},
	}
	return base.Dialog{
		Open: open,
		OnOpenChange: func(next bool, _ base.Reason) {
			a.graphOpen = next
			a.invalidate()
		},
		Animation:     core.ModalNone,
		LabelFunc:     func() string { a.track(); return a.msg().RelationGraph() },
		TestID:        "graph-dialog",
		BackdropStyle: core.Style{Background: core.RGBA(0x000000, graphBackdropOpacity)},
		PopupStyle: core.Style{
			Width:  core.Pct(100),
			Height: core.Pct(100),
		},
		After: []core.Node{
			core.View{
				Style: core.Style{
					Position:   core.Absolute,
					Top:        core.Pt(16),
					Right:      core.Pt(16),
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Gap:        8,
					ZIndex:     2,
				},
				Children: []core.Node{
					ui.Menu{
						TestID:    "graph-options",
						LabelFunc: func() string { a.track(); return a.msg().RelationGraphOptions() },
						Face:      optionsFace,
						Placement: core.PlaceBottom,
						Align:     core.AlignEnd,
						Children: []core.Node{
							ui.MenuItem{
								TestID:   "graph-show-attachments",
								TextFunc: func() string { a.track(); return a.msg().ShowAttachments() },
								Checked:  func() bool { a.track(); return a.state.GraphAttachments },
								OnSelect: func() {
									a.state.GraphAttachments = !a.state.GraphAttachments
									a.graphDirty = true
									a.invalidate()
								},
							},
						},
					},
					floatingDiscButton(lucide.X, a.msg().Close(), a.closeGraph, "graph-close"),
				},
			},
		},
		Children: []core.Node{
			locusui.GraphView{
				TestID:     "graph-view",
				State:      a.graphState,
				Data:       func() locusui.GraphData { a.track(); return a.graphData() },
				Label:      a.msg().RelationGraph(),
				OnOpen:     a.openGraphNote,
				Palette:    graphDarkPalette(),
				GroupColor: graphGroupColor,
				Style:      ui.FillRest,
				Empty: core.Text{
					ContentFunc: func() string { a.track(); return a.msg().NoNotes() },
					Style:       ui.TypeBody.Merge(core.Style{Color: core.RGB(0xa1a1aa)}),
				},
			},
		},
	}
}

// graphData projects the document tree and discovered links into nodes and
// edges. It is cached until the model or link results change.
func (a *application) graphData() locusui.GraphData {
	if !a.graphDirty {
		return a.graphDataCache
	}
	var nodes []locusui.GraphNode
	var edges []locusui.GraphEdge
	known := map[string]bool{}
	var walk func([]*library.Note, string)
	walk = func(notes []*library.Note, parent string) {
		for _, n := range notes {
			known[n.Path] = true
			nodes = append(nodes, locusui.GraphNode{ID: n.Path, Label: n.Title, Group: graphGroup(n.Path), Openable: true})
			if parent != "" {
				edges = append(edges, locusui.GraphEdge{Source: parent, Target: n.Path, Style: locusui.GraphEdgeStyle{Opacity: graphHierarchyOpacity}})
			}
			walk(n.Children, n.Path)
		}
	}
	walk(a.model.Notes, "")
	type edgeKey struct{ source, target string }
	seen := make(map[edgeKey]bool, len(edges)+len(a.graphLinks)+len(a.graphAttachments))
	for _, edge := range edges {
		seen[edgeKey{edge.Source, edge.Target}] = true
	}
	if a.state.GraphAttachments {
		for _, attachment := range a.graphAttachments {
			if !known[attachment.Note] {
				continue
			}
			id := graphAttachmentID(attachment.Note, attachment.Name)
			nodes = append(nodes, locusui.GraphNode{
				ID: id, Label: attachment.Name, Group: graphAttachmentGroup,
				Color: graphAttachmentFill, LabelColor: graphAttachmentLabel,
			})
			edges = append(edges, locusui.GraphEdge{Source: attachment.Note, Target: id, Style: locusui.GraphEdgeStyle{Opacity: graphAttachmentOpacity}})
			seen[edgeKey{attachment.Note, id}] = true
		}
	}
	for _, relation := range a.graphLinks {
		key := edgeKey{relation.Source, relation.Target}
		if seen[key] || !known[key.source] || !known[key.target] {
			continue
		}
		seen[key] = true
		edges = append(edges, locusui.GraphEdge{Source: relation.Source, Target: relation.Target})
	}
	a.graphDataCache = locusui.GraphData{Nodes: nodes, Edges: edges}
	a.graphDirty = false
	return a.graphDataCache
}

// graphGroup clusters top-level directories so the graph separates sections.
func graphGroup(p string) string {
	if i := strings.IndexByte(p, '/'); i >= 0 {
		return p[:i]
	}
	return ""
}

// graphAttachmentID addresses an attachment inside its note. Note paths never
// contain an assets segment, so the ID cannot collide with a note path.
func graphAttachmentID(note, name string) string {
	return note + "/assets/" + name
}
