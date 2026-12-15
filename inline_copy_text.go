package kumo

import (
	"time"

	"github.com/amigoer/kumo-mygo/icons/phosphor"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type InlineCopyTextOptions struct {
	// Value overrides the displayed text for the clipboard, even when empty.
	Value *string
	// Text defaults to small monospace.
	Text *TextOptions
	// Content replaces the visual text; label still names the button and supplies the default clipboard value.
	Content            func()
	CopyAction, Copied string
	Disabled           bool
	OnCopy             func()
	OnError            func(error)
}

// InlineCopyText makes the entire label and icon a single copy button.
// Announce success only when the clipboard write completes.
func InlineCopyText(label string, opts ...InlineCopyTextOptions) ui.Element {
	o := first(opts)
	c, k := ui.Current(), tok()
	value := label
	if o.Value != nil {
		value = *o.Value
	}
	text := TextOptions{Variant: TextMono, Size: SizeSM}
	if o.Text != nil {
		text = *o.Text
	}
	if o.CopyAction == "" {
		o.CopyAction = Strings.Copy + " " + label
	}
	if o.Copied == "" {
		o.Copied = Strings.Copied
	}
	copied := ui.NewSignal(false)
	btn := ui.ButtonBase().Label(func() string {
		if copied.Get() {
			return o.Copied
		}
		return o.CopyAction
	}).Disabled(o.Disabled)
	focusRing(dimmed(btn), k, 2).Style(s.MinWidth(0), s.Align(s.Center), s.Gap(4), s.Cursor(s.CursorPointer), s.TextColor(k.TextSubtle), s.Hover(s.TextColor(k.TextDefault)), s.When(copied, s.TextColor(k.TextSuccess))).Children(func() {
		if o.Content != nil {
			o.Content()
		} else {
			Text(label, text).Style(s.MinWidth(0))
		}
		ui.Show(copied, func() { icon(phosphor.Check, 14) }, func() { icon(phosphor.Copy, 14) })
	})
	var cancel func()
	var generation uint64
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	btn.OnClick(func() {
		generation++
		request := generation
		c.WriteClipboardThen(value, func(err error) {
			if !btn.Valid() {
				return
			}
			if request != generation {
				return
			}
			if cancel != nil {
				cancel()
				cancel = nil
			}
			if err != nil {
				copied.Set(false)
				if o.OnError != nil {
					o.OnError(err)
				}
				return
			}
			copied.Set(true)
			c.Announce(o.Copied)
			cancel = c.After(1500*time.Millisecond, func() { copied.Set(false) })
			if o.OnCopy != nil {
				o.OnCopy()
			}
		})
	})
	return btn
}
