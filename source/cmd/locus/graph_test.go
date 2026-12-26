package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/oneo-dev/locus/internal/library"
	"github.com/oneo-dev/locus/internal/preferences"
	locusui "github.com/oneo-dev/locus/internal/ui"
)

func graphFixture() *application {
	a := &application{cfg: preferences.Default(), historyIndex: -1}
	a.cfg.Language = "english"
	a.model.Root = "library"
	a.model.Dispatch = func(func()) {}
	a.model.Notes = []*library.Note{
		{Path: "index", Title: "Index", HasBody: true},
		{Path: "guide", Title: "Guide", HasBody: true, Children: []*library.Note{
			{Path: "guide/setup", Title: "Setup", HasBody: true},
		}},
		{Path: "reference", Title: "Reference", HasBody: true},
	}
	a.graphLinks = []library.Relation{{Source: "guide", Target: "reference"}}
	a.graphAttachments = []library.Attachment{{Note: "guide", Name: "setup.png"}}
	a.graphDirty = true
	a.resetTree()
	return a
}

func TestGraphDataProjectsHierarchyAndLinks(t *testing.T) {
	a := graphFixture()
	data := a.graphData()
	if len(data.Nodes) != 4 {
		t.Fatalf("nodes = %d, want 4", len(data.Nodes))
	}
	byID := map[string]int{}
	for i, node := range data.Nodes {
		byID[node.ID] = i
		if !node.Openable {
			t.Fatalf("node %s is not openable", node.ID)
		}
	}
	if _, ok := byID["guide/setup"]; !ok {
		t.Fatal("missing nested node")
	}
	if got := data.Nodes[byID["guide"]].Group; got != "" {
		t.Fatalf("top-level group = %q, want empty", got)
	}
	if got := data.Nodes[byID["guide/setup"]].Group; got != "guide" {
		t.Fatalf("nested group = %q, want guide", got)
	}
	edges := map[[2]string]float32{}
	for _, edge := range data.Edges {
		edges[[2]string{edge.Source, edge.Target}] = edge.Style.Opacity
	}
	if _, ok := edges[[2]string{"guide", "guide/setup"}]; !ok {
		t.Fatal("missing hierarchy edge")
	}
	if opacity, ok := edges[[2]string{"guide", "reference"}]; !ok || opacity != 0 {
		t.Fatalf("link edge = %v, %v; want default opacity", opacity, ok)
	}
	if a.graphDirty {
		t.Fatal("graph data cache was not filled")
	}
	if again := a.graphData(); len(again.Nodes) != len(data.Nodes) {
		t.Fatal("cached data changed")
	}
}

func TestGraphDataShowsAttachmentsWhenEnabled(t *testing.T) {
	a := graphFixture()
	a.state.GraphAttachments = true
	data := a.graphData()
	if len(data.Nodes) != 5 {
		t.Fatalf("nodes = %d, want 5", len(data.Nodes))
	}
	byID := map[string]locusui.GraphNode{}
	for _, node := range data.Nodes {
		byID[node.ID] = node
	}
	attachment, ok := byID["guide/assets/setup.png"]
	if !ok {
		t.Fatal("missing attachment node")
	}
	if attachment.Openable || attachment.Label != "setup.png" || attachment.Group != graphAttachmentGroup {
		t.Fatalf("attachment node = %+v", attachment)
	}
	if attachment.Color != graphAttachmentFill || attachment.LabelColor != graphAttachmentLabel {
		t.Fatalf("attachment node color = %+v", attachment)
	}
	found := false
	for _, edge := range data.Edges {
		if edge.Source == "guide" && edge.Target == "guide/assets/setup.png" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing note-to-attachment edge")
	}
	a.state.GraphAttachments = false
	a.graphDirty = true
	if got := len(a.graphData().Nodes); got != 4 {
		t.Fatalf("nodes after hiding attachments = %d, want 4", got)
	}
}

