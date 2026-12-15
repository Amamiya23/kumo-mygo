package kumo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GridVariant selects Kumo's responsive columns. GridStack always stacks.
type GridVariant uint8

const (
	GridStack GridVariant = iota
	Grid2Up
	GridSideBySide
	Grid2To1
	Grid1To2
	Grid1To3Up
	Grid3Up
	Grid4Up
	Grid6Up
	Grid1To2To4Up
)

type GridGap uint8

const (
	GridGapBase GridGap = iota
	GridGapNone
	GridGapSM
	GridGapLG
)

type GridOptions struct {
	Variant GridVariant
	Gap     GridGap
}

func (o GridOptions) tracks(level int) (s.TrackList, float32) {
	gap := [...]float32{8, 24, 32, 32}[level]
	switch o.Gap {
	case GridGapNone:
		gap = 0
	case GridGapSM:
		gap = 12
	case GridGapLG:
		gap = 32
	}
	n := 1
	switch o.Variant {
	case Grid2Up:
		n = min(2, level+1)
	case GridSideBySide:
		n = 2
	case Grid2To1:
		if level > 0 {
			return s.Tracks(s.Fr(2), s.Fr(1)), gap
		}
	case Grid1To2:
		if level > 0 {
			return s.Tracks(s.Fr(1), s.Fr(2)), gap
		}
	case Grid1To3Up:
		if level >= 2 {
			n = 3
		}
	case Grid3Up:
		n = min(3, level+1)
	case Grid4Up:
		n = level + 1
	case Grid6Up:
		n = [...]int{2, 3, 4, 6}[level]
	case Grid1To2To4Up:
		n = [...]int{1, 2, 4, 4}[level]
	}
	return s.Repeat(n, s.Fr(1)), gap
}

// Grid lays out its children at the window's logical width. Style bindings
// change tracks at Kumo's md, lg and xl breakpoints without remounting cells.
func Grid(children func(), opts ...GridOptions) ui.Element {
	o := first(opts)
	size := ui.Current().Size()
	tracks, gap := o.tracks(0)
	grid := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Columns(tracks), s.Gap(gap))
	for i, w := range [...]float32{768, 1024, 1280} {
		tracks, gap = o.tracks(i + 1)
		grid.Style(s.When(func() bool { return size.Get().Width >= w }, s.Columns(tracks), s.Gap(gap)))
	}
	return grid.Children(children)
}

type GridItemOptions struct {
	// MobileDivider adds Kumo's 4up separator to this cell below md.
	MobileDivider bool
}

// GridItem groups content in a single cell. Set MobileDivider on each
// item that needs a separator; no implicit parent configuration is required.
func GridItem(children func(), opts ...GridItemOptions) ui.Element {
	e := ui.Box().Style(s.MinWidth(0))
	if first(opts).MobileDivider {
		size := ui.Current().Size()
		e.Style(s.When(func() bool { return size.Get().Width < 768 }, s.BorderWidth(0, 0, 1, 0), s.BorderColor(tok().Line), s.Padding(0, 0, 32, 0)))
	}
	return e.Children(children)
}
