package carbon

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	Sans = "IBM Plex Sans"
	Mono = "IBM Plex Mono"
)

// The Carbon 2× spacing scale, in DIPs.
const (
	Space01 = 2
	Space02 = 4
	Space03 = 8
	Space04 = 12
	Space05 = 16
	Space06 = 24
	Space07 = 32
	Space08 = 40
	Space09 = 48
	Space10 = 64
	Space11 = 80
	Space12 = 96
	Space13 = 160
)

// Size follows the Carbon size scale. The zero value selects the control's
// default size. Controls only support the subset appropriate to them.
type Size uint8

const (
	Default Size = iota
	XS
	SM
	MD
	LG
	XL
	XXL
)

func (z Size) height(fallback, minSize, maxSize Size) float32 {
	z = max(minSize, min(maxSize, or(z, fallback)))
	return [...]float32{0, 24, 32, 40, 48, 64, 80}[z]
}

// TypeStyle is a fixed (productive) type token from @carbon/type.
type TypeStyle struct {
	Family               string
	Size, Line, Tracking float32
	Weight               s.Weight
}

func (t TypeStyle) Attr() s.Attr {
	if t.Size <= 0 {
		t = Body01
	}
	return s.Of(s.Font(t.Family), s.FontSize(t.Size), s.LineHeight(t.Line/t.Size), s.FontWeight(t.Weight), s.LetterSpacing(t.Tracking))
}

// The named presets are read-only by convention. Copy a preset to adjust it.
var (
	Label01          = TypeStyle{Sans, 12, 16, .32, s.Regular}
	Label02          = TypeStyle{Sans, 14, 18, .16, s.Regular}
	HelperText01     = Label01
	HelperText02     = Label02
	BodyCompact01    = TypeStyle{Sans, 14, 18, .16, s.Regular}
	BodyCompact02    = TypeStyle{Sans, 16, 22, 0, s.Regular}
	Body01           = TypeStyle{Sans, 14, 20, .16, s.Regular}
	Body02           = TypeStyle{Sans, 16, 24, 0, s.Regular}
	Code01           = TypeStyle{Mono, 12, 16, .32, s.Regular}
	Code02           = TypeStyle{Mono, 14, 20, .32, s.Regular}
	HeadingCompact01 = TypeStyle{Sans, 14, 18, .16, s.Semibold}
	HeadingCompact02 = TypeStyle{Sans, 16, 22, 0, s.Semibold}
	Heading01        = TypeStyle{Sans, 14, 20, .16, s.Semibold}
	Heading02        = TypeStyle{Sans, 16, 24, 0, s.Semibold}
	Heading03        = TypeStyle{Sans, 20, 28, 0, s.Regular}
	Heading04        = TypeStyle{Sans, 28, 36, 0, s.Regular}
	Heading05        = TypeStyle{Sans, 32, 40, 0, s.Regular}
	Heading06        = TypeStyle{Sans, 42, 50, 0, s.Light}
	Heading07        = TypeStyle{Sans, 54, 64, 0, s.Light}
)

// Text accepts plain strings, signals, memos and computed labels.
func (c *UI) Text[V ui.StringValue](text V, style ...TypeStyle) ui.Element {
	return ui.Text(text).BaseStyle(one(style).Attr(), s.TextColor(c.TextPrimary), s.Disabled(s.TextColor(c.TextDisabled)))
}

// Divider draws a one-pixel horizontal rule.
func (c *UI) Divider() ui.Element {
	return ui.Box().Role(ui.RoleSeparator).BaseStyle(s.Height(1), s.Width(s.Fill), s.NoShrink(true), s.Background(c.Layer().Border))
}
