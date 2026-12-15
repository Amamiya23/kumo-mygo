package kumo

import (
	"strings"
	"testing"
	"time"

	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

func TestInputGroupSlots(t *testing.T) {
	value := ui.NewSignal("")
	clicks := 0
	var field ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		field = InputGroup(value, InputGroupOptions{
			InputOptions: InputOptions{FieldOptions: FieldOptions{Label: "Host"}},
			Leading:      func() { InputGroupAddon("https://") },
			Trailing:     func() { InputGroupButton("Apply").OnClick(func() { clicks++ }) },
		})
	}, 580, 230)
	t.Cleanup(tt.Close)
	tt.ClickAt(field.Bounds().Center())
	tt.Type("example.com")
	if err := tt.Click("Apply"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "example.com" || clicks != 1 {
		t.Fatalf("value %q, clicks %d", value.Peek(), clicks)
	}
}

func TestCodeHighlightedKeepsSource(t *testing.T) {
	source := "/* first\nsecond */\nvar 文 = 42\n"
	spans, n := codeSpans(source, CodeHighlightedOptions{Language: "go", HighlightLines: []int{2}}, theme.Light())
	if n != 4 || len(spans) < 5 {
		t.Fatalf("lines=%d, spans=%d", n, len(spans))
	}
	var output strings.Builder
	for _, s := range spans {
		output.WriteString(s.Text)
	}
	if output.String() != source {
		t.Fatalf("got %q", output.String())
	}
	comment := codeInk(theme.Light(), 0)
	if len(spans) > 0 && spans[0].Style == spans[len(spans)-1].Style {
		t.Fatalf("expected distinct code styling; default %v", comment)
	}
	tt := ui.NewTester(func() {
		CodeHighlighted(source, CodeHighlightedOptions{Language: "go", ShowLineNumbers: true, Copy: true})
	}, 500, 360)
	t.Cleanup(tt.Close)
	if err := tt.Click(Strings.Copy); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != source {
		t.Fatalf("clipboard %q", tt.Clipboard())
	}
}

func TestLinkButtonAndRefresh(t *testing.T) {
	refreshing := ui.NewSignal(false)
	clicks := 0
	tt := ui.NewTester(func() {
		LinkButton("Docs", "https://example.com", LinkButtonOptions{External: true})
		RefreshButton("Reload", refreshing).OnClick(func() { clicks++; refreshing.Set(true) })
	}, 640, 240)
	t.Cleanup(tt.Close)
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	if urls := tt.OpenedURLs(); len(urls) != 1 || urls[0] != "https://example.com" {
		t.Fatalf("urls=%v", urls)
	}
	if err := tt.Click("Reload"); err != nil {
		t.Fatal(err)
	}
	_ = tt.Click("Reload")
	if clicks != 1 {
		t.Fatalf("callbacks while refreshing: %d", clicks)
	}
}

func TestToastManagerSeveralActions(t *testing.T) {
	m := new(ToastManager)
	tapped := ""
	id := ""
	tt := ui.NewTester(func() {
		Toaster(m)
		Button("Show").OnClick(func() {
			id = m.Show(ToastOptions{Title: "Upload failed", Kind: ToastError, Actions: []ToastAction{
				{Label: "Ignore", OnClick: func() { tapped = "ignore" }},
				{Label: "Retry", Primary: true, OnClick: func() { tapped = "retry" }},
			}})
		})
	}, 720, 440)
	t.Cleanup(tt.Close)
	if err := tt.Click("Show"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("Ignore") || !tt.HasText("Retry") {
		t.Fatalf("actions missing: %v", tt.Texts())
	}
	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	if tapped != "retry" {
		t.Fatalf("callback %q", tapped)
	}
	if _, ok := m.actions[id]; ok {
		t.Fatal("toast metadata outlived dismissal")
	}
}
