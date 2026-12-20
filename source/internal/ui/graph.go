package ui

import (
	"math"
	"slices"

	"github.com/nsgo-dev/nsgo/base/camera"
	"github.com/nsgo-dev/nsgo/core"
	nsui "github.com/nsgo-dev/nsgo/ui"
)

// GraphNode describes one vertex in a GraphView.
type GraphNode struct {
	ID         string
	Label      string
	Group      string
	Openable   bool
	Color      core.Color
	LabelColor core.Color
	Radius     float64
}

// GraphEdgeStyle controls visual rendering of an edge in a GraphView.
type GraphEdgeStyle struct {
	Color   core.Color
	Opacity float32
	Width   float32
	Dashed  bool
}

// GraphEdge describes a directed or undirected relation between two node IDs.
type GraphEdge struct {
	Source string
	Target string
	Style  GraphEdgeStyle
}

// GraphData is the input projection rendered by GraphView.
type GraphData struct {
	Nodes []GraphNode
	Edges []GraphEdge
}

// GraphPalette defines default colors for GraphView elements.
type GraphPalette struct {
	Background    core.Color
	Edge          core.Color
	EdgeHighlight core.Color
	NodeFill      core.Color
	NodeStroke    core.Color
	Label         core.Color
	LabelDim      core.Color
}

// DefaultGraphPalette returns the default light or dark palette for GraphView.
// Background defaults to Transparent so a dimmed dialog backdrop shows through.
func DefaultGraphPalette(dark bool) GraphPalette {
	if dark {
		return GraphPalette{
			Background:    core.Transparent,
			Edge:          core.RGB(0xA1A1AA),
			EdgeHighlight: core.RGB(0xE4E4E7),
			NodeFill:      core.RGB(0x60A5FA),
			NodeStroke:    core.RGBA(0x000000, 0.45),
			Label:         core.RGB(0xF4F4F5),
			LabelDim:      core.RGBA(0xF4F4F5, 0.25),
		}
	}
	return GraphPalette{
		Background:    core.Transparent,
		Edge:          core.RGB(0x71717A),
		EdgeHighlight: core.RGB(0x18181B),
		NodeFill:      core.RGB(0x2563EB),
		NodeStroke:    core.RGBA(0xFFFFFF, 0.75),
		Label:         core.RGB(0x18181B),
		LabelDim:      core.RGBA(0x18181B, 0.28),
	}
}

// GraphGroupColorFunc computes fill and label colors for a node group.
type GraphGroupColorFunc func(group string, index, count int, dark bool) (fill, label core.Color)

const (
	graphPlaneWidth  = 1200.0
	graphPlaneHeight = 900.0
	graphPlaneMargin = 80.0
	graphMinHitR     = 14.0
)

type graphLayoutNode struct {
	node   GraphNode
	x, y   float64
	radius float64
	degree int
	fill   core.Color
	label  core.Color
}

type graphLayoutEdge struct {
	source int
	target int
	style  GraphEdgeStyle
}

// GraphState stores the camera, laid-out positions, and interaction state for GraphView.
type GraphState struct {
	cam         camera.State
	nodes       []graphLayoutNode
	edges       []graphLayoutEdge
	index       map[string]int
	neighbors   map[int]map[int]bool
	dataSig     string
	hovered     *core.Signal[string]
	nodeHovered string
	dragged     *core.Signal[string]
	rev         *core.Signal[int]
}

// NewGraphState creates a reactive GraphState scoped to cx.
func NewGraphState(cx *core.Scope) *GraphState {
	return &GraphState{
		hovered: core.NewSignal(cx, ""),
		dragged: core.NewSignal(cx, ""),
		rev:     core.NewSignal(cx, 0),
	}
}

func (s *GraphState) ensureSignals(cx *core.Scope) {
	if s.hovered == nil {
		s.hovered = core.NewSignal(cx, "")
	}
	if s.dragged == nil {
		s.dragged = core.NewSignal(cx, "")
	}
	if s.rev == nil {
		s.rev = core.NewSignal(cx, 0)
	}
}

// Camera returns the underlying camera.State for programmatic pan/zoom/fit.
func (s *GraphState) Camera() *camera.State {
	return &s.cam
}

// ResetCamera resets the camera to fit the whole graph plane.
func (s *GraphState) ResetCamera() {
	s.cam.Fit()
}

// HoveredID returns the ID of the currently hovered node, subscribing the caller.
func (s *GraphState) HoveredID() string {
	if s.hovered == nil {
		return ""
	}
	return s.hovered.Get()
}

