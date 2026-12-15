package kumo

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MeterOptions configures Meter.
type MeterOptions struct {
	// Label names the meter, above its bar on the left.
	Label string
	// Max is the value of a full bar, 100 when 0.
	Max float64
	// HideValue hides the value above the bar on the right.
	HideValue bool
	// Value, when set, is shown in place of the percentage, as "4.2 GB of
	// 10 GB".
	Value string
	// Color fills the bar in place of the brand color, as Danger near a
	// limit.
	Color style.Color
}

// Meter shows value out of Max as a bar, as Kumo's Meter: a label and the
// value above an 8 DIP rounded track of the fill color, filled from the
// left in the brand color, easing to new values.
func Meter(value float64, opts ...MeterOptions) ui.Element {
	return meter(func() float64 { return value }, opts...)
}

// MeterValue is a Meter that follows changes to value.
func MeterValue(value *ui.Signal[float64], opts ...MeterOptions) ui.Element {
	return meter(value.Get, opts...)
}

func meter(read func() float64, opts ...MeterOptions) ui.Element {
	o, k := first(opts), tok()
	hi := o.Max
	if hi <= 0 {
		hi = 100
	}
	frac := func() float32 { return float32(max(0, min(read()/hi, 1))) }

	col := ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Role(ui.RoleMeter).Range(0, hi, read)
	if o.Label != "" {
		col.Label(o.Label)
	}
	shown := func() string {
		if o.Value != "" {
			return o.Value
		}
		return fmt.Sprintf("%.0f%%", float64(frac())*100)
	}
	col.Value(shown)
	fill := k.Brand
	if o.Color.A != 0 {
		fill = o.Color
	}
	w := ui.AnimateTo(frac, ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.EaseOut})
	col.Children(func() {
		if o.Label != "" || !o.HideValue {
			ui.Row().Style(style.Justify(style.SpaceBetween), style.Align(style.Center), style.Gap(16)).Children(func() {
				ui.Text(o.Label).Style(style.FontSize(k.TextXS), style.TextColor(k.TextSubtle))
				if !o.HideValue {
					ui.Text(shown).Style(style.FontSize(k.TextSM), style.FontWeight(500), style.TextColor(k.TextDefault), style.FontFeatures("tnum"))
				}
			})
		}
		track := ui.Box().Style(style.Width(style.Fill), style.Height(8), style.Radius(4), style.Background(k.Fill))
		ui.Effect(func() { _ = w.Get(); track.Repaint() })
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			if w := w.Peek(); w > 0 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*w), H: r.H}, fill, r.H/2)
			}
		})
	})
	return col
}
