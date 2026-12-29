package carbon

import (
	"math"

	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TagColor selects a Carbon tag palette.
type TagColor uint8

const (
	Gray TagColor = iota
	Blue
	Cyan
	Teal
	Green
	Purple
	Magenta
	Red
	CoolGray
	WarmGray
)

// TagOptions configures filled or outlined, optionally removable tags.
type TagOptions struct {
	Color     TagColor
	Size      Size
	Outline   bool
	OnDismiss func()
}

func (c *UI) tagColors(color TagColor) (bg, text, border, hover s.Color) {
	switch color {
	case Blue:
		return c.TagBackgroundBlue, c.TagColorBlue, c.TagBorderBlue, c.TagHoverBlue
	case Cyan:
		return c.TagBackgroundCyan, c.TagColorCyan, c.TagBorderCyan, c.TagHoverCyan
	case Teal:
		return c.TagBackgroundTeal, c.TagColorTeal, c.TagBorderTeal, c.TagHoverTeal
	case Green:
		return c.TagBackgroundGreen, c.TagColorGreen, c.TagBorderGreen, c.TagHoverGreen
	case Purple:
		return c.TagBackgroundPurple, c.TagColorPurple, c.TagBorderPurple, c.TagHoverPurple
	case Magenta:
		return c.TagBackgroundMagenta, c.TagColorMagenta, c.TagBorderMagenta, c.TagHoverMagenta
	case Red:
		return c.TagBackgroundRed, c.TagColorRed, c.TagBorderRed, c.TagHoverRed
	case CoolGray:
		return c.TagBackgroundCoolGray, c.TagColorCoolGray, c.TagBorderCoolGray, c.TagHoverCoolGray
	case WarmGray:
		return c.TagBackgroundWarmGray, c.TagColorWarmGray, c.TagBorderWarmGray, c.TagHoverWarmGray
	default:
		return c.TagBackgroundGray, c.TagColorGray, c.TagBorderGray, c.TagHoverGray
	}
}

func (c *UI) Tag(text string, options ...TagOptions) ui.Element {
	o := one(options)
	h := float32(24)
	if o.Size == SM || o.Size == XS {
		h = 18
	} else if o.Size >= LG {
		h = 32
	}
	bg, fg, border, hover := c.tagColors(o.Color)
	item := ui.Row().BaseStyle(rowLayout, s.Gap(4), s.Width(s.Fit), s.Height(h), keep, s.Radius(h/2),
		s.TextColor(fg), s.PaddingX(8), s.Disabled(s.TextColor(c.TextDisabled), s.Background(c.Layer().Surface)))
	if o.Outline {
		item.Style(s.BorderColor(border), s.BorderWidth(1))
	} else {
		item.Style(s.Background(bg))
	}
	if o.OnDismiss != nil {
		item.Style(s.PaddingEnd(0))
	}
	return item.Children(func() {
		typ := Label01
		if h >= 32 {
			typ = BodyCompact01
		}
		ui.Text(text).Style(typ.Attr(), s.SingleLine(true))
		if o.OnDismiss != nil {
			label := c.Labels.Remove + " " + text
			headless.Button(label).Style(s.Size(h), s.Radius(h/2), pointer, fast, s.Hover(s.Background(hover))).
				OnClick(o.OnDismiss).Children(func() { glyph(icons.Close, min(h-4, 16)) })
		}
	})
}

// Kind is a semantic notification or status type.
type Kind string

const (
	Info    Kind = "info"
	Success Kind = "success"
	Warning Kind = "warning"
	Error   Kind = "error"
)

func (c *UI) status(kind Kind) (icon *ui.SVG, color, bg s.Color) {
	switch kind {
	case Success:
		return icons.CheckmarkFilled, c.SupportSuccess, c.NotificationBackgroundSuccess
	case Warning:
		return icons.WarningAltFilled, c.SupportWarning, c.NotificationBackgroundWarning
	case Error:
		return icons.ErrorFilled, c.SupportError, c.NotificationBackgroundError
	default:
		return icons.InformationFilled, c.SupportInfo, c.NotificationBackgroundInfo
	}
}

// Status always includes a visible label and a symbol, in addition to color.
func (c *UI) Status(label string, kind Kind) ui.Element {
	icon, color, _ := c.status(kind)
	return ui.Row().Role(ui.RoleStatus).Label(label).BaseStyle(rowLayout, s.Gap(8), s.Width(s.Fit)).Children(func() {
		glyph(icon, 16).Style(s.TextColor(color))
		c.Text(label, BodyCompact01).Style(s.SingleLine(true))
	})
}

// Notification is an inline message. For dismissible messages pass an
// OnDismiss callback that hides or removes the message from the parent.
type Notification struct {
	Title, Message      string
	Kind                Kind
	Action              string
	OnAction, OnDismiss func()
}

func (c *UI) InlineNotification(n Notification) ui.Element {
	icon, accent, bg := c.status(n.Kind)
	role := ui.RoleStatus
	if n.Kind == Error || n.Kind == Warning {
		role = ui.RoleAlert
	}
	return ui.Row().Role(role).Label(n.Title).Description(n.Message).
		BaseStyle(rowLayout, s.Background(bg), s.Width(s.Fill), s.MinHeight(48), keep,
			s.BorderWidth(0, 0, 0, 3), s.BorderColor(accent), s.PaddingStart(16), s.Gap(12)).Children(func() {
		glyph(icon, 20).Style(s.TextColor(accent))
		ui.Row().Style(s.Align(s.Center), s.Grow(1), s.MinWidth(0), s.Wrap(true), s.Gap(8), s.GapY(2), s.PaddingY(12)).Children(func() {
			if n.Title != "" {
				c.Text(n.Title, Heading01)
			}
			if n.Message != "" {
				c.Text(n.Message, Body01)
			}
		})
		if n.Action != "" && n.OnAction != nil {
			c.Link(n.Action, "").OnClick(n.OnAction)
		}
		if n.OnDismiss != nil {
			c.quietAction(headless.Button(c.Labels.Close), 40).OnClick(n.OnDismiss).Children(func() { glyph(icons.Close, 16) })
		} else {
			ui.Box().Style(s.Width(4))
		}
	})
}

// ToastViewport styles the window's native toast stack. Mount it once at the
// start of a view, then use ui.Current().AddToast with Type set to "info",
// "success", "warning" or "error". Keyboard focus and hover pause timeouts.
func (c *UI) ToastViewport() {
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(s.Position(s.Absolute), s.Top(64), s.Right(16), s.Width(320), s.MaxWidth(s.Percent(90)), s.Gap(8))
	}, func(t ui.ToastParts) {
		icon, accent, bg := c.status(Kind(t.Type))
		t.Root.Style(s.Direction(s.Horizontal), s.Background(bg), s.BorderWidth(0, 0, 0, 3), s.BorderColor(accent), s.Width(s.Fill),
			s.Padding(8, 4, 12, 16), s.MinHeight(56), s.Gap(12), s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: c.Shadow}), headless.ToastMotion().Attr())
		glyph(icon, 20).Style(s.MarginTop(6), s.AlignSelf(s.Start), s.TextColor(accent))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4), s.PaddingTop(6)).Children(func() {
			c.Text(t.Title, Heading01)
			if t.Description != "" {
				c.Text(t.Description)
			}
			if t.Action != "" {
				t.ActionButton().Style(pointer, s.Width(s.Fit), s.PaddingY(6), s.TextColor(c.LinkPrimary), s.Hover(s.Underline(true))).
					Children(func() { ui.Text(t.Action).Style(BodyCompact01.Attr()) })
			}
		})
		c.quietAction(t.CloseButton().Label(c.Labels.Close), 32).Children(func() { glyph(icons.Close, 16) })
	})
}

