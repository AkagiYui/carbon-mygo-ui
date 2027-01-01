# Carbon for MyGo

[Live demo](https://akagiyui.github.io/carbon-mygo-ui/) · [简体中文](README.md) · [Go API](https://pkg.go.dev/github.com/AkagiYui/carbon-mygo-ui) · [Release notes](https://github.com/AkagiYui/carbon-mygo-ui/releases/tag/v0.1.0)

Build native [MyGo](https://mygo.run/) desktop interfaces with the [Carbon Design System](https://carbondesignsystem.com/). This independent community implementation uses Go, MyGo and [MyGoUI Headless](https://github.com/Cyenoch/mygoui/tree/v0.6.0/headless). It runs without a WebView, CSS or a JavaScript runtime.

![The native gallery in the White theme](docs/gallery-white.png)

[Gray 100 preview](docs/gallery-gray100.png) · [Component examples](internal/gallery/samples.go) · [Working application](examples/hello/main.go)

## Try the gallery

With Go 1.27.3 or later, run the following command from any directory.

```sh
go run github.com/AkagiYui/carbon-mygo-ui/cmd/gallery@v0.1.0
```

Search the 17 pages, try the interactive table, switch between four themes and open **View code** on a component example. The gallery stores its sample data in memory.

The [browser demo](https://akagiyui.github.io/carbon-mygo-ui/) compiles the same Go gallery to WebAssembly. To preview it locally, run `bash web/build.sh` from the repository root and serve `dist/web/` over HTTP.

## Use it in your project

In a Go module, install the library with the following command.

```sh
go get github.com/AkagiYui/carbon-mygo-ui@v0.1.0
```

This complete example can be saved as `main.go` and started with `go mod tidy` and `go run .`.

```go
package main

import (
    "log"

    carbon "github.com/AkagiYui/carbon-mygo-ui"
    "github.com/AkagiYui/carbon-mygo-ui/fonts"
    "github.com/egoist/mygo"
    s "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"
)

func view() {
    kit := carbon.New(carbon.System)
    kit.Apply()
    name := ui.NewSignal("")
    ui.Column().Style(s.Size(s.Fill), s.Padding(32), s.Gap(16)).Children(func() {
        kit.Text("Workspace", carbon.Heading04)
        kit.TextInput(name, carbon.FieldOptions{Label: "Name"})
        kit.Button("Clear").Style(s.Width(s.Fill)).
            Disabled(func() bool { return name.Get() == "" }).
            OnClick(func() { name.Set("") })
    })
}

func main() {
    if err := fonts.Register(); err != nil {
        log.Fatal(err)
    }
    mygo.App.WhenReady(func() {
        mygo.NewWindow(mygo.WindowOptions{
            Title: "Carbon for MyGo", Width: 460, Height: 320,
            Content: ui.View(view),
        })
    })
    if err := mygo.App.Run(); err != nil {
        log.Fatal(err)
    }
}
```

## Components and styling

- Use `White`, `Gray10`, `Gray90` or `Gray100` for a fixed theme. `System` follows the OS appearance. Call `Apply` inside the window view or use `Scope` to theme a subtree. Use the `*carbon.UI` passed to a tile or dialog to get the correct nested layer colors.
- Keep application state in signals. Read `Get()` inside reactive callbacks and `Peek()` in event handlers. Call `.Style(...)` to override widget defaults. Set `kit.Labels = carbon.Chinese()` before mounting to localize built-in helper text.
- Explore forms, date and time selection, accessible dialogs, notifications, lists, navigation and the [sortable data table](internal/gallery/services.go). The table filters and sorts in memory. Use separate pagination with server-side data for large collections.
- Each theme includes 312 static colors. The [icons package](icons) contains 102 Carbon icons. Import [fonts](fonts) only if you want to embed IBM Plex Sans and Mono.

## Development

The module targets MyGo `v1.0.0-beta.18` and MyGoUI `v0.6.0`. To run from a checkout, use `go run ./cmd/gallery` or `go run ./examples/hello`.

```sh
go mod tidy -diff
go mod verify
go test -race ./...
go vet ./...
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.18 vet .
go run ./cmd/gallery -theme g100 -page table -png preview.png
```

The PNG command renders through MyGo's test host without opening a window. MyGo is in beta. Check application behavior when upgrading it. This project implements a subset of Carbon 11 and has its own Go API.

## License

The project is licensed under [Apache-2.0](LICENSE). See [NOTICE](NOTICE) and [third-party notices](THIRD_PARTY_NOTICES.md). Distributions that bundle the optional IBM Plex fonts should include their [copyright notice and SIL Open Font License](fonts/OFL.txt).
