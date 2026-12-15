package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestGalleryAllPages(t *testing.T) {
	g := newGallery()
	tt := ui.NewTester(g.view, 1180, 800)
	t.Cleanup(tt.Close)
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		for i, p := range g.pages {
			g.current.Set(i)
			tt.Frame()
			heading := p.name
			switch {
			case strings.Contains(heading, "进阶表单"):
				heading = "原生搜索与标签"
			case strings.Contains(heading, "进阶导航"):
				heading = "Toolbar、CommandPalette 与 LayerDialog"
			case strings.Contains(heading, "进阶展示"):
				heading = "Flow 与多操作 Toast"
			}
			if !tt.HasText(heading) {
				t.Errorf("missing heading for page %d (%s), dark=%v", i, p.name, dark)
			}
		}
	}
}