// ProgressOptions controls the range and supporting text of a progress bar.
type ProgressOptions struct {
	Max              float64
	Helper           string
	Error            func() bool
	Small, HideValue bool
}

// ProgressBar displays 0…100 by default. Pass nil or math.NaN() for work
// of unknown duration. The bar clamps to its bounds without changing value.
func (c *UI) ProgressBar(value ui.Reader[float64], label string, options ...ProgressOptions) ui.Element {
	o := one(options)
	if o.Max <= 0 {
		o.Max = 100
	}
	h := float32(8)
	if o.Small {
		h = 4
	}
	bar := headless.Progress(value, label, headless.ProgressOptions{Max: o.Max})
	unknown := func() bool { return bar.Status() == headless.ProgressIndeterminate }
	failed := func() bool { return o.Error != nil && o.Error() }
	return bar.Root.BaseStyle(s.Width(s.Fill), s.Gap(8), keep).Children(func() {
		if label != "" || !o.HideValue {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				if label != "" {
					bar.Label(label).Style(Label01.Attr(), s.TextColor(c.TextSecondary))
				}
				ui.Box().Style(s.Grow(1))
				if !o.HideValue {
					bar.Value().Style(Code01.Attr(), s.TextColor(c.TextSecondary))
				}
				glyph(icons.CheckmarkFilled, 16).Style(s.TextColor(c.SupportSuccess)).Hidden(func() bool { return failed() || bar.Status() != headless.ProgressComplete })
				if o.Error != nil {
					glyph(icons.ErrorFilled, 16).Style(s.TextColor(c.SupportError)).Hidden(func() bool { return !failed() })
				}
			})
		}
		bar.Track().Style(s.Width(s.Fill), s.Height(h), s.Background(c.Layer().Accent), s.Overflow(s.Clip)).Children(func() {
			ui.Show(unknown, func() {
				ui.Box().Style(s.Size(s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
					phase := float32(.5)
					if !p.ReduceMotion() {
						p.AnimationFrame()
						phase = float32(p.Now().UnixMilli()%1400) / 1400
					}
					r.X += r.W * (phase*1.36 - .36)
					r.W *= .36
					p.Fill(r, c.Interactive, 0)
				})
			}, func() {
				bar.Indicator().Style(s.Height(h), s.Background(c.Interactive), s.When(failed, s.Background(c.SupportError)))
			})
		})
		if o.Helper != "" {
			ui.Text(o.Helper).Style(HelperText01.Attr(), s.TextColor(c.TextHelper), s.When(failed, s.TextColor(c.TextError)))
		}
	})
}

