package carbon

import (
	"path/filepath"
	"slices"

	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileUploaderOptions configures local file selection. Browse is optional
// and runs on a worker goroutine. It can call mygo.Dialog.Open. Return nil,
// nil for cancellation. Validate runs on the UI thread, once per new path,
// and should return a short error message or an empty string.
// MaxFiles == 1 replaces the old file. Zero permits multiple files.
type FileUploaderOptions struct {
	Label, Helper, Prompt string
	MaxFiles              int
	Browse                func() ([]string, error)
	Validate              func(path string) string
	DisabledWhen          func() bool
}

// The worker only invokes the picker and dispatches its result. Access to
// the element and signals stays in finish, on the window's UI thread.
func browseFiles(browse func() ([]string, error), post func(func()), finish func([]string, error)) {
	paths, err := browse()
	post(func() { finish(paths, err) })
}

// FileUploader accepts system file drops and an optional native picker.
// Only file paths are stored. No files are opened, copied or transmitted.
// Selection changes are atomic: a rejected batch leaves the old list intact.
func (c *UI) FileUploader(files *ui.Signal[[]string], o FileUploaderOptions) ui.Element {
	ctx := ui.Current()
	pending := ui.NewSignal(false)
	message := ui.NewSignal("")
	disabled := func() bool { return o.DisabledWhen != nil && o.DisabledWhen() }
	blocked := func() bool { return disabled() || pending.Get() }
	prompt := or(o.Prompt, c.Labels.DropFiles)
	if o.Prompt == "" && o.Browse != nil {
		prompt = c.Labels.BrowseFiles
	}
	label := or(o.Label, prompt)
	root := ui.Column().Role(ui.RoleGroup).Label(label).BaseStyle(s.Width(s.Fill), s.Gap(8), s.MinWidth(0), keep)
	receive := func(paths []string, err error) {
		if !root.Valid() || ui.Untrack(blocked) {
			return
		}
		if err != nil {
			message.Set(err.Error())
			return
		}
		if len(paths) == 0 {
			return
		}
		next := slices.Clone(files.Peek())
		if o.MaxFiles == 1 {
			next = nil
		}
		for _, path := range paths {
			if path == "" || slices.Contains(next, path) {
				continue
			}
			if o.Validate != nil {
				if problem := o.Validate(path); problem != "" {
					message.Set(problem)
					return
				}
			}
			next = append(next, path)
		}
		if o.MaxFiles > 0 && len(next) > o.MaxFiles {
			message.Set(c.Labels.TooManyFiles)
			return
		}
		if len(next) == 0 {
			return
		}
		message.Set("")
		files.Set(next)
	}
	return root.Children(func() {
		if o.Label != "" {
			c.Text(o.Label, Heading01)
		}
		if o.Helper != "" {
			c.Text(o.Helper, BodyCompact01).Style(s.TextColor(c.TextSecondary))
		}
		var target ui.Element
		if o.Browse != nil {
			finish := func(paths []string, err error) {
				if !root.Valid() {
					return
				}
				pending.Set(false)
				receive(paths, err)
			}
			target = headless.Button(prompt).Style(pointer).OnClick(func() {
				if ui.Untrack(blocked) {
					return
				}
				pending.Set(true)
				go browseFiles(o.Browse, ctx.Post, finish)
			})
		} else {
			target = ui.Row().Label(prompt)
		}
		preview := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
		over := headless.FileDropZone(target, preview, receive)
		target.Disabled(blocked).Style(s.Width(s.Fill), s.MinHeight(96), s.Padding(16), s.Gap(12), s.Align(s.Start), s.Justify(s.Start),
			s.TextColor(c.LinkPrimary), s.Hover(s.Background(c.BackgroundHover)), s.When(over, s.Background(c.Highlight)),
			s.Disabled(s.TextColor(c.TextDisabled))).DrawOver(func(p *ui.Painter, r ui.Rect) {
			line := c.Layer().BorderStrong
			if p.Disabled() {
				line = c.BorderDisabled
			}
			p.StrokeDashed(r, line, 0, 1)
		}).Children(func() {
			ui.Text(prompt).Style(Body01.Attr(), s.Grow(1), s.MinWidth(0))
			ui.Show(pending, func() { c.Loading(c.Labels.Loading, XS) }, func() { glyph(icons.Upload, 16) })
		})
		c.Text(message, HelperText01).Role(ui.RoleAlert).Style(s.TextColor(c.TextError)).Hidden(func() bool { return message.Get() == "" })
		ui.For(files, func(path string) string { return path }, func(path string) {
			name := filepath.Base(path)
			ui.Row().Style(s.Width(s.Fill), s.MinHeight(40), s.Align(s.Center), s.Gap(8), s.PaddingLeft(16), s.Background(c.Layer().Surface)).Children(func() {
				c.Text(name, HeadingCompact01).Style(s.Grow(1), s.SingleLine(true)).TooltipTruncated()
				button := c.quietAction(headless.Button(c.Labels.Remove+" "+name), 40).Disabled(blocked).OnClick(func() {
					next := slices.DeleteFunc(slices.Clone(files.Peek()), func(value string) bool { return value == path })
					files.Set(next)
					message.Set("")
				})
				button.Children(func() { glyph(icons.Close, 16) })
			})
		})
	})
}