// NodePosition returns the current content-plane coordinates of node id.
func (s *GraphState) NodePosition(id string) (x, y float64, ok bool) {
	if s.rev != nil {
		_ = s.rev.Get()
	}
	idx, exists := s.index[id]
	if !exists || idx < 0 || idx >= len(s.nodes) {
		return 0, 0, false
	}
	return s.nodes[idx].x, s.nodes[idx].y, true
}

// SetNodePosition moves node id to (x, y) on the graph plane and triggers a redraw.
func (s *GraphState) SetNodePosition(id string, x, y float64) {
	idx, ok := s.index[id]
	if !ok || idx < 0 || idx >= len(s.nodes) {
		return
	}
	s.nodes[idx].x = clampFloat64(x, graphPlaneMargin/2, graphPlaneWidth-graphPlaneMargin/2)
	s.nodes[idx].y = clampFloat64(y, graphPlaneMargin/2, graphPlaneHeight-graphPlaneMargin/2)
	if s.rev != nil {
		s.rev.Update(func(n int) int { return n + 1 })
	}
}

// HitTest returns the ID of the topmost node within hit radius of content-plane
// coordinates (x, y), or ("", false) when no node is hit.
func (s *GraphState) HitTest(x, y float64) (string, bool) {
	bestID := ""
	bestDistSq := math.MaxFloat64
	for i := len(s.nodes) - 1; i >= 0; i-- {
		n := s.nodes[i]
		r := math.Max(n.radius+4, graphMinHitR)
		dx := x - n.x
		dy := y - n.y
		d2 := dx*dx + dy*dy
		if d2 <= r*r && d2 < bestDistSq {
			bestDistSq = d2
			bestID = n.node.ID
		}
	}
	return bestID, bestID != ""
}

func (s *GraphState) syncLayout(data GraphData, pal GraphPalette, groupColor GraphGroupColorFunc, dark bool) {
	sig := graphDataSignature(data, pal, dark)
	if sig == s.dataSig && len(s.nodes) == len(data.Nodes) {
		return
	}
	prevPos := make(map[string][2]float64, len(s.nodes))
	for _, n := range s.nodes {
		prevPos[n.node.ID] = [2]float64{n.x, n.y}
	}

	// Collect unique sorted groups for deterministic sector assignment and colors.
	groupSet := map[string]struct{}{}
	for _, n := range data.Nodes {
		groupSet[n.Group] = struct{}{}
	}
	groups := make([]string, 0, len(groupSet))
	for g := range groupSet {
		groups = append(groups, g)
	}
	slices.Sort(groups)
	groupIdx := make(map[string]int, len(groups))
	for i, g := range groups {
		groupIdx[g] = i
	}

	nodes := make([]graphLayoutNode, len(data.Nodes))
	idxMap := make(map[string]int, len(data.Nodes))
	groupCounts := make(map[string]int, len(groups))
	for i, n := range data.Nodes {
		idxMap[n.ID] = i
		groupCounts[n.Group]++
	}

	// Build edges and compute degrees.
	edges := make([]graphLayoutEdge, 0, len(data.Edges))
	neighbors := make(map[int]map[int]bool, len(data.Nodes))
	degrees := make([]int, len(data.Nodes))
	for _, e := range data.Edges {
		si, sok := idxMap[e.Source]
		ti, tok := idxMap[e.Target]
		if !sok || !tok || si == ti {
			continue
		}
		edges = append(edges, graphLayoutEdge{source: si, target: ti, style: e.Style})
		degrees[si]++
		degrees[ti]++
		if neighbors[si] == nil {
			neighbors[si] = map[int]bool{}
		}
		if neighbors[ti] == nil {
			neighbors[ti] = map[int]bool{}
		}
		neighbors[si][ti] = true
		neighbors[ti][si] = true
	}

	cx := graphPlaneWidth / 2
	cy := graphPlaneHeight / 2
	baseOrbit := math.Min(graphPlaneWidth, graphPlaneHeight) * 0.26
	groupSeen := make(map[string]int, len(groups))
	groupCount := max(1, len(groups))

	for i, n := range data.Nodes {
		gi := groupIdx[n.Group]
		fill, labelCol := defaultGroupColors(n.Group, gi, groupCount, dark)
		if groupColor != nil {
			fill, labelCol = groupColor(n.Group, gi, groupCount, dark)
		}
		if fill == 0 {
			fill = pal.NodeFill
		}
		if labelCol == 0 {
			labelCol = pal.Label
		}
		if n.Color != 0 {
			fill = n.Color
		}
		if n.LabelColor != 0 {
			labelCol = n.LabelColor
		}
		rad := n.Radius
		if rad <= 0 {
			if !n.Openable {
				rad = 4.5
			} else {
				rad = clampFloat64(5.5+math.Sqrt(float64(degrees[i]))*1.6, 5.5, 11.5)
			}
		}

		var x, y float64
		if prev, ok := prevPos[n.ID]; ok {
			x, y = prev[0], prev[1]
		} else {
			localIdx := groupSeen[n.Group]
			groupSeen[n.Group]++
			// Place each group in its own angular sector using a deterministic golden-angle spiral.
			sectorAngle := (2 * math.Pi * float64(gi)) / float64(groupCount)
			sectorCX := cx
			sectorCY := cy
			if groupCount > 1 {
				sectorCX += math.Cos(sectorAngle) * baseOrbit
				sectorCY += math.Sin(sectorAngle) * baseOrbit
			}
			const goldenAngle = 2.399963229728653
			r := 26.0 * math.Sqrt(float64(localIdx+1))
			a := sectorAngle + float64(localIdx)*goldenAngle
			x = clampFloat64(sectorCX+math.Cos(a)*r, graphPlaneMargin, graphPlaneWidth-graphPlaneMargin)
			y = clampFloat64(sectorCY+math.Sin(a)*r, graphPlaneMargin, graphPlaneHeight-graphPlaneMargin)
		}

		nodes[i] = graphLayoutNode{
			node:   n,
			x:      x,
			y:      y,
			radius: rad,
			degree: degrees[i],
			fill:   fill,
			label:  labelCol,
		}
	}

	// Deterministic force-directed relaxation when nodes are added or edges change.
	if len(nodes) > 1 {
		relaxGraph(nodes, edges)
	} else if len(nodes) == 1 {
		nodes[0].x = cx
		nodes[0].y = cy
	}

	s.nodes = nodes
	s.edges = edges
	s.index = idxMap
	s.neighbors = neighbors
	s.dataSig = sig
}

