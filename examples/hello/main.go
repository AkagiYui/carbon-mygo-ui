// A minimal native MyGo application. Run with go run ./examples/hello.
package main

import (
	"log"
	"strings"

	carbon "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/fonts"
	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func view() {
	kit := carbon.New(carbon.System)
	kit.Labels = carbon.Chinese()
	kit.Apply()
	kit.ToastViewport()
	name := ui.NewSignal("")
	private := ui.NewSignal(true)
	result := ui.NewSignal("项目预览会显示在这里")
	submit := func() {
		if title := strings.TrimSpace(name.Peek()); title != "" {
			visibility := "公开"
			if private.Peek() {
				visibility = "私有"
			}
			result.Set(title + "  ·  " + visibility)
			ui.Current().AddToast(ui.Toast{Title: "已更新预览", Description: title, Type: "success"})
		}
	}
	ui.Column().Style(s.Size(s.Fill), s.Padding(32), s.Gap(24)).Children(func() {
		kit.Text("项目预览", carbon.Heading04)
		kit.TextInput(name, carbon.FieldOptions{Label: "项目名称", Placeholder: "例如，北极星", MaxLength: 60}).OnSubmit(submit)
		kit.Toggle(private, "私有访问")
		kit.Button("更新预览", carbon.ButtonOptions{Icon: icons.View}).Disabled(func() bool { return strings.TrimSpace(name.Get()) == "" }).OnClick(submit)
		kit.Text(result).Style(s.SingleLine(true)).TooltipTruncated()
	})
}

func main() {
	if err := fonts.Register(); err != nil {
		log.Fatal(err)
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Carbon · MyGo", Width: 480, Height: 412, MinWidth: 340, MinHeight: 380, Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
