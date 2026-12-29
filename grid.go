package carbon

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Layout describes a Carbon 2× grid breakpoint.
type Layout struct {
	Name    string
	Columns int
	Margin  float32
}

// Breakpoint returns Carbon's layout at a given width in DIPs.
func Breakpoint(width float32) Layout {
	switch {
	case width >= 1584:
		return Layout{"max", 16, 24}
	case width >= 1312:
		return Layout{"xlg", 16, 16}
	case width >= 1056:
		return Layout{"lg", 16, 16}
	case width >= 672:
		return Layout{"md", 8, 16}
	default:
		return Layout{"sm", 4, 0}
	}
}

// Span sets a cell's width. Zero spans every column at that breakpoint.
// Large also applies to the xlg and max breakpoints.
type Span struct{ Small, Medium, Large int }

// Grid is a mounted grid. Its layout responds to the container's size,
// including when a sidebar is toggled without resizing the window.
type Grid struct{ layout func() Layout }

// Grid places children on 4, 8 or 16 columns using a 32-DIP gutter.
// Use grid.Cell in body. Style the result to change the gap or padding.
func (c *UI) Grid(body func(grid Grid)) ui.Element {
	root := ui.Box().BaseStyle(s.Width(s.Fill), s.MinWidth(0), keep, s.Gap(Space07))
	size := root.Size()
	layout := ui.NewMemo(func() Layout { return Breakpoint(size.Get().Width) })
	root.Style(s.Columns(func() s.TrackList { return s.Repeat(layout.Get().Columns, s.Fr(1)) }),
		s.PaddingX(func() float32 { return layout.Get().Margin }))
	return root.Children(func() { body(Grid{layout.Get}) })
}

// Cell mounts a single column container, keeping its contents alive on resize.
func (g Grid) Cell(span Span, body func()) ui.Element {
	return ui.Column().BaseStyle(s.MinWidth(0)).Style(s.ColumnSpan(func() int {
		n := g.layout().Columns
		want := span.Large
		if n == 4 {
			want = span.Small
		} else if n == 8 {
			want = span.Medium
		}
		if want <= 0 {
			return n
		}
		return min(want, n)
	})).Children(body)
}

// AutoGrid fits as many columns as possible and lets the last column
// shrink below minWidth in a narrow container. Use one child per cell.
func AutoGrid(minWidth, gap float32, body func()) ui.Element {
	if minWidth <= 0 || gap < 0 {
		panic("carbon: invalid AutoGrid dimensions")
	}
	box := ui.Box().BaseStyle(s.Width(s.Fill), s.MinWidth(0), keep, s.Gap(gap))
	size := box.Size()
	tracks := s.RepeatAutoFit(s.Fr(1).Min(minWidth))
	return box.Style(s.Columns(func() s.TrackList {
		if size.Get().Width < minWidth {
			return s.Tracks(s.Fr(1))
		}
		return tracks
	})).Children(body)
}