func relaxGraph(nodes []graphLayoutNode, edges []graphLayoutEdge) {
	n := len(nodes)
	iters := 110
	if n > 200 {
		iters = 55
	}
	area := (graphPlaneWidth - 2*graphPlaneMargin) * (graphPlaneHeight - 2*graphPlaneMargin)
	k := math.Sqrt(area / float64(max(1, n)))
	k = clampFloat64(k, 45, 150)

	dispX := make([]float64, n)
	dispY := make([]float64, n)
	cx := graphPlaneWidth / 2
	cy := graphPlaneHeight / 2
	temp := k * 0.65

	for step := 0; step < iters; step++ {
		for i := range dispX {
			dispX[i], dispY[i] = 0, 0
		}
		// Pairwise Coulomb repulsion.
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				dx := nodes[i].x - nodes[j].x
				dy := nodes[i].y - nodes[j].y
				distSq := dx*dx + dy*dy
				if distSq < 0.01 {
					dx = 0.1 * float64((i%3)-1)
					dy = 0.1 * float64((j%3)-1)
					if dx == 0 && dy == 0 {
						dx = 0.1
					}
					distSq = dx*dx + dy*dy
				}
				dist := math.Sqrt(distSq)
				force := (k * k) / dist
				fx := (dx / dist) * force
				fy := (dy / dist) * force
				dispX[i] += fx
				dispY[i] += fy
				dispX[j] -= fx
				dispY[j] -= fy
			}
		}
		// Spring attraction along edges.
		for _, e := range edges {
			dx := nodes[e.source].x - nodes[e.target].x
			dy := nodes[e.source].y - nodes[e.target].y
			dist := math.Hypot(dx, dy)
			if dist < 0.01 {
				continue
			}
			weight := 1.0
			if e.style.Opacity > 0 && e.style.Opacity < 0.2 {
				weight = 0.75
			}
			force := ((dist * dist) / k) * weight
			fx := (dx / dist) * force
			fy := (dy / dist) * force
			dispX[e.source] -= fx
			dispY[e.source] -= fy
			dispX[e.target] += fx
			dispY[e.target] += fy
		}
		// Gentle gravity toward the plane center to keep disconnected components together.
		for i := 0; i < n; i++ {
			dispX[i] += (cx - nodes[i].x) * 0.06
			dispY[i] += (cy - nodes[i].y) * 0.06

			mag := math.Hypot(dispX[i], dispY[i])
			if mag > 0 {
				stepLen := math.Min(mag, temp)
				nodes[i].x = clampFloat64(nodes[i].x+(dispX[i]/mag)*stepLen, graphPlaneMargin, graphPlaneWidth-graphPlaneMargin)
				nodes[i].y = clampFloat64(nodes[i].y+(dispY[i]/mag)*stepLen, graphPlaneMargin, graphPlaneHeight-graphPlaneMargin)
			}
		}
		temp *= 0.96
	}
}

