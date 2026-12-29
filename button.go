package carbon

import (
	"time"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonKind is a Carbon action hierarchy.
type ButtonKind uint8

const (
	Primary ButtonKind = iota
	Secondary
	Tertiary
	Ghost
	Danger
	DangerTertiary
	DangerGhost
)

// ButtonOptions configures an action. Icon appears at the trailing edge.
// Use IconButton for a square action with only an icon.
type ButtonOptions struct {
	Kind ButtonKind
	Size Size
	Icon *ui.SVG
}

var (
	fast = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 70 * time.Millisecond, Ease: ui.CubicBezier(0, 0, .38, .9)},
		Colors:    true, Opacity: true, Pose: true,
	})
	pointer = s.Of(s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorNotAllowed)))
	keep    = s.NoShrink(true)

	// BaseStyle replaces the native layout. Include the row direction and
	// alignment in every base built on a Row or a headless action.
	rowLayout     = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	buttonLayout  = s.Of(rowLayout, keep, s.Width(s.Fit), s.Justify(s.Center))
	controlMotion = headless.ControlMotion().Attr()
)

func glyph(icon *ui.SVG, size float32) ui.Element {
	return ui.Icon(icon).Style(s.Size(size), keep)
}

func (c *UI) action(kind ButtonKind) s.Attr {
	bg, hover, active, fg, border := c.ButtonPrimary, c.ButtonPrimaryHover, c.ButtonPrimaryActive, c.TextOnColor, s.Transparent
	over, down := c.TextOnColor, c.TextOnColor
	disabled, disabledText, disabledBorder := c.ButtonDisabled, c.TextOnColorDisabled, s.Transparent
	switch kind {
	case Secondary:
		bg, hover, active = c.ButtonSecondary, c.ButtonSecondaryHover, c.ButtonSecondaryActive
	case Tertiary:
		bg, hover, active = s.Transparent, c.ButtonTertiaryHover, c.ButtonTertiaryActive
		fg, border = c.ButtonTertiary, c.ButtonTertiary
		over, down = c.TextInverse, c.TextInverse
		disabled, disabledText, disabledBorder = s.Transparent, c.TextDisabled, c.ButtonDisabled
	case Ghost:
		bg, hover, active = s.Transparent, c.BackgroundHover, c.BackgroundActive
		fg, over, down = c.LinkPrimary, c.LinkPrimaryHover, c.LinkPrimary
		disabled, disabledText = s.Transparent, c.TextDisabled
	case Danger:
		bg, hover, active = c.ButtonDangerPrimary, c.ButtonDangerHover, c.ButtonDangerActive
	case DangerGhost, DangerTertiary:
		fg, bg, hover, active = c.ButtonDangerSecondary, s.Transparent, c.ButtonDangerHover, c.ButtonDangerActive
		disabled, disabledText = s.Transparent, c.TextDisabled
		if kind == DangerTertiary {
			border, disabledBorder = fg, c.ButtonDisabled
		}
	}
	return s.Of(pointer, fast, BodyCompact01.Attr(), s.Radius(0), s.Background(bg), s.TextColor(fg),
		s.BorderWidth(1), s.BorderColor(border),
		s.Hover(s.Background(hover), s.TextColor(over)),
		s.Pressed(s.Background(active), s.TextColor(down)),
		s.Disabled(s.Background(disabled), s.TextColor(disabledText), s.BorderColor(disabledBorder)))
}

func (c *UI) styleButton(el ui.Element, kind ButtonKind, h float32, layout s.Attr) ui.Element {
	el.BaseStyle(buttonLayout, c.action(kind), s.Height(h), s.MaxWidth(320), layout)
	if kind == Primary || kind == Secondary || kind == Danger {
		return el.FocusRingOffset(-4).FocusRingColor(c.FocusInset)
	}
	return el.FocusRingOffset(-2).FocusRingColor(c.Focus)
}

// Button makes a named native action. Attach the handler with OnClick.
func (c *UI) Button[V ui.StringValue](label V, options ...ButtonOptions) ui.Element {
	o := one(options)
	h := o.Size.height(LG, XS, XXL)
	trailing := s.PaddingEnd(63)
	if o.Kind == Ghost || o.Kind == DangerGhost {
		trailing = s.Gap(8)
	} else if o.Icon != nil {
		trailing = s.Gap(32)
	}
	layout := s.Of(s.Justify(s.SpaceBetween), s.PaddingX(15), trailing,
		s.When(h > 48, s.Align(s.Start), s.PaddingTop(14)))
	b := c.styleButton(headless.Button(label), o.Kind, h, layout)
	return b.Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		if o.Icon != nil {
			glyph(o.Icon, 16)
		}
	})
}

// IconButton also exposes label as a tooltip and an accessible name.
func (c *UI) IconButton[V ui.StringValue](label V, icon *ui.SVG, options ...ButtonOptions) ui.Element {
	o := one(options)
	h := o.Size.height(MD, XS, LG)
	b := c.styleButton(headless.Button(label), o.Kind, h, s.Width(h)).Children(func() { glyph(icon, 16) })
	return c.Tooltip(b, label)
}

// Tooltip describes an existing trigger without replacing its activation handler.
func (c *UI) Tooltip[V ui.StringValue](anchor ui.Element, text V) ui.Element {
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		tip.Style(s.Padding(8, 16), s.MaxWidth(288), s.Background(c.BackgroundInverse), s.Radius(0))
		ui.Text(text).Style(BodyCompact01.Attr(), s.TextColor(c.TextInverse))
	})
	return anchor
}

// Link opens a URL or a MyGo route. Pass an empty url for an OnClick action.
func (c *UI) Link[V ui.StringValue](label V, url string) ui.Element {
	return ui.Link(label, url).BaseStyle(Body01.Attr(), pointer, fast, s.TextColor(c.LinkPrimary),
		s.Hover(s.TextColor(c.LinkPrimaryHover), s.Underline(true)), s.Pressed(s.TextColor(c.TextPrimary)),
		s.Disabled(s.TextColor(c.TextDisabled), s.Underline(false))).FocusRingOffset(1)
}

// quietAction styles supplemental controls inside a field, table or header.
func (c *UI) quietAction(el ui.Element, size float32) ui.Element {
	return el.BaseStyle(buttonLayout, s.Size(size), pointer, fast,
		s.TextColor(c.IconPrimary), s.Hover(s.Background(c.BackgroundHover)), s.Pressed(s.Background(c.BackgroundActive)),
		s.Disabled(s.Background(s.Transparent), s.TextColor(c.IconDisabled))).FocusRingOffset(-2)
}
