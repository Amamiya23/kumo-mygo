package kumo

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwitchOptions configures Switch.
type SwitchOptions struct {
	// Size is SizeSM, SizeBase or SizeLG (SizeXS is SizeSM).
	Size Size
	// Neutral draws the monochrome variant, for subtle toggles.
	Neutral bool
	// Disabled disables the switch.
	Disabled bool
	// LabelFirst puts the label before the switch.
	LabelFirst bool
}

// Switch creates a switch turning *on on and off, with a label, as Kumo's
// Switch: a squircle track whose square knob slides across, in blue when
// on. The label is the accessible name; a click on it toggles the switch
// too. The signal follows user changes.
func Switch(on *ui.Signal[bool], label string, opts ...SwitchOptions) ui.Element {
	o := first(opts)
	k := tok()
	// Track height and width: Kumo's h-4 w-8, h-4.5 w-9 and h-5 w-10.
	h, w := float32(18), float32(36)
	switch o.Size {
	case SizeXS, SizeSM:
		h, w = 16, 32
	case SizeLG:
		h, w = 20, 40
	}
	row := ui.SwitchBase(on).Style(style.Gap(8), style.Align(style.Center), style.Cursor(style.CursorPointer)).FocusRing(false)
	if o.Disabled {
		row.Disabled(true)
	}
	if label != "" {
		row.Label(label)
	}
	if o.LabelFirst {
		row.Style(style.Reverse(true)).Style(style.Justify(style.End))
	}
	focusRing(row, k, 5)
	pos := ui.AnimateTo(func() float32 { return boolToFloat(on.Get()) }, ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut})
	row.Children(func() {
		trackOn, ringOn, thumbOn := k.SwitchOn, k.SwitchOnRing, k.SwitchThumbOn
		trackOff, ringOff, thumbOff := k.SwitchOff, k.SwitchOffRing, k.SwitchThumbOff
		if o.Neutral {
			if k.Dark {
				trackOn, ringOn, thumbOn = k.Base, style.Oklch(0.371, 0, 0), style.Oklch(0.708, 0, 0)
				trackOff, ringOff, thumbOff = k.Base, k.Hairline, style.Oklch(0.24, 0, 0)
			} else {
				trackOn, ringOn, thumbOn = style.Oklch(0.556, 0, 0), style.Oklch(0.439, 0, 0), k.Base
				trackOff, ringOff, thumbOff = style.Oklch(0.935, 0, 0), k.Hairline, k.Base
			}
		}
		track := ui.Box().Style(style.Width(w), style.Height(h), style.Radius(5), style.NoShrink(true),
			style.Background(func() style.Color { return trackOff.Mix(trackOn, pos.Get()) }),
			style.Shadow(func() style.BoxShadow { return style.BoxShadow{Spread: 1, Color: ringOff.Mix(ringOn, pos.Get())} })).PassThrough(true)
		ui.Effect(func() { _ = pos.Get(); track.Repaint() })
		edge, drop := k.ShadowEdge, k.ShadowDrop
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			amt := pos.Peek()
			x := r.X + (r.W-r.H)*amt
			knob := ui.Rect{X: x, Y: r.Y, W: r.H, H: r.H}
			p.Shadow(knob, 5, 0, 1, 2, 0, drop)
			p.Shadow(knob, 5, 0, 0, 1, 0.5, edge)
			p.Fill(knob, thumbOff.Mix(thumbOn, amt), 5)
		})
		if label != "" {
			ui.Text(label).Style(style.FontSize(k.TextBase), style.FontWeight(500), style.TextColor(k.TextDefault))
		}
	})
	return dimmed(row)
}

func boolToFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
