package kumo

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SliderOptions configures Slider.
type SliderOptions struct {
	// Label names the slider, above it.
	Label string
	// Min and Max bound the value, 0 and 100 when both are 0.
	Min, Max float64
	// Step is the increment of the arrows and of dragging, 1 when 0.
	Step float64
	// Size is SizeBase (32 DIPs) or SizeSM (24 DIPs).
	Size Size
	// Format writes a value for the badge under the thumb and the bounds
	// below the track, "%g" when nil.
	Format func(v float64) string
	// HideBounds hides Min and Max below the track.
	HideBounds bool
	// Disabled disables the slider.
	Disabled bool
}

// Slider creates Kumo's slider setting *value: a recessed track whose
// filled part, a raised panel, ends in a grip the pointer drags, with the
// value in a badge under it while it is dragged or focused. The arrows,
// Home and End move it too. It returns the slider, whose signal follows user changes.
func Slider(value *ui.Signal[float64], opts ...SliderOptions) ui.Element {
	c := ui.Current()
	o := first(opts)
	k := tok()
	lo, hi := o.Min, o.Max
	if lo == 0 && hi == 0 {
		hi = 100
	}
	step := o.Step
	if step <= 0 {
		step = 1
	}
	format := o.Format
	if format == nil {
		format = func(v float64) string { return fmt.Sprintf("%g", v) }
	}
	h, outer, inner, font := float32(32), float32(8), float32(5), k.TextSM
	if o.Size == SizeSM || o.Size == SizeXS {
		h, outer, inner, font = 24, 6, 4, k.TextXS
	}
	const pad, thumb = 3, 16
	var s ui.Element
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(8), style.FontSize(font))
	col.Children(func() {
		if o.Label != "" {
			ui.Text(o.Label).Style(style.FontWeight(500), style.TextColor(k.TextDefault))
		}
		s = ui.SliderBase(value, lo, hi, ui.SliderOptions{Step: step}).Style(style.Width(style.Fill), style.Height(h), style.Padding(0, pad+thumb/2, 0, pad+thumb/2), style.Cursor(style.CursorGrab)).FocusRing(false)
		if o.Disabled {
			s.Disabled(true)
		}
		if o.Label != "" {
			s.Label(o.Label)
		}
		s.Value(func() string { return format(value.Get()) })
		rtl := ui.Untrack(func() bool { return c.Direction() == ui.RightToLeft })
		focusRing(s, k, outer)
		ui.Effect(func() { _ = value.Get(); s.Repaint() })
		recessed, line, overlay, grip, drop := k.Recessed, k.Line, k.Overlay, k.Contrast.Alpha(0.25), k.ShadowDrop
		s.Draw(func(p *ui.Painter, r ui.Rect) {
			frac := float32(0)
			if hi > lo {
				frac = float32((max(lo, min(value.Peek(), hi)) - lo) / (hi - lo))
			}

			p.Shadow(r, outer, 0, 0, 0, 1, line)
			p.Fill(r, recessed, outer)
			travel := r.W - 2*pad - thumb
			x := r.X + pad + travel*frac
			if rtl {
				x = r.X + pad + travel*(1-frac)
			}
			fill := ui.Rect{X: r.X + pad, Y: r.Y + pad, W: x + thumb - (r.X + pad), H: r.H - 2*pad}
			if rtl {
				fill = ui.Rect{X: x, Y: r.Y + pad, W: r.X + r.W - pad - x, H: r.H - 2*pad}
			}
			p.Shadow(fill, inner, 0, 1, 3, 0, drop)
			p.Shadow(fill, inner, 0, 0, 0, 1, line)
			p.Fill(fill, overlay, inner)
			t := ui.Rect{X: x, Y: r.Y + pad, W: thumb, H: r.H - 2*pad}

			gh := t.H / 2
			p.Fill(ui.Rect{X: t.X + t.W/2 - 1, Y: t.Y + (t.H-gh)/2, W: 2, H: gh}, grip, 1)
		})
		s.Tooltip(func() string { return format(value.Get()) })
		if !o.HideBounds {
			ui.Row().Style(style.Justify(style.SpaceBetween), style.TextColor(k.TextSubtle), style.FontFeatures("tnum")).Children(func() {
				ui.Text(format(lo))
				ui.Text(format(hi))
			})
		}
	})
	if o.Disabled {
		col.Style(ui.LiveOpacity(0.5))
	}
	return s
}
