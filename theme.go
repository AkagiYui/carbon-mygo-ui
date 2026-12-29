package carbon

import (
	"fmt"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Theme identifies a Carbon 11 core theme. System pairs White with Gray100.
type Theme uint8

const (
	White Theme = iota
	Gray10
	Gray90
	Gray100
	System
)

func (t Theme) String() string {
	switch t {
	case White:
		return "White"
	case Gray10:
		return "Gray 10"
	case Gray90:
		return "Gray 90"
	case Gray100:
		return "Gray 100"
	case System:
		return "System"
	default:
		return fmt.Sprintf("Theme(%d)", t)
	}
}

var palettes [5]struct {
	once   sync.Once
	tokens Tokens
}

// Colors returns a copy so customizing a theme never affects another window.
func Colors(t Theme) Tokens {
	if t > System {
		panic("carbon: unknown theme")
	}
	entry := &palettes[t]
	entry.once.Do(func() {
		entry.tokens = generatedTokens(func(w, g10, g90, g100 string) s.Color {
			if t == System {
				if w == g100 {
					return s.Hex(w)
				}
				return s.LightDark(s.Hex(w), s.Hex(g100))
			}
			return s.Hex([4]string{w, g10, g90, g100}[t])
		})
	})
	return entry.tokens
}

// UI is a local style context. It holds no form state and can be reused
// across views. Customize tokens and Labels before mounting.
type UI struct {
	*Tokens
	Labels Labels
	theme  Theme
	level  int
}

// New prepares an independent Carbon UI. This does not change the window.
func New(theme Theme) *UI {
	tokens := Colors(theme)
	return &UI{Tokens: &tokens, theme: theme, Labels: English()}
}

// Theme returns the theme passed to New.
func (c *UI) Theme() Theme { return c.theme }

// Layer is the palette for a container at one of Carbon's three depths.
// Canvas is the current surface. Surface and Field are placed on that canvas.
type Layer struct {
	Canvas, Surface, Hover, Active, Selected, SelectedHover s.Color
	Accent, AccentHover, AccentActive, Field, FieldHover    s.Color
	Border, BorderStrong, BorderTile                        s.Color
}

// Layer returns resolved contextual colors, including the border on the
// current canvas. The border index starts at 00, the layer index at 01.
func (c *UI) Layer() Layer {
	switch c.level {
	case 0:
		return Layer{c.Background, c.Layer01, c.LayerHover01, c.LayerActive01, c.LayerSelected01, c.LayerSelectedHover01,
			c.LayerAccent01, c.LayerAccentHover01, c.LayerAccentActive01, c.Field01, c.FieldHover01, c.BorderSubtle00, c.BorderStrong01, c.BorderTile01}
	case 1:
		return Layer{c.Layer01, c.Layer02, c.LayerHover02, c.LayerActive02, c.LayerSelected02, c.LayerSelectedHover02,
			c.LayerAccent02, c.LayerAccentHover02, c.LayerAccentActive02, c.Field02, c.FieldHover02, c.BorderSubtle01, c.BorderStrong02, c.BorderTile02}
	default:
		canvas, border := c.Layer02, c.BorderSubtle02
		if c.level >= 3 {
			canvas, border = c.Layer03, c.BorderSubtle03
		}
		return Layer{canvas, c.Layer03, c.LayerHover03, c.LayerActive03, c.LayerSelected03, c.LayerSelectedHover03,
			c.LayerAccent03, c.LayerAccentHover03, c.LayerAccentActive03, c.Field03, c.FieldHover03, border, c.BorderStrong03, c.BorderTile03}
	}
}

// Next returns the UI for children of a tile, dialog or other filled surface.
// Carbon provides three layer levels. Further nesting stays at level three.
func (c *UI) Next() *UI {
	next := *c
	next.level = min(c.level+1, 3)
	return &next
}

func (c *UI) native(dark bool) *ui.Theme {
	t := ui.LightTheme()
	if dark {
		t = ui.DarkTheme()
	}
	l := c.Layer()
	t.Font = Sans
	t.FontSize = 14
	t.Spacing = 4
	t.Radius = 0
	t.Background = l.Canvas
	t.Surface = l.Surface
	t.SurfaceHover = l.Hover
	t.SurfacePressed = l.Active
	t.Border = l.Border
	t.BorderStrong = l.BorderStrong
	t.Text = c.TextPrimary
	t.TextMuted = c.TextSecondary
	t.Accent = c.ButtonPrimary
	t.AccentHover = c.ButtonPrimaryHover
	t.AccentPressed = c.ButtonPrimaryActive
	t.InactiveAccent = s.Color{}
	t.AccentText = c.TextOnColor
	t.Focus = c.Focus
	t.FocusRingWidth = 2
	t.FocusRingOffset = -2
	t.Selection = c.Highlight
	t.Success = c.SupportSuccess
	t.Warning = c.SupportWarning
	t.Danger = c.SupportError
	t.Inverse = c.BackgroundInverse
	t.InverseText = c.TextInverse
	t.Scrollbar = c.IconSecondary.Alpha(.65)
	t.DisableAutoDimming = true
	return t
}

// Apply installs Carbon defaults for the current window. Call once inside
// its view. System tracks appearance changes without remounting controls.
func (c *UI) Apply() {
	ctx := ui.Current()
	if c.theme == System {
		ctx.SetThemes(c.native(false), c.native(true))
	} else {
		ctx.SetTheme(c.native(c.theme == Gray90 || c.theme == Gray100))
	}
}

// Scope adds a themed column for a subtree, leaving the window and siblings
// alone. Popups opened inside the column inherit its theme.
func (c *UI) Scope(children func()) ui.Element {
	if c.theme != System {
		return ui.Themed(c.native(c.theme == Gray90 || c.theme == Gray100)).Children(children)
	}
	ctx := ui.Current()
	light, dark := c.native(false), c.native(true)
	return ui.Themed(func() *ui.Theme {
		if ctx.Theme().Dark {
			return dark
		}
		return light
	}).Children(children)
}

// Labels holds auxiliary strings used by the built-in controls. User-facing
// application content (e.g. the label of an input) is always supplied by callers.
type Labels struct {
	Close, Clear, ShowPassword, HidePassword, Increase, Decrease            string
	Copy, Copied, CopyFailed, Remove, Previous, Next, SelectPage, SelectRow string
	Cancel, Confirm, Empty, Loading, More, All, Page, Of, ItemsPerPage      string
	PreviousMonth, NextMonth, ChooseDate, ChooseRange                       string
	Submit, BrowseFiles, DropFiles, TooManyFiles                            string
}

func English() Labels {
	return Labels{
		Submit: "Submit", BrowseFiles: "Drag files here or click to browse", DropFiles: "Drop files here", TooManyFiles: "Too many files",
		Close: "Close", Clear: "Clear", ShowPassword: "Show password", HidePassword: "Hide password", Increase: "Increase", Decrease: "Decrease",
		PreviousMonth: "Previous month", NextMonth: "Next month", ChooseDate: "Choose a date", ChooseRange: "Choose dates",
		Copy: "Copy", Copied: "Copied", CopyFailed: "Copy failed", Remove: "Remove", Previous: "Previous page", Next: "Next page", SelectPage: "Select page", SelectRow: "Select row",
		Cancel: "Cancel", Confirm: "Confirm", Empty: "No results", Loading: "Loading", More: "More actions", All: "Select all rows on this page", Page: "Page", Of: "of", ItemsPerPage: "Items per page",
	}
}

func Chinese() Labels {
	return Labels{
		Submit: "提交", BrowseFiles: "拖入文件或点击选择", DropFiles: "将文件拖到此处", TooManyFiles: "文件数量超出限制",
		Close: "关闭", Clear: "清除", ShowPassword: "显示密码", HidePassword: "隐藏密码", Increase: "增加", Decrease: "减少",
		PreviousMonth: "上个月", NextMonth: "下个月", ChooseDate: "选择日期", ChooseRange: "选择日期范围",
		Copy: "复制", Copied: "已复制", CopyFailed: "复制失败", Remove: "移除", Previous: "上一页", Next: "下一页", SelectPage: "选择页码", SelectRow: "选择行",
		Cancel: "取消", Confirm: "确认", Empty: "暂无结果", Loading: "加载中", More: "更多操作", All: "选择本页所有行", Page: "页码", Of: "/", ItemsPerPage: "每页条数",
	}
}

// one accepts optional options while detecting accidental multiple arguments.
func one[T any](opts []T) T {
	if len(opts) > 1 {
		panic("carbon: expected at most one options value")
	}
	if len(opts) == 1 {
		return opts[0]
	}
	var t T
	return t
}

func or[T comparable](v, fallback T) T {
	var zero T
	if v == zero {
		return fallback
	}
	return v
}
