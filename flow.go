package kumo

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlowNode is one step, or a fork into parallel lists of steps. Parallel,
// when nonempty, replaces the node. Render replaces the default label;
// custom controls are responsible for honoring Disabled themselves.
type FlowNode struct {
	Label    string
	Disabled bool
	OnClick  func()
	Render   func()
	Parallel [][]FlowNode
}

// FlowOptions uses uniform node boxes, 128 × 40 DIPs by default. The flow
// scrolls when it exceeds its viewport. Style its height to bound tall trees.
type FlowOptions struct {
	Vertical              bool
	NodeWidth, NodeHeight float32
	Gap, BranchGap        float32
	AlignStart            bool
}

// Lay out in logical coordinates. A list advances along the main axis and
// parallel lists advance across it. Transpose only when placing and painting.
type flowBox struct {
	node          FlowNode
	along, across float32
}
type flowEdge struct{ from, to *flowBox }
type flowGroup struct {
	length, breadth    float32
	boxes, entry, exit []*flowBox
	edges              []flowEdge
}

func (g *flowGroup) appendGroup(child flowGroup, along, across float32) {
	for _, b := range child.boxes {
		b.along += along
		b.across += across
	}
	g.boxes = append(g.boxes, child.boxes...)
	g.edges = append(g.edges, child.edges...)
}
func (o FlowOptions) axes(x, y float32) (float32, float32) {
	if o.Vertical {
		return y, x
	}
	return x, y
}
func (o FlowOptions) step(n FlowNode) flowGroup {
	if len(n.Parallel) == 0 {
		b := &flowBox{node: n}
		l, w := o.axes(o.NodeWidth, o.NodeHeight)
		return flowGroup{length: l, breadth: w, boxes: []*flowBox{b}, entry: []*flowBox{b}, exit: []*flowBox{b}}
	}
	var g flowGroup
	for _, branch := range n.Parallel {
		child := o.layout(branch)
		if len(child.boxes) == 0 {
			continue
		}
		if len(g.boxes) > 0 {
			g.breadth += o.BranchGap
		}
		g.appendGroup(child, 0, g.breadth)
		g.length = max(g.length, child.length)
		g.breadth += child.breadth
		g.entry = append(g.entry, child.entry...)
		g.exit = append(g.exit, child.exit...)
	}
	return g
}
func (o FlowOptions) layout(nodes []FlowNode) flowGroup {
	var g flowGroup
	children := make([]flowGroup, len(nodes))
	for i, n := range nodes {
		children[i] = o.step(n)
		g.breadth = max(g.breadth, children[i].breadth)
	}
	prevParallel := false
	for i, child := range children {
		if len(child.boxes) == 0 {
			continue
		}
		parallel := len(nodes[i].Parallel) > 0
		if len(g.boxes) == 0 {
			g.entry = child.entry
		} else {
			g.length += o.Gap
			// As in Kumo, consecutive parallel groups have no implicit cross-links.
			if !(prevParallel && parallel) {
				for _, from := range g.exit {
					for _, to := range child.entry {
						g.edges = append(g.edges, flowEdge{from, to})
					}
				}
			}
		}
		offset := (g.breadth - child.breadth) / 2
		if o.AlignStart {
			offset = 0
		}
		g.appendGroup(child, g.length, offset)
		g.length += child.length
		g.exit = child.exit
		prevParallel = parallel
	}
	return g
}

// Flow renders a workflow from left to right (or top to bottom) with
// fork/join connectors. Nested branches may themselves contain forks.
func Flow(nodes []FlowNode, opts ...FlowOptions) ui.Element {
	o, k := first(opts), tok()
	if o.NodeWidth <= 0 {
		o.NodeWidth = 128
	}
	if o.NodeHeight <= 0 {
		o.NodeHeight = 40
	}
	if o.Gap <= 0 {
		o.Gap = 36
	}
	if o.BranchGap <= 0 {
		o.BranchGap = 16
	}
	g := o.layout(nodes)
	w, h := o.axes(g.length, g.breadth)
	root := ui.Box().Style(style.Width(style.Fill), style.Height(h+12), style.Overflow(style.ScrollBoth))
	root.Children(func() {
		canvas := ui.Box().Style(style.Width(w+12), style.Height(h+12), style.Shrink(0))
		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			length, breadth := o.axes(o.NodeWidth, o.NodeHeight)
			for _, e := range g.edges {
				c := k.Focus
				if e.from.node.Disabled || e.to.node.Disabled {
					c = k.Line
				}
				a, b := e.from.along+length, e.to.along
				u, v := e.from.across+breadth/2, e.to.across+breadth/2
				// Route joins next to the receiver, clear of longer sibling branches.
				bend := b - o.Gap/2
				line := func(x0, y0, x1, y1 float32) {
					x0, y0 = o.axes(x0, y0)
					x1, y1 = o.axes(x1, y1)
					p.Line(r.X+6+x0, r.Y+6+y0, r.X+6+x1, r.Y+6+y1, 1.5, c)
				}
				if u == v {
					line(a, u, b, v)
				} else {
					line(a, u, bend, u)
					line(bend, u, bend, v)
					line(bend, v, b, v)
				}
				arrow := min(float32(4), o.Gap/4)
				line(b-arrow, v-arrow, b, v)
				line(b-arrow, v+arrow, b, v)
			}
		})
		canvas.Children(func() {
			for _, b := range g.boxes {
				x, y := o.axes(b.along, b.across)
				node := b.node
				var box ui.Element
				if node.Render == nil && node.OnClick != nil {
					box = Button(node.Label, ButtonOptions{Disabled: node.Disabled}).OnClick(node.OnClick)
				} else {
					box = ui.Box().Style(style.Align(style.Center), style.Justify(style.Center))
					if node.Render != nil {
						box.Children(node.Render)
					} else {
						c := k.TextDefault
						if node.Disabled {
							c = k.TextInactive
						}
						box.Style(style.Background(k.Base), style.BorderColor(k.Line), style.BorderWidth(1), style.Radius(8), style.Padding(0, 6))
						box.Children(func() {
							ui.Text(node.Label).Style(style.SingleLine(true), style.FontSize(k.TextSM), style.TextColor(c))
						})
					}
				}
				box.Style(style.Position(style.Absolute), style.Left(6+x), style.Top(6+y), style.Width(o.NodeWidth), style.Height(o.NodeHeight))
			}
		})
	})
	return root
}
