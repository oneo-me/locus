package ui_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-dev/locus/internal/ui"
)

func TestMain(m *testing.M) {
	nsgotest.Main(m)
}

func TestGraphViewLayoutHitTestZoomAndOpen(t *testing.T) {
	var state *ui.GraphState
	var dataSig *core.Signal[ui.GraphData]
	var opened []string

	sample := ui.GraphData{
		Nodes: []ui.GraphNode{
			{ID: "alpha", Label: "Alpha", Group: "core", Openable: true},
			{ID: "beta", Label: "Beta", Group: "core", Openable: true},
			{ID: "alpha/assets/doc.pdf", Label: "doc.pdf", Group: "assets", Openable: false, Color: core.RGB(0xF0C23C)},
		},
		Edges: []ui.GraphEdge{
			{Source: "alpha", Target: "beta"},
			{Source: "alpha", Target: "alpha/assets/doc.pdf", Style: ui.GraphEdgeStyle{Opacity: 0.35}},
		},
	}

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = ui.NewGraphState(cx)
		dataSig = core.NewSignalFunc(cx, sample, nil)
		darkPal := ui.DefaultGraphPalette(true)
		return ui.GraphView{
			State:   state,
			Data:    dataSig.Get,
			Palette: &darkPal,
			OnOpen:  func(id string) { opened = append(opened, id) },
			TestID:  "graph",
		}
	}, nsgotest.Size(900, 700))

	// Canvas mounted and drew operations.
	canvasView := app.Find("id:graph-canvas")
	if canvasView.Drawing == nil || len(canvasView.Drawing.Ops) == 0 {
		t.Fatalf("expected non-empty canvas drawing ops for graph")
	}

	// Deterministic node positions and HitTest work accurately.
	ax, ay, ok := state.NodePosition("alpha")
	if !ok {
		t.Fatalf("alpha position missing")
	}
	hitID, hit := state.HitTest(ax, ay)
	if !hit || hitID != "alpha" {
		t.Fatalf("HitTest(%v, %v) = (%q, %v), want (alpha, true)", ax, ay, hitID, hit)
	}

	// Moving a node updates its position and HitTest follows it.
	state.SetNodePosition("alpha", ax+40, ay+25)
	nx, ny, _ := state.NodePosition("alpha")
	if nx != ax+40 || ny != ay+25 {
		t.Fatalf("SetNodePosition = (%v, %v), want (%v, %v)", nx, ny, ax+40, ay+25)
	}
	if id, ok := state.HitTest(nx, ny); !ok || id != "alpha" {
		t.Fatalf("HitTest after move = (%q, %v), want (alpha, true)", id, ok)
	}

	// Panning a node drags its position without crashing or losing the gesture.
	beforeDragX, beforeDragY, _ := state.NodePosition("alpha")
	app.Pan("id:graph-node-alpha", core.Point{X: 15, Y: 10}, core.Point{X: 30, Y: 20})
	afterDragX, afterDragY, _ := state.NodePosition("alpha")
	if afterDragX == beforeDragX && afterDragY == beforeDragY {
		t.Fatalf("expected node pan to move alpha: before=(%v,%v) after=(%v,%v)", beforeDragX, beforeDragY, afterDragX, afterDragY)
	}

	// Panning the background plane moves the camera.
	camXBefore, camYBefore, _ := state.Camera().Camera()
	app.Pan("id:graph-pointer", core.Point{X: 50, Y: -30})
	camXAfter, camYAfter, _ := state.Camera().Camera()
	if camXAfter == camXBefore && camYAfter == camYBefore {
		t.Fatalf("expected camera pan to move camera: before=(%v,%v) after=(%v,%v)", camXBefore, camYBefore, camXAfter, camYAfter)
	}

	// Wheel zoom changes camera zoom.
	zoomBefore := state.Camera().Zoom()
	app.Wheel("id:graph-pointer", core.Point{Y: 120}, core.Modifiers{})
	zoomAfter := state.Camera().Zoom()
	if zoomAfter <= zoomBefore {
		t.Fatalf("expected wheel zoom to increase zoom: before=%v after=%v", zoomBefore, zoomAfter)
	}

	// ResetCamera restores fit.
	app.Post(func() { state.ResetCamera() })
	app.Settle()

	// Hovering a node updates HoveredID.
	app.Hover("id:graph-node-beta")
	if got := state.HoveredID(); got != "beta" {
		t.Fatalf("HoveredID = %q, want beta", got)
	}

	// Double-clicking an openable node fires OnOpen.
	app.DoublePress("id:graph-node-beta")
	if len(opened) != 1 || opened[0] != "beta" {
		t.Fatalf("opened = %v, want [beta]", opened)
	}

	// Double-clicking a non-openable attachment node does not open it.
	app.DoublePress("id:graph-node-alpha/assets/doc.pdf")
	if len(opened) != 1 {
		t.Fatalf("non-openable node should not trigger OnOpen, opened=%v", opened)
	}

	// Empty graph renders empty state.
	app.Post(func() {
		dataSig.Set(ui.GraphData{})
	})
	app.Settle()
	app.Find("id:graph-empty")
}
