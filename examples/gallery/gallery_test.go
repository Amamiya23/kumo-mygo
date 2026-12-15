package main

import (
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
			if !tt.HasText(p.name) {
				t.Errorf("missing heading for page %d (%s), dark=%v", i, p.name, dark)
			}
		}
	}
}