// Loading renders a Carbon circular loading indicator. Motion is local to
// the painting element and stops when hidden or reduced motion is requested.
func (c *UI) Loading(label string, size ...Size) ui.Element {
	d := one(size).height(SM, XS, XXL)
	if one(size) == XS {
		d = 16
	}
	return ui.Box().Role(ui.RoleProgress).Range(0, 1, -1).Label(or(label, c.Labels.Loading)).BaseStyle(s.Size(d), keep).
		Draw(func(p *ui.Painter, r ui.Rect) {
			w := max(float32(2), r.W*.075)
			p.Border(r, c.Layer().Accent, w, r.W/2)
			start := -math.Pi / 2
			if !p.ReduceMotion() {
				p.AnimationFrame()
				start += 2 * math.Pi * float64(p.Now().UnixMilli()%900) / 900
			}
			var arc ui.Path
			for i := 0; i <= 48; i++ {
				a := start + 1.46*math.Pi*float64(i)/48
				x, y := r.X+r.W/2+float32(math.Cos(a))*(r.W-w)/2, r.Y+r.H/2+float32(math.Sin(a))*(r.H-w)/2
				if i == 0 {
					arc.MoveTo(x, y)
				} else {
					arc.LineTo(x, y)
				}
			}
			p.StrokePath(&arc, w, c.Interactive)
		})
}

// Skeleton renders a loading placeholder. Set the width with Style.
// Put the busy state and an accessible loading label on its parent.
func (c *UI) Skeleton(height float32) ui.Element {
	return ui.Box().AccessHidden(true).BaseStyle(s.Width(s.Fill), s.Height(height), keep, s.Background(c.SkeletonBackground)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if p.ReduceMotion() {
				return
			}
			p.AnimationFrameRate(30)
			d := float32(.5 - .5*math.Cos(2*math.Pi*float64(p.Now().UnixMilli()%1800)/1800))
			r.W *= .2 + .8*d
			p.Fill(r, c.SkeletonElement.Alpha(.45), 0)
		})
}
