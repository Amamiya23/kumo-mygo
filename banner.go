package kumo

import (
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BannerVariant is a banner's kind, as Kumo's Banner variant prop.
type BannerVariant int

const (
	// BannerInfo, the default, is for general messages.
	BannerInfo BannerVariant = iota
	// BannerAlert is a warning.
	BannerAlert
	// BannerError is a critical issue.
	BannerError
	// BannerSecondary is a neutral message.
	BannerSecondary
)

// BannerOptions configures Banner.
type BannerOptions struct {
	Variant BannerVariant
	// Size is SizeBase or SizeSM, the compact banner for dialogs, which
	// keeps the title and the description on one line.
	Size Size
	// Title is the message in medium weight; Description follows it in
	// the small size.
	Title, Description string
	// Icon is drawn at the start, in the variant's color.
	Icon IconFunc
	// Action builds controls at the end, as a Button of size SizeSM.
	Action func()
	// OnDismiss, when set, adds a close button that calls it.
	OnDismiss func()
}

// Banner creates a full-width message bar, as Kumo's Banner: a tinted,
// rounded strip in the color of its variant.
//
//	kumo.Banner(kumo.BannerOptions{Variant: kumo.BannerAlert, Icon: phosphor.Warning,
//		Title: "Usage limit near", Description: "You've used 92% of this month's requests."})
func Banner(o BannerOptions) ui.Element {
	k := tok()
	compact := o.Size == SizeSM || o.Size == SizeXS
	var bg, fg, ic style.Color
	switch o.Variant {
	case BannerAlert:
		bg, fg, ic = k.WarningTint, k.TextWarning, k.Warning
	case BannerError:
		bg, fg, ic = k.DangerTint, k.TextDanger, k.Danger
	case BannerSecondary:
		bg, fg, ic = k.Contrast.Alpha(0.05), k.TextDefault.Alpha(0.7), k.Interact
	default:
		bg, fg, ic = k.InfoTint, k.TextInfo, k.Info
	}
	row := ui.Row().Style(style.Background(bg), style.TextColor(fg)).Role(ui.RoleStatus)
	font := k.TextBase
	if compact {
		row.Style(style.Align(style.Center)).Style(style.Gap(8)).Style(style.Radius(6)).Style(style.Padding(8, 12))
		font = k.TextSM
	} else {
		row.Style(style.Align(style.Start)).Style(style.Gap(12)).Style(style.Radius(8)).Style(style.Padding(12, 16))
	}
	row.Style(style.FontSize(font))
	if o.Title != "" {
		row.Label(o.Title)
	}
	row.Children(func() {
		if o.Icon != nil {
			h := font * 1.375
			ui.Box().Style(style.Height(h), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.TextColor(ic)).Children(func() { icon(o.Icon, 16) })
		}
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(12)).Children(func() {
			text := ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2))
			if compact {
				text.Style(style.Direction(style.Horizontal)).Style(style.Wrap(true)).Style(style.GapX(6)).Style(style.Align(style.Baseline))
			}
			text.Children(func() {
				if o.Title != "" {
					ui.Text(o.Title).Style(style.FontWeight(500), style.LineHeight(1.375))
				}
				if o.Description != "" {
					ui.Text(o.Description).Style(style.FontSize(k.TextSM), style.LineHeight(1.375))
				}
			})
			if o.Action != nil {
				ui.Row().Style(style.Gap(8), style.NoShrink(true), style.Align(style.Center)).Children(o.Action)
			}
			if o.OnDismiss != nil {
				b := Button(Strings.Close, ButtonOptions{Variant: ButtonGhost, Size: SizeSM, Shape: ShapeSquare, Icon: phosphor.X})
				b.Style(style.TextColor(fg))
				b.OnClick(func() {
					o.OnDismiss()
				})
			}
		})
	})
	return row
}
