package kumo

import (
	"time"

	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EmptyOptions configures Empty.
type EmptyOptions struct {
	// Size is SizeSM, SizeBase or SizeLG: how much room surrounds it.
	Size Size
	// Icon is drawn large above the title, in the subtle color.
	Icon IconFunc
	// Title and Description say what is missing and what to do.
	Title, Description string
	// CommandLine shows a command to copy, as "npm create cloudflare".
	CommandLine string
	// Contents builds what follows, as a primary Button.
	Contents func()
}

// Empty creates an empty state, as Kumo's Empty: a rounded, bordered
// panel centering an icon, a title, a description, a command to copy and
// actions.
func Empty(o EmptyOptions) ui.Element {
	k := tok()
	py, px, gap := float32(64), float32(40), float32(24)
	switch o.Size {
	case SizeXS, SizeSM:
		py, px, gap = 32, 24, 16
	case SizeLG:
		py, px, gap = 80, 48, 32
	}
	panel := ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Padding(py, px), style.Gap(gap), style.Radius(12), style.BorderWidth(1), style.BorderColor(k.Fill), style.Background(k.Control), style.TextColor(k.TextDefault))
	panel.Children(func() {
		if o.Icon != nil {
			icon(o.Icon, 48).Style(style.TextColor(k.TextSubtle))
		}
		if o.Title != "" || o.Description != "" {
			ui.Column().Style(style.Align(style.Center), style.Gap(10), style.MaxWidth(560)).Children(func() {
				if o.Title != "" {
					ui.Text(o.Title).Style(style.FontSize(k.TextLG), style.FontWeight(600), style.TextAlign(style.Center)).Level(2)
				}
				if o.Description != "" {
					ui.Text(o.Description).Style(style.FontSize(k.TextBase), style.TextColor(k.TextSubtle), style.TextAlign(style.Center), style.LineHeight(1.5))
				}
			})
		}
		if o.CommandLine != "" {
			commandLine(o.CommandLine)
		}
		if o.Contents != nil {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(o.Contents)
		}
	})
	return panel
}

// commandLine shows a command in a monospace pill with a copy button.
func commandLine(cmd string) {
	k := tok()
	pill := ui.Row().Style(style.Height(40), style.MaxWidth(style.Percent(80)), style.Align(style.Center), style.Gap(8), style.Padding(0, 8, 0, 12), style.Radius(8), style.Background(k.Overlay), style.Font(k.MonoFont))
	ring(pill, 1, k.Line)
	shadowXS(pill)
	pill.Children(func() {
		ui.Text("$").Style(style.TextColor(k.TextSubtle)).Unselectable()
		ui.Text(cmd).Style(style.SingleLine(true), style.Shrink(1), style.MinWidth(0)).Selectable()
		copyButton(cmd, SizeSM)
	})
}

// copyButton is a ghost icon button copying text, which shows a check for
// a moment after.
func copyButton(text string, size Size) ui.Element {
	c := ui.Current()
	k := tok()
	copied := ui.NewSignal(false)
	btn := ui.ButtonBase().Label(func() string {
		if copied.Get() {
			return Strings.Copied
		}
		return Strings.Copy
	})
	StyleButton(btn, ButtonOptions{Variant: ButtonGhost, Size: size, Shape: ShapeSquare})
	btn.Style(style.When(copied, style.TextColor(k.TextSuccess)))
	btn.Children(func() { ui.Show(copied, func() { icon(phosphor.Check, 12) }, func() { icon(phosphor.Copy, 12) }) })
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	btn.OnClick(func() {
		c.WriteClipboard(text)
		copied.Set(true)
		c.Announce(Strings.Copied)
		if cancel != nil {
			cancel()
		}
		cancel = c.After(1500*time.Millisecond, func() { copied.Set(false) })
	})
	return btn
}
