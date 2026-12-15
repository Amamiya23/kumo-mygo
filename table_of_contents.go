package kumo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TableOfContentsItem is a link to a section, optionally with nested links.
// An empty ID makes the label a non-interactive group heading.
type TableOfContentsItem struct {
	ID, Label string
	Children  []TableOfContentsItem
}

type TableOfContentsOptions struct {
	Title string
	// Label overrides the navigation landmark's accessible name.
	Label string
	// OnNavigate can scroll to a section or change routes. Only user
	// activation calls it, not external updates to active.
	OnNavigate func(id string)
}

// TableOfContents renders a navigation landmark. Give links unique IDs.
// Pass nil for active to keep the current section internally.
func TableOfContents(active *ui.Signal[string], items []TableOfContentsItem, opts ...TableOfContentsOptions) ui.Element {
	o := first(opts)
	if active == nil {
		active = ui.NewSignal("")
	}
	if o.Label == "" {
		o.Label = o.Title
	}
	if o.Label == "" {
		o.Label = "Table of contents"
	}
	return ui.Box().Role(ui.RoleNavigation).Label(o.Label).Style(s.Gap(8)).Children(func() {
		if o.Title != "" {
			Text(o.Title, TextOptions{Bold: true, Size: SizeSM}).Level(3)
		}
		tocList(active, items, o)
	})
}

func tocList(active *ui.Signal[string], items []TableOfContentsItem, o TableOfContentsOptions) ui.Element {
	k := tok()
	return ui.Box().Role(ui.RoleList).Children(func() {
		for _, item := range items {
			ui.Box().Role(ui.RoleListItem).Children(func() {
				if item.ID == "" {
					Text(item.Label, TextOptions{Size: SizeSM, Bold: true}).Style(s.Padding(5, 12))
				} else {
					current := func() bool { return active.Get() == item.ID }
					link := ui.ButtonBase().Role(ui.RoleLink).Label(item.Label)
					focusRing(link, k, 2).Style(s.Padding(5, 12), s.Cursor(s.CursorPointer), s.BorderWidth(0, 0, 0, 2), s.BorderColor(k.Line), s.TextColor(k.TextSubtle), s.Hover(s.TextColor(k.TextDefault)), s.When(current, s.TextColor(k.Brand), s.BorderColor(k.Brand), s.FontWeight(600))).Children(func() { ui.Text(item.Label).Style(s.FontSize(k.TextSM)) })
					ui.Effect(func() {
						if current() {
							link.Current(ui.CurrentLocation)
						} else {
							link.Current(ui.CurrentNone)
						}
					})
					link.OnClick(func() {
						active.Set(item.ID)
						if o.OnNavigate != nil {
							o.OnNavigate(item.ID)
						}
					})
				}
				if len(item.Children) > 0 {
					tocList(active, item.Children, o).Style(s.Padding(0, 0, 0, 14))
				}
			})
		}
	})
}
