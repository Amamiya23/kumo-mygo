package kumo

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"time"
)

// TabsVariant is the look of a tab list.
type TabsVariant int

const (
	// TabsSegmented, the default, raises the chosen tab on a base pill
	// over a recessed track.
	TabsSegmented TabsVariant = iota
	// TabsUnderline marks the chosen tab with a brand line under it.
	TabsUnderline
)

// TabsOptions configures Tabs.
type TabsOptions struct {
	Variant TabsVariant
	// Size is SizeBase (32 DIPs) or SizeSM (22 DIPs).
	Size Size
	// Label names the tab list for assistive technology.
	Label string
}

// TabItem is a tab label and its native disabled state.
type TabItem struct {
	Label    string
	Disabled bool
}

// Tabs creates tabs from labels. Change selected to switch pages.
func Tabs(selected *ui.Signal[int], labels []string, opts ...TabsOptions) *ui.TabsParts {
	items := make([]TabItem, len(labels))
	for i, label := range labels {
		items[i].Label = label
	}
	return TabsItems(selected, items, opts...)
}

// TabsItems exposes per-tab disabled state. Native keyboard navigation skips disabled tabs.
func TabsItems(selected *ui.Signal[int], items []TabItem, opts ...TabsOptions) *ui.TabsParts {
	o, k := first(opts), tok()
	tabs := ui.TabsBase(selected)
	sm := o.Size == SizeSM || o.Size == SizeXS
	font, h, r := k.TextBase, float32(32), float32(6)
	if sm {
		font, h, r = k.TextXS, 22, 4
	}
	list := tabs.List.Style(style.FontWeight(500), style.FontSize(font), style.AlignSelf(style.Start), style.MaxWidth(style.Percent(100)), style.Align(style.Stretch))
	if o.Label != "" {
		list.Label(o.Label)
	}
	if o.Variant == TabsSegmented {
		list.Style(style.Height(h), style.Radius(r), style.Background(k.Recessed))
		ring(list, 1, k.Hairline.Alpha(.7))
	} else {
		list.Style(style.Height(h+6), style.Gap(16), style.BorderWidth(0, 0, 1, 0), style.BorderColor(k.Hairline))
	}
	nodes := make([]ui.Element, 0, len(items))
	list.Children(func() {
		for _, it := range items {
			tab := tabs.Tab().Label(it.Label).Disabled(it.Disabled).Style(style.Align(style.Center), style.Cursor(style.CursorPointer), style.Radius(r), style.PaddingX(10),
				style.TextColor(k.TextSubtle), style.Hover(style.TextColor(k.TextDefault)))
			if o.Variant == TabsSegmented {
				tab.Style(style.Checked(style.TextColor(k.TextDefault)))
			} else {
				tab.Style(style.Hover(style.Background(k.Tint)), style.Checked(style.TextColor(k.TextDefault)))
			}
			focusRing(tab, k, r)
			dimmed(tab)
			nodes = append(nodes, tab)
			tab.Children(func() { ui.Text(it.Label).Style(style.SingleLine(true)) })
		}
	})
	progress := ui.NewAnimated(1, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut})
	from := selected.Peek()
	c := ui.Current()
	ui.Watch(selected.Get, func(next, previous int) {
		from = previous
		if next != previous && !c.Preferences().ReduceMotion {
			progress.Jump(0)
			progress.Set(1)
		}
		list.Repaint()
	})
	ui.Effect(func() { _ = progress.Get(); list.Repaint() })
	r0 := r
	paint := func(p *ui.Painter, r ui.Rect) {
		i := selected.Peek()
		if i < 0 || i >= len(nodes) {
			return
		}
		box := nodes[i].LayoutBounds()
		if from >= 0 && from < len(nodes) {
			prev, amt := nodes[from].LayoutBounds(), progress.Peek()
			box.X = prev.X + (box.X-prev.X)*amt
			box.W = prev.W + (box.W-prev.W)*amt
		}
		if box.W <= 0 {
			return
		}
		if o.Variant == TabsSegmented {
			p.Shadow(box, r0, 0, 1, 3, 0, k.ShadowDrop)
			p.Shadow(box, r0, 0, 0, 0, 1, k.Line)
			p.Fill(box, k.Base, r0)
		} else {
			p.Fill(ui.Rect{X: box.X, Y: r.Y + r.H - 2, W: box.W, H: 2}, k.Brand, 0)
		}
	}
	if o.Variant == TabsSegmented {
		list.Draw(paint)
	} else {
		list.DrawOver(paint)
	}
	return tabs
}
