package kumo

import (
	"testing"
	"time"

	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The views run headless, in both appearances, as a user clicks them.

func each(t *testing.T, fn func(t *testing.T, dark bool)) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) { fn(t, dark) })
	}
}

func TestButtonClicks(t *testing.T) {
	each(t, func(t *testing.T, dark bool) {
		n := 0
		tt := ui.NewTester(func() {
			theme.Apply()
			for _, v := range []ButtonVariant{ButtonSecondary, ButtonPrimary, ButtonGhost, ButtonDestructive, ButtonSecondaryDestructive, ButtonOutline} {
				Button("Go", ButtonOptions{Variant: v}).OnClick(func() {
					if v == ButtonPrimary {
						n++
					}
				})
			}
			Button("Add", ButtonOptions{Shape: ShapeSquare, Icon: phosphor.Plus}).OnClick(func() {
				n += 10
			})
			Button("Off", ButtonOptions{Disabled: true})
		}, 600, 300)
		t.Cleanup(tt.Close)
		tt.SetDark(dark)
		if err := tt.Click("Add"); err != nil {
			t.Fatal(err)
		}
		if n != 10 {
			t.Errorf("n = %d after clicking the icon button, want 10", n)
		}
		// The accessible name is a label; drawn text would add a second one.
		shown := 0
		for _, s := range tt.Texts() {
			if s == "Add" {
				shown++
			}
		}
		if shown != 1 {
			t.Errorf("an icon-only button has %d labels, want 1", shown)
		}
	})
}

func TestExternalLink(t *testing.T) {
	each(t, func(t *testing.T, dark bool) {
		tt := ui.NewTester(func() {
			theme.Apply()
			Link("Docs", "https://example.com", LinkOptions{External: true})
		}, 300, 100)
		t.Cleanup(tt.Close)
		tt.SetDark(dark)
		if err := tt.Click("Docs"); err != nil {
			t.Fatal(err)
		}
		if urls := tt.OpenedURLs(); len(urls) != 1 || urls[0] != "https://example.com" {
			t.Errorf("opened %q, want https://example.com", urls)
		}
	})
}

func TestChoices(t *testing.T) {
	agree, on := ui.NewSignal(false), ui.NewSignal(false)
	plan := ui.NewSignal("free")
	tab := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		theme.Apply()
		Checkbox(agree, "Agree")
		Switch(on, "Wi-Fi")
		Radio(plan, "free", "Free")
		Radio(plan, "pro", "Pro")
		Tabs(tab, []string{"One", "Two"})
	}, 600, 400)
	t.Cleanup(tt.Close)
	for _, l := range []string{"Agree", "Wi-Fi", "Pro", "Two"} {
		if err := tt.Click(l); err != nil {
			t.Fatal(err)
		}
	}
	if !agree.Peek() || !on.Peek() || plan.Peek() != "pro" || tab.Peek() != 1 {
		t.Errorf("agree %v, on %v, plan %q, tab %d", agree.Peek(), on.Peek(), plan.Peek(), tab.Peek())
	}
}

func TestDialogCloses(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		Dialog(open, DialogOptions{Title: "Rename"}, func() { Text("Body") })
	}, 800, 600)
	t.Cleanup(tt.Close)
	if !tt.HasText("Body") {
		t.Fatalf("dialog content missing: %q", tt.Texts())
	}
	if err := tt.Click(Strings.Close); err != nil {
		t.Fatal(err)
	}
	if open.Peek() {
		t.Error("the close button left the dialog open")
	}
}

func TestPagination(t *testing.T) {
	page := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		theme.Apply()
		Pagination(page, PaginationOptions{PerPage: 10, Total: 35})
	}, 800, 100)
	t.Cleanup(tt.Close)
	if err := tt.Click(Strings.Next); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(Strings.Last); err != nil {
		t.Fatal(err)
	}
	if page.Peek() != 4 {
		t.Errorf("page %d, want 4", page.Peek())
	}
}

