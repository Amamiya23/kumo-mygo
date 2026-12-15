package kumo

import (
	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestLayerDialogDismissal(t *testing.T) {
	open, busy := ui.NewSignal(false), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		Button("Details").OnClick(func() { open.Set(true) })
		LayerDialog(open, LayerDialogOptions{Title: "Status", DismissDisabled: busy.Get}, func() { Text("Working") })
	}, 800, 600)
	t.Cleanup(tt.Close)
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Click(Strings.Close)
	tt.Key(0, ui.KeyEscape)
	tt.ClickAt(ui.Point{X: 4, Y: 4})
	if !open.Peek() || !tt.HasText("Working") {
		t.Fatal("busy modal dismissed")
	}
	tt.Resize(390, 720)
	busy.Set(false)
	tt.ClickAt(ui.Point{X: 4, Y: 4})
	if open.Peek() {
		t.Fatal("outside press ignored")
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(Strings.Close); err != nil || open.Peek() {
		t.Fatalf("close button: %v", err)
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	busy.Set(true)
	open.Set(false)
	if tt.HasText("Working") {
		t.Fatal("programmatic close refused")
	}
}

func TestLayerDialogAlert(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		LayerDialog(open, LayerDialogOptions{Alert: true, Title: "Continue?", Actions: func() {
			Button("Cancel").OnClick(func() { open.Set(false) })
		}}, func() {
			for i := 0; i < 80; i++ {
				Text("Message")
			}
		})
	}, 800, 450)
	t.Cleanup(tt.Close)
	tt.ClickAt(ui.Point{X: 3, Y: 3})
	if !open.Peek() || !tt.HasText("Cancel") {
		t.Fatal("alert dismissed")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("alert ignored Escape")
	}
	open.Set(true)
	tt.Frame()
	if err := tt.Click("Cancel"); err != nil || open.Peek() {
		t.Fatalf("action not reachable: %v", err)
	}
}

func TestToolbarNavigation(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Children(func() {
				Toolbar(ToolbarOptions{Label: "Edit", Vertical: vertical},
					func() { ToolbarButton("First") },
					func() { ToolbarButton("Locked", ButtonOptions{Disabled: true}) },
					func() { ToolbarButton("Last") })
				Button("Next")
			})
		}, 500, 300)
		t.Cleanup(tt.Close)
		key := ui.KeyRight
		if vertical {
			key = ui.KeyDown
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, key)
		if !tt.Focused("Last") {
			t.Fatal("arrow did not skip disabled")
		}
		tt.Key(0, key)
		if !tt.Focused("First") {
			t.Fatal("no wrap")
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Next") {
			t.Fatal("toolbar has multiple tab stops")
		}
	}
}

func TestToolbarEditing(t *testing.T) {
	text := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		Toolbar(ToolbarOptions{Label: "Find"}, func() { ToolbarInput("Query", text) }, func() { ToolbarButton("Search") })
	}, 500, 100)
	t.Cleanup(tt.Close)
	tt.Key(0, ui.KeyTab)
	tt.Type("ac")
	tt.Key(0, ui.KeyLeft)
	tt.Type("b")
	if text.Peek() != "abc" {
		t.Fatalf("editor lost caret navigation: %q", text.Peek())
	}
}