func graphDataSignature(data GraphData, pal GraphPalette, dark bool) string {
	// Lightweight deterministic structural key for nodes, groups, colors, and edges.
	b := make([]byte, 0, len(data.Nodes)*24+len(data.Edges)*24+16)
	if dark {
		b = append(b, 'D')
	} else {
		b = append(b, 'L')
	}
	b = appendUint32(b, uint32(pal.NodeFill))
	b = appendUint32(b, uint32(len(data.Nodes)))
	for _, n := range data.Nodes {
		b = append(b, n.ID...)
		b = append(b, 0)
		b = append(b, n.Label...)
		b = append(b, 0)
		b = append(b, n.Group...)
		b = append(b, 0)
		if n.Openable {
			b = append(b, '1')
		} else {
			b = append(b, '0')
		}
		b = appendUint32(b, uint32(n.Color))
		b = appendUint32(b, uint32(n.LabelColor))
	}
	b = appendUint32(b, uint32(len(data.Edges)))
	for _, e := range data.Edges {
		b = append(b, e.Source...)
		b = append(b, '>')
		b = append(b, e.Target...)
		b = append(b, 0)
		b = appendUint32(b, math.Float32bits(e.Style.Opacity))
	}
	return string(b)
}

func appendUint32(b []byte, v uint32) []byte {
	return append(b, byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
}

func defaultGroupColors(_ string, index, count int, dark bool) (core.Color, core.Color) {
	hue := math.Mod(210+float64(index)*360/float64(max(1, count)), 360)
	if dark {
		return hslColor(hue, 65, 58), hslColor(hue, 32, 86)
	}
	return hslColor(hue, 62, 46), hslColor(hue, 30, 22)
}

func hslColor(hue, sat, light float64) core.Color {
	h := math.Mod(math.Mod(hue, 360)+360, 360) / 60
	s := clampFloat64(sat/100, 0, 1)
	l := clampFloat64(light/100, 0, 1)
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h, 2)-1))
	var r, g, b float64
	switch {
	case h < 1:
		r, g = c, x
	case h < 2:
		r, g = x, c
	case h < 3:
		g, b = c, x
	case h < 4:
		g, b = x, c
	case h < 5:
		r, b = x, c
	default:
		r, b = c, x
	}
	m := l - c/2
	ch := func(v float64) uint8 { return uint8(math.Round(clampFloat64(v+m, 0, 1) * 255)) }
	return core.RGB(uint32(ch(r))<<16 | uint32(ch(g))<<8 | uint32(ch(b)))
}

func childTestID(parent, suffix string) string {
	if parent == "" {
		return ""
	}
	return parent + "-" + suffix
}

// GraphView renders an interactive force-directed relation graph built on
// core.Canvas and base/camera. It supports pan, wheel/pinch zoom, node
// dragging, hover highlighting, double-click open, and an empty state.
type GraphView struct {
	State      *GraphState
	Data       func() GraphData
	OnOpen     func(id string)
	Palette    *GraphPalette
	GroupColor GraphGroupColorFunc
	Empty      core.Node
	Label      string
	Style      core.Style
	TestID     string
}