func TestThemeUse(t *testing.T) {
	l, d := theme.Light(), theme.Dark()
	l.Brand = style.Hex("#7c3aed")
	theme.Use(l, d)
	defer theme.Use(theme.Light(), theme.Dark())
	var got style.Color
	tt := ui.NewTester(func() {
		theme.Apply()
		got = theme.Of().Brand
	}, 100, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	if got != l.Brand {
		t.Errorf("brand %v, want %v", got, l.Brand)
	}
}

func TestTabsSkipDisabledAndFollowSignal(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		theme.Apply()
		TabsItems(selected, []TabItem{{Label: "First"}, {Label: "Unavailable", Disabled: true}, {Label: "Third"}}, TabsOptions{Label: "Views"})
		ui.Text(func() string {
			if selected.Get() == 2 {
				return "Third panel"
			}
			return "First panel"
		})
	}, 600, 240)
	t.Cleanup(tt.Close)
	if err := tt.Focus("First"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if selected.Peek() != 2 || !tt.HasText("Third panel") {
		t.Fatalf("selected %d; text %v", selected.Peek(), tt.Texts())
	}
}

func TestInputsAndSelectRemainMounted(t *testing.T) {
	name, region := ui.NewSignal(""), ui.NewSignal("a")
	var input, selectBox ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		input = Input(name, InputOptions{FieldOptions: FieldOptions{Label: "Worker"}})
		selectBox = Select(region, []SelectOption[string]{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Bravo"}}, SelectOptions{FieldOptions: FieldOptions{Label: "Region"}})
	}, 600, 340)
	t.Cleanup(tt.Close)
	tt.ClickAt(input.Bounds().Center())
	tt.Type("cloud")
	if name.Peek() != "cloud" {
		t.Fatalf("name=%q", name.Peek())
	}
	tt.ClickAt(selectBox.Bounds().Center())
	if err := tt.Click("Bravo"); err != nil {
		t.Fatal(err)
	}
	if region.Peek() != "b" || !tt.HasText("Bravo") {
		t.Fatalf("selection %q; text %v", region.Peek(), tt.Texts())
	}
}

func TestAlertDoesNotDismissWithoutAction(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		Dialog(open, DialogOptions{Title: "Confirm", Alert: true, Footer: func() {
			Button("OK").OnClick(func() { open.Set(false) })
		}}, nil)
	}, 600, 400)
	t.Cleanup(tt.Close)
	tt.Key(0, ui.KeyEscape)
	tt.ClickAt(ui.Point{X: 4, Y: 4})
	if !open.Peek() || !tt.HasText("Confirm") {
		t.Fatal("Escape or backdrop dismissed alert")
	}
	if err := tt.Click("OK"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() {
		t.Fatal("action did not close the alert")
	}
}

func TestToastActions(t *testing.T) {
	acted := false
	tt := ui.NewTester(func() {
		theme.Apply()
		Toaster()
		Button("Show message").OnClick(func() {
			ui.Current().AddToast(ui.Toast{Title: "Saved", Description: "Worker", Type: ToastSuccess, Action: "Undo", OnAction: func() { acted = true }})
		})
	}, 640, 480)
	t.Cleanup(tt.Close)
	if err := tt.Click("Show message"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("Saved") {
		t.Fatalf("toast missing: %v", tt.Texts())
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if !acted {
		t.Fatal("toast action did not run")
	}
}

func TestThemeFollowUpdatesTokens(t *testing.T) {
	var dark bool
	tt := ui.NewTester(func() {
		theme.Apply()
		theme.Follow(func() { dark = theme.Of().Dark; ui.Text("theme") })
	}, 320, 240)
	t.Cleanup(tt.Close)
	tt.SetDark(true)
	if !dark {
		t.Fatal("Kumo content did not follow dark appearance")
	}
	tt.SetDark(false)
	if dark {
		t.Fatal("Kumo content did not follow light appearance")
	}
	if theme.Light().BadgeSecondary != style.Oklch(.965, 0, 0) || theme.Dark().BadgeSecondary != style.Oklch(.269, 0, 0) {
		t.Fatal("secondary badge token differs from Kumo 2.21")
	}
}
