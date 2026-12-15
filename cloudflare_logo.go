package kumo

import (
	_ "embed"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The embedded paths, colors and view boxes come from generateCloudflareLogoSvg
// in @cloudflare/kumo 2.21.0, packages/kumo/src/components/cloudflare-logo/
// cloudflare-logo.tsx. Copyright Cloudflare, Inc.; see internal/cloudflare/LICENSE.
//
//go:embed internal/cloudflare/full.svg
var cloudflareFullSVG string

//go:embed internal/cloudflare/glyph.svg
var cloudflareGlyphSVG string

type CloudflareLogoVariant int

const (
	CloudflareFull CloudflareLogoVariant = iota
	CloudflareGlyph
)

type CloudflareLogoColor int

const (
	CloudflareBrand CloudflareLogoColor = iota
	CloudflareBlack
	CloudflareWhite
)

// CloudflareLogoOptions defaults to a full stacked brand logo, 48 DIPs
// tall (22 for the glyph). Width follows the original view box.
type CloudflareLogoOptions struct {
	Variant CloudflareLogoVariant
	Color   CloudflareLogoColor
	Height  float32
}

var cloudflareCache [2][3]struct {
	once sync.Once
	svg  *ui.SVG
}

func cloudflareAsset(v CloudflareLogoVariant, c CloudflareLogoColor) *ui.SVG {
	if v != CloudflareGlyph {
		v = CloudflareFull
	}
	if c != CloudflareBlack && c != CloudflareWhite {
		c = CloudflareBrand
	}
	entry := &cloudflareCache[v][c]
	entry.once.Do(func() {
		src := cloudflareFullSVG
		if v == CloudflareGlyph {
			src = cloudflareGlyphSVG
		}
		if c != CloudflareBrand {
			fill := "#000000"
			if c == CloudflareWhite {
				fill = "#FFFFFF"
			}
			src = strings.NewReplacer("#FF5E1F", fill, "#FF9911", fill, "#404041", fill).Replace(src)
		}
		entry.svg = ui.MustParseSVG([]byte(src))
	})
	return entry.svg
}

// CloudflareLogo draws Kumo's official SVG without tinting it with text color.
func CloudflareLogo(opts ...CloudflareLogoOptions) ui.Element {
	return cloudflareImage(first(opts)).Label("Cloudflare logo")
}

func cloudflareImage(o CloudflareLogoOptions) ui.Element {
	svg := cloudflareAsset(o.Variant, o.Color)
	w, h := svg.Size()
	if o.Height <= 0 {
		o.Height = 48
		if o.Variant == CloudflareGlyph {
			o.Height = 22
		}
	}
	return ui.Image(svg).Style(style.Width(o.Height*w/h), style.Height(o.Height), style.NoShrink(true))
}

// PoweredByCloudflareOptions styles the link badge. URL defaults to
// https://www.cloudflare.com and is opened by the system.
type PoweredByCloudflareOptions struct {
	Color CloudflareLogoColor
	URL   string
}

// PoweredByCloudflare creates a focusable link with the Cloudflare glyph.
func PoweredByCloudflare(opts ...PoweredByCloudflareOptions) ui.Element {
	o := first(opts)
	if o.URL == "" {
		o.URL = "https://www.cloudflare.com"
	}
	k := tok()
	bg, fg, line := k.Base, k.TextDefault, k.Hairline
	black, white := style.RGBA(0, 0, 0, 1), style.RGBA(255, 255, 255, 1)
	switch o.Color {
	case CloudflareBlack:
		bg, fg, line = white, black, black.Alpha(.2)
	case CloudflareWhite:
		bg, fg, line = black, white, white.Alpha(.2)
	}
	c := ui.Current()
	b := ui.ButtonBase().Role(ui.RoleLink).Label("Powered by Cloudflare")
	b.Style(style.Align(style.Center), style.Padding(8, 12, 8, 10), style.Gap(8), style.Radius(8), style.Background(bg), style.TextColor(fg), style.FontSize(k.TextBase), style.Cursor(style.CursorPointer), style.BorderWidth(1), style.BorderColor(line), style.Hover(style.Shadow(style.BoxShadow{Y: 1, Blur: 3, Color: black.Alpha(.12)})))
	b.OnClick(func() { c.OpenURL(o.URL) })
	b.Children(func() {
		cloudflareImage(CloudflareLogoOptions{Variant: CloudflareGlyph, Color: o.Color, Height: 16})
		ui.Row().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
			ui.Text("Powered by").Style(style.FontWeight(500))
			ui.Text("Cloudflare").Style(style.FontWeight(600))
		})
	})
	return b
}