func TestGraphOverlayTogglesAttachments(t *testing.T) {
	a := graphFixture()
	a.graphOpen = true
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		return core.View{
			Style:    ui.FillRest,
			Children: []core.Node{a.graphDialog(cx)},
		}
	}, nsgotest.Size(900, 700))

	if hasText(app, "Double-click a note to open it.") {
		t.Fatal("the double-click hint should be removed")
	}
	closeBtn := app.Find("id:graph-close")
	closeFrame := closeBtn.WindowFrame()
	if closeFrame.Origin.X < 600 || closeFrame.Origin.Y > 160 {
		t.Fatalf("close control is not in the window's top-right: %+v", closeFrame)
	}
	app.Find("id:graph-options")
	app.Press("id:graph-options")
	app.Press("id:graph-show-attachments")
	if !a.state.GraphAttachments {
		t.Fatal("choosing Show attachments did not enable attachments")
	}
}

func TestGraphUsesFixedDarkPalette(t *testing.T) {
	palette := graphDarkPalette()
	dark := locusui.DefaultGraphPalette(true)
	if palette.NodeFill != dark.NodeFill || palette.Label != dark.Label {
		t.Fatalf("palette = %+v, want dark defaults", *palette)
	}
	if palette.Background != core.Transparent {
		t.Fatalf("graph background = %+v, want transparent", palette.Background)
	}
	for count := 1; count <= 24; count++ {
		for index := 0; index < count; index++ {
			if hue := graphGroupHue(index, count); hue >= graphAttachmentHueStart && hue < graphAttachmentHueEnd {
				t.Fatalf("group hue %v for %d/%d is in the attachment yellow band", hue, index, count)
			}
		}
	}
	if fill, _ := graphGroupColor("guide", 0, 1, false); fill == graphAttachmentFill {
		t.Fatal("a group color matches the attachment yellow")
	}
}

func TestGraphToolbarTogglesPage(t *testing.T) {
	a := graphFixture()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		return core.View{
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Width: core.Pct(100), Gap: 4, Padding: core.All(8)},
			Children: a.toolbar(cx),
		}
	}, nsgotest.Size(252, 48))

	app.Find("id:toolbar-graph")
	app.Press("id:toolbar-graph")
	if !a.graphOpen {
		t.Fatal("toolbar entry did not open the graph")
	}
	app.Press("id:toolbar-graph")
	if a.graphOpen {
		t.Fatal("second activation did not close the graph")
	}

	app.Post(func() {
		a.model.Root = ""
		a.invalidate()
	})
	app.Settle()
	if !app.Find("id:toolbar-graph").Props.Disabled {
		t.Fatal("graph toolbar entry should be disabled without a library")
	}
}

func TestGraphDialogRendersAndOpensNotes(t *testing.T) {
	a := graphFixture()
	a.graphOpen = true
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		return core.View{
			Style:    ui.FillRest,
			Children: []core.Node{a.graphDialog(cx)},
		}
	}, nsgotest.Size(900, 700))

	view := app.Find("id:graph-view")
	if view.Frame.Size.Width < 880 || view.Frame.Size.Height < 680 {
		t.Fatalf("graph does not fill the window: %+v", view.Frame)
	}
	app.Find("id:graph-close")
	app.Post(func() { a.openGraphNote("guide/setup") })
	app.Settle()
	if a.graphOpen || a.model.Selected != "guide/setup" {
		t.Fatalf("opening a node: open=%v selected=%q", a.graphOpen, a.model.Selected)
	}
	app.Post(func() { a.openGraphNote("missing") })
	app.Settle()
	if a.graphOpen || a.model.Selected != "guide/setup" {
		t.Fatal("an unknown node should be ignored")
	}
}

func TestGraphCommandEntry(t *testing.T) {
	a := graphFixture()
	a.commandsOpen = true
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		return a.root(cx)
	}, nsgotest.Size(900, 700))
	if !hasText(app, "Relation graph") {
		t.Fatalf("command palette is missing the relation graph entry: %v", app.Texts())
	}
}
