package kumo

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SkeletonLineOptions configures a loading placeholder.
type SkeletonLineOptions struct {
	// WidthPercent selects a stable width in percent, 68 when zero.
	WidthPercent float32
	// BlockHeight optionally centers the 8 DIP placeholder in a taller row.
	BlockHeight float32
	Duration    time.Duration
	// Sketch adds the wireframe outline and construction strokes.
	Sketch bool
}

// SkeletonLine draws a Kumo-style loading placeholder. For a readable loading
// message, label the surrounding content rather than individual skeletons.
func SkeletonLine(opts ...SkeletonLineOptions) ui.Element {
	o, k := first(opts), tok()
	w := o.WidthPercent
	if w <= 0 {
		w = 68
	}
	duration := o.Duration
	if duration <= 0 {
		duration = 1500 * time.Millisecond
	}
	root := ui.Column().Style(style.Width(style.Fill), style.Justify(style.Center))
	if o.BlockHeight > 0 {
		root.Style(style.Height(o.BlockHeight))
	}
	c := ui.Current()
	root.Children(func() {
		mount := func(moving bool) {
			el := ui.Box().Style(style.Width(style.Percent(min(100, w))), style.Height(8), style.Radius(4)).PassThrough(true)
			var phase *ui.Animated
			if moving {
				phase = ui.Loop(duration, ui.Linear)
				ui.Effect(func() { _ = phase.Get(); el.Repaint() })
			}
			el.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, k.Recessed, 4)
				if phase != nil {
					band := r.W * .55
					p.Clip(r, 4, func() {
						p.FillGradient(ui.Rect{X: r.X - band + (r.W+band)*phase.Peek(), Y: r.Y, W: band, H: r.H}, ui.LinearGradient{
							Angle: 90, Stops: []ui.GradientStop{{At: 0, Color: style.Transparent}, {At: .5, Color: k.Contrast.Alpha(.08)}, {At: 1, Color: style.Transparent}},
						}, 0)
					})
				}
				if o.Sketch {
					for _, y := range []float32{r.Y, r.Y + r.H - 1} {
						p.Fill(ui.Rect{X: r.X - 4, Y: y, W: r.W + 8, H: 1}, k.Fill, 0)
					}
					for _, x := range []float32{r.X, r.X + r.W - 1} {
						p.Fill(ui.Rect{X: x, Y: r.Y - 4, W: 1, H: r.H + 8}, k.Fill, 0)
					}
					p.Border(r, k.Interact, 1, 4)
				}
			})
		}
		ui.DynamicOn(func() bool { return !c.Preferences().ReduceMotion }, mount)
	})
	return root
}