// Render implements core.Node.
func (g GraphView) Render(cx *core.Scope) core.Node {
	state := g.State
	if state == nil {
		state = NewGraphState(cx)
	} else {
		state.ensureSignals(cx)
	}
	readData := func() GraphData {
		if g.Data == nil {
			return GraphData{}
		}
		return g.Data()
	}
	resolvePalette := func() (GraphPalette, bool) {
		dark := cx.Dark()
		if g.Palette != nil {
			return *g.Palette, true
		}
		return DefaultGraphPalette(dark), dark
	}
	syncNow := func() GraphData {
		data := readData()
		pal, dark := resolvePalette()
		state.syncLayout(data, pal, g.GroupColor, dark)
		return data
	}

	label := g.Label
	if label == "" {
		label = "Relation graph"
	}

	graphContent := func(cx *core.Scope) core.Node {
		nodeLayer := core.View{
			PointerEvents: core.PointerEventsBoxNone,
			Style: core.Style{
				Position: core.Absolute,
				Left:     core.Pt(0),
				Top:      core.Pt(0),
				Width:    core.Pt(graphPlaneWidth),
				Height:   core.Pt(graphPlaneHeight),
			},
			Children: []core.Node{
				core.Each(
					func() []GraphNode {
						return syncNow().Nodes
					},
					func(n GraphNode) string { return n.ID },
					func(cx *core.Scope, item func() GraphNode, _ func() int) core.Node {
						var dragOriginX, dragOriginY float64
						return core.View{
							NoFocus:   true,
							Role:      core.RoleButton,
							LabelFunc: func() string { return item().Label },
							TestID:    childTestID(g.TestID, "node-"+item().ID),
							StyleFunc: func() core.Style {
								n := item()
								x, y, _ := state.NodePosition(n.ID)
								rad := n.Radius
								if idx, ok := state.index[n.ID]; ok && idx < len(state.nodes) {
									rad = state.nodes[idx].radius
								}
								hitR := math.Max(rad+5, graphMinHitR)
								return core.Style{
									Position:     core.Absolute,
									Left:         core.Pt(core.Points(x - hitR)),
									Top:          core.Pt(core.Points(y - hitR)),
									Width:        core.Pt(core.Points(hitR * 2)),
									Height:       core.Pt(core.Points(hitR * 2)),
									CornerRadius: core.Points(hitR),
									Cursor:       core.CursorPointer,
								}
							},
							OnMouseEnter: func(core.MouseEvent) {
								id := item().ID
								state.nodeHovered = id
								state.hovered.Set(id)
							},
							OnMouseLeave: func(core.MouseEvent) {
								id := item().ID
								if state.nodeHovered == id {
									state.nodeHovered = ""
								}
								if state.hovered.GetUntracked() == id {
									state.hovered.Set("")
								}
							},
							OnPan: func(e core.PanEvent) {
								id := item().ID
								applyMove := func() {
									zoom := state.cam.Zoom()
									if zoom <= 0 {
										zoom = 1
									}
									state.SetNodePosition(
										id,
										dragOriginX+float64(e.Translation.X)/zoom,
										dragOriginY+float64(e.Translation.Y)/zoom,
									)
								}
								switch e.Phase {
								case core.GestureBegan:
									dragOriginX, dragOriginY, _ = state.NodePosition(id)
									state.dragged.Set(id)
									state.hovered.Set(id)
								case core.GestureChanged:
									applyMove()
								case core.GestureEnded:
									applyMove()
									if state.dragged.GetUntracked() == id {
										state.dragged.Set("")
									}
								case core.GestureCancelled:
									state.SetNodePosition(id, dragOriginX, dragOriginY)
									if state.dragged.GetUntracked() == id {
										state.dragged.Set("")
									}
								}
							},
							OnPress: func(e core.PressEvent) {
								n := item()
								if e.Clicks >= 2 && n.Openable && g.OnOpen != nil {
									g.OnOpen(n.ID)
								}
							},
						}
					},
				),
			},
		}

		canvas := core.Canvas{
			TestID: childTestID(g.TestID, "canvas"),
			Label:  label,
			Style: core.Style{
				Width:         core.Pt(graphPlaneWidth),
				Height:        core.Pt(graphPlaneHeight),
				PointerEvents: core.PointerEventsNone,
			},
			Draw: func(d *core.Drawing, _ core.Size) {
				_ = syncNow()
				_ = state.rev.Get()
				pal, _ := resolvePalette()
				hoveredID := state.hovered.Get()
				draggedID := state.dragged.Get()
				activeID := hoveredID
				if draggedID != "" {
					activeID = draggedID
				}
				activeIdx, hasActive := state.index[activeID]

				if pal.Background != 0 && pal.Background != core.Transparent {
					d.SetFillColor(pal.Background)
					d.FillRect(0, 0, graphPlaneWidth, graphPlaneHeight)
				}

				// Draw edges.
				d.SetLineCap(core.CapRound)
				for _, e := range state.edges {
					a := state.nodes[e.source]
					b := state.nodes[e.target]
					connected := hasActive && (e.source == activeIdx || e.target == activeIdx)
					edgeColor := e.style.Color
					if edgeColor == 0 {
						edgeColor = pal.Edge
					}
					opacity := e.style.Opacity
					if opacity <= 0 {
						opacity = 0.42
					}
					width := e.style.Width
					if width <= 0 {
						width = 1.2
					}
					if hasActive {
						if connected {
							edgeColor = pal.EdgeHighlight
							opacity = maxFloat32(opacity, 0.85)
							width = maxFloat32(width, 1.8)
						} else {
							opacity *= 0.22
						}
					}
					d.Save()
					d.SetStrokeColor(nsui.Alpha(edgeColor, opacity))
					d.SetLineWidth(width)
					if e.style.Dashed {
						d.SetLineDash(4, 4)
					}
					d.BeginPath()
					d.MoveTo(float32(a.x), float32(a.y))
					d.LineTo(float32(b.x), float32(b.y))
					d.Stroke()
					d.Restore()
				}

				// Draw nodes and labels.
				d.SetTextAlign(core.TextAlignCenter)
				d.SetTextBaseline(core.BaselineTop)
				labelFont := core.Font{Size: 11, Weight: core.FontWeightMedium}

				for i, n := range state.nodes {
					isFocus := hasActive && i == activeIdx
					isNeighbor := hasActive && state.neighbors[activeIdx][i]
					dimmed := hasActive && !isFocus && !isNeighbor

					fill := n.fill
					lblCol := n.label
					if dimmed {
						fill = nsui.Alpha(fill, 0.24)
						lblCol = pal.LabelDim
					}

					if isFocus {
						d.SetFillColor(nsui.Alpha(n.fill, 0.28))
						d.BeginPath()
						d.Arc(float32(n.x), float32(n.y), float32(n.radius+5), 0, float32(2*math.Pi), false)
						d.Fill()
					}

					d.SetFillColor(fill)
					d.BeginPath()
					d.Arc(float32(n.x), float32(n.y), float32(n.radius), 0, float32(2*math.Pi), false)
					d.Fill()

					if pal.NodeStroke != 0 {
						stroke := pal.NodeStroke
						if isFocus {
							stroke = pal.EdgeHighlight
						}
						d.SetStrokeColor(stroke)
						d.SetLineWidth(1.25)
						d.Stroke()
					}

					if n.node.Label != "" {
						d.SetFillColor(lblCol)
						d.FillText(n.node.Label, float32(n.x), float32(n.y+n.radius+5), labelFont)
					}
				}
			},
		}

		return core.View{
			PointerEvents: core.PointerEventsBoxNone,
			Style: core.Style{
				Width:    core.Pt(graphPlaneWidth),
				Height:   core.Pt(graphPlaneHeight),
				Position: core.Relative,
			},
			Children: []core.Node{canvas, nodeLayer},
		}
	}

	emptyView := g.Empty
	if emptyView == nil {
		emptyView = core.View{
			TestID: childTestID(g.TestID, "empty"),
			Children: []core.Node{
				nsui.Text("No notes to show.", 13, nsui.Regular, nsui.ColorsOf(cx).Muted),
			},
		}
	}

	return core.Show{
		When: func() bool {
			return len(readData().Nodes) == 0
		},
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: g.TestID,
				Style: core.Style{
					FlexGrow:       1,
					FlexShrink:     core.Shrink(1),
					MinWidth:       core.Pt(0),
					MinHeight:      core.Pt(0),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
				}.Merge(g.Style),
				Children: []core.Node{emptyView},
			}
		},
		Else: func(cx *core.Scope) core.Node {
			return camera.View{
				State:   &state.cam,
				Label:   label,
				TestID:  g.TestID,
				MinZoom: 0.2,
				MaxZoom: 4.0,
				Style:   g.Style,
				Content: graphContent(cx),
				OnHover: func(at core.Point, over bool) {
					if state.nodeHovered != "" {
						return
					}
					if !over {
						if state.dragged.GetUntracked() == "" {
							state.hovered.Set("")
						}
						return
					}
					if id, ok := state.HitTest(float64(at.X), float64(at.Y)); ok {
						state.hovered.Set(id)
					} else if state.dragged.GetUntracked() == "" {
						state.hovered.Set("")
					}
				},
				OnPress: func(at core.Point, e core.PressEvent) bool {
					id, ok := state.HitTest(float64(at.X), float64(at.Y))
					if !ok {
						return false
					}
					if e.Clicks >= 2 && g.OnOpen != nil {
						if idx, exists := state.index[id]; exists && state.nodes[idx].node.Openable {
							g.OnOpen(id)
						}
					}
					return true
				},
			}
		},
	}
}

func clampFloat64(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxFloat32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
