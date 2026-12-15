package kumo

import (
	"errors"
	"testing"
	"time"

	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

func TestGridBreakpoints(t *testing.T) {
	for variant, counts := range map[GridVariant][4]int{
		GridStack: {1, 1, 1, 1}, Grid2Up: {1, 2, 2, 2}, GridSideBySide: {2, 2, 2, 2}, Grid2To1: {1, 2, 2, 2}, Grid1To2: {1, 2, 2, 2}, Grid1To3Up: {1, 1, 3, 3}, Grid3Up: {1, 2, 3, 3}, Grid4Up: {1, 2, 3, 4}, Grid6Up: {2, 3, 4, 6}, Grid1To2To4Up: {1, 2, 4, 4},
	} {
		for i, n := range counts {
			tracks, gap := (GridOptions{Variant: variant}).tracks(i)
			if tracks.Len() != n || gap != [4]float32{8, 24, 32, 32}[i] {
				t.Fatalf("variant %d breakpoint %d: got %d tracks, gap %v", variant, i, tracks.Len(), gap)
			}
		}
	}
	builds := 0
	tt := ui.NewTester(func() {
		theme.Apply()
		Grid(func() {
			builds++
			for _, label := range []string{"One", "Two", "Three", "Four"} {
				GridItem(func() { Text(label) }, GridItemOptions{MobileDivider: true})
			}
		}, GridOptions{Variant: Grid4Up})
	}, 600, 400)
	t.Cleanup(tt.Close)
	for i, w := range []float32{767, 768, 1024, 1280, 640} {
		tt.Resize(w, 400)
		firstRow := 0
		a, ok := tt.Find("One")
		if !ok {
			t.Fatal("missing first cell")
		}
		for _, label := range []string{"One", "Two", "Three", "Four"} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing %s", label)
			}
			if r.Y == a.Y {
				firstRow++
			}
		}
		if firstRow != []int{1, 2, 3, 4, 1}[i] {
			t.Fatalf("width %v: %d cells in first row", w, firstRow)
		}
	}
	if builds != 1 {
		t.Fatalf("built grid %d times", builds)
	}
}

func TestTableOfContentsNavigation(t *testing.T) {
	var active *ui.Signal[string]
	var ids []string
	tt := ui.NewTester(func() {
		theme.Apply()
		active = ui.NewSignal("intro")
		TableOfContents(active, []TableOfContentsItem{
			{ID: "intro", Label: "Intro"},
			{Label: "Guides", Children: []TableOfContentsItem{{ID: "usage", Label: "Usage"}}},
		}, TableOfContentsOptions{Title: "Contents", OnNavigate: func(id string) { ids = append(ids, id) }})
	}, 400, 300)
	t.Cleanup(tt.Close)
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Contents"); !ok {
		t.Fatal("missing navigation landmark")
	}
	if _, ok := tt.AccessByRole(ui.RoleLink, "Guides"); ok {
		t.Fatal("group heading became interactive")
	}
	if err := tt.Click("Usage"); err != nil {
		t.Fatal(err)
	}
	if active.Peek() != "usage" || len(ids) != 1 || ids[0] != "usage" {
		t.Fatal(active.Peek(), ids)
	}
	if a, ok := tt.AccessByRole(ui.RoleLink, "Usage"); !ok || a.Current != ui.CurrentLocation {
		t.Fatal("missing current location")
	}
	active.Set("intro")
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleLink, "Usage"); !ok || a.Current != ui.CurrentNone || len(ids) != 1 {
		t.Fatal("external update did not clear current link cleanly")
	}
}

func TestInlineCopyFeedback(t *testing.T) {
	copied, failed := 0, 0
	tt := ui.NewTester(func() {
		theme.Apply()
		raw := "actual value"
		InlineCopyText("Preview", InlineCopyTextOptions{Value: &raw, CopyAction: "Copy token", Copied: "Done", OnCopy: func() { copied++ }, OnError: func(error) { failed++ }})
	}, 400, 200)
	t.Cleanup(tt.Close)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if tt.Clipboard() != "actual value" || copied != 1 {
		t.Fatalf("copied %q %d times", tt.Clipboard(), copied)
	}
	tt.Advance(time.Second)
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Done"); !ok {
		t.Fatal("second copy did not restart feedback")
	}
	tt.Advance(time.Second)
	if err := tt.Click("Copy token"); err != nil {
		t.Fatal(err)
	}
	tt.FailClipboard(errors.New("unavailable"))
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	if failed != 1 || copied != 3 {
		t.Fatal(failed, copied)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Done"); ok {
		t.Fatal("false success")
	}
}
