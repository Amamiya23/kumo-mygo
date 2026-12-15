package kumo

import (
	"testing"

	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

func TestCommandPalette(t *testing.T) {
	each(t, func(t *testing.T, dark bool) {
		s := NewCommandPaletteState()
		s.Label = "Commands"
		var picks []string
		tt := ui.NewTester(func() {
			theme.Apply()
			Button("Commands…").OnClick(func() { s.Open.Set(true) })
			CommandPalette(s, []CommandItem{
				{ID: "new", Title: "New file"},
				{ID: "locked", Title: "Locked", Disabled: true},
				{ID: "open", Title: "Open file", Keywords: "浏览"},
			}, func(id string) { picks = append(picks, id) })
		}, 480, 360)
		t.Cleanup(tt.Close)
		tt.SetDark(dark)
		open := func() {
			t.Helper()
			if err := tt.Click("Commands…"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Commands"); !ok || !tt.TextInputState().Active {
				t.Fatal("missing named dialog or input focus")
			}
		}
		open()
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if s.Open.Peek() || len(picks) != 1 || picks[0] != "open" || !tt.Focused("Commands…") {
			t.Fatalf("disabled row or focus restoration: %v", picks)
		}
		open()
		tt.Type("浏览")
		tt.Frame()
		if err := tt.Click("Open file"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if len(picks) != 2 || picks[1] != "open" || s.Query.Peek() != "" {
			t.Fatalf("keyword selection: %v, query %q", picks, s.Query.Peek())
		}
		open()
		tt.Type("zzzzz")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !s.Open.Peek() {
			t.Fatal("empty search submitted")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if s.Open.Peek() || len(picks) != 2 || s.Query.Peek() != "" {
			t.Fatal("dismissal dispatched or failed to clear query")
		}
	})
}
