package kumo

import (
	"image/color"
	"testing"

	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

func TestCloudflareAssets(t *testing.T) {
	for _, v := range []CloudflareLogoVariant{CloudflareFull, CloudflareGlyph} {
		for _, c := range []CloudflareLogoColor{CloudflareBrand, CloudflareBlack, CloudflareWhite} {
			svg := cloudflareAsset(v, c)
			if u := svg.Unsupported(); len(u) != 0 {
				t.Fatal(u)
			}
			w, h := svg.Size()
			if w <= 0 || h <= 0 {
				t.Fatal("invalid view box")
			}
			img := svg.Image(int(w*3), int(h*3), color.Black)
			colors := map[color.RGBA]bool{}
			for y := range img.Bounds().Dy() {
				for x := range img.Bounds().Dx() {
					p := img.RGBAAt(x, y)
					if p.A == 255 {
						colors[p] = true
					}
				}
			}
			want := []color.RGBA{{255, 94, 31, 255}, {255, 153, 17, 255}}
			if v == CloudflareFull {
				want = append(want, color.RGBA{64, 64, 65, 255})
			}
			if c == CloudflareBlack {
				want = []color.RGBA{{0, 0, 0, 255}}
			}
			if c == CloudflareWhite {
				want = []color.RGBA{{255, 255, 255, 255}}
			}
			for _, p := range want {
				if !colors[p] {
					t.Fatalf("variant %d color %d missing %v", v, c, p)
				}
			}
		}
	}
}

func TestPoweredByCloudflare(t *testing.T) {
	each(t, func(t *testing.T, dark bool) {
		o := PoweredByCloudflareOptions{}
		want := "https://www.cloudflare.com"
		if dark {
			want = "https://example.com"
			o.URL = want
			o.Color = CloudflareWhite
		}
		tt := ui.NewTester(func() {
			theme.Apply()
			CloudflareLogo()
			PoweredByCloudflare(o)
		}, 480, 260)
		t.Cleanup(tt.Close)
		tt.SetDark(dark)
		if _, ok := tt.AccessByRole(ui.RoleImage, "Cloudflare logo"); !ok {
			t.Fatal("missing logo name")
		}
		if _, ok := tt.AccessByRole(ui.RoleLink, "Powered by Cloudflare"); !ok {
			t.Fatal("missing badge link")
		}
		if err := tt.Click("Powered by Cloudflare"); err != nil {
			t.Fatal(err)
		}
		if urls := tt.OpenedURLs(); len(urls) != 1 || urls[0] != want {
			t.Fatalf("opened %v", urls)
		}
	})
}
