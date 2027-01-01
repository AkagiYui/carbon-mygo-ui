# Carbon for MyGo

[在线演示](https://akagiyui.github.io/carbon-mygo-ui/) · [English](README.en.md) · [Go API](https://pkg.go.dev/github.com/AkagiYui/carbon-mygo-ui) · [v0.1.0](https://github.com/AkagiYui/carbon-mygo-ui/releases/tag/v0.1.0) · [Apache-2.0](LICENSE)

用 Go 编写的 [Carbon Design System](https://carbondesignsystem.com/) 原生组件库，面向 [MyGo](https://mygo.run/) 桌面应用。控件使用 MyGo 的视图、信号、字体和绘制接口，交互基础来自 [MyGoUI Headless](https://github.com/Cyenoch/mygoui/tree/main/headless)。运行时不需要 Node.js、CSS 或 WebView。

这是独立的社区实现。它覆盖常用的 Carbon 11 组件和交互，不承诺与 React 包的所有变体或 API 完全一致。

![浅色主题下的组件目录](docs/gallery-white.png)

[查看深色主题](docs/gallery-gray100.png) · [组件与交互](docs/components.md) · [主题、图标与资源更新](docs/tokens.md) · [第三方声明](THIRD_PARTY_NOTICES.md)

## 快速开始

需要 Go 1.27.3 或更高版本。当前使用 `github.com/egoist/mygo v1.0.0-beta.18` 和 `github.com/Cyenoch/mygoui v0.6.0`。首次构建由 Go 下载模块。

在已有 Go 模块中安装组件库。

```sh
go get github.com/AkagiYui/carbon-mygo-ui@v0.1.0
```

直接体验 17 页原生示例，无需克隆仓库。

```sh
go run github.com/AkagiYui/carbon-mygo-ui/cmd/gallery@v0.1.0
```

在仓库根目录运行 `go run ./cmd/gallery` 可打开桌面示例。[浏览器版](https://akagiyui.github.io/carbon-mygo-ui/)由同一份 Go 代码编译成 WebAssembly。在本地运行 `bash web/build.sh`，再用静态 HTTP 服务器提供 `dist/web/` 目录即可预览。

- 右上角可切换 White、Gray 10、Gray 90 和 Gray 100。左上角菜单可以收起侧栏。
- 从左侧搜索组件，点 **View code** 查看当前示例的 Go 函数。点图标复制 Go 标识符，点色块复制十六进制颜色。
- 首页的表格可搜索、排序、跨页选择、新增和删除。所有数据都保存在当前窗口中。
- `go run ./examples/hello` 打开中文最小示例。`go run ./cmd/gallery -page dates -theme g90` 可以直接进入指定页面。

## 创建应用

新项目可以在空目录中初始化模块并安装依赖。已有项目可直接使用上面的安装命令。

```sh
go mod init example.com/carbon-demo
go get github.com/AkagiYui/carbon-mygo-ui@v0.1.0
```

将下面的代码放入一个独立程序的 `main.go`，然后执行 `go mod tidy` 和 `go run .`。已有 MyGo 程序只需要在自己的窗口里调用 `view`，并在启动时注册一次字体。

```go
package main

import (
    "log"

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

    name := ui.NewSignal("")
    ui.Column().Style(s.Size(s.Fill), s.Padding(32), s.Gap(16)).Children(func() {
        kit.Text("工作区", carbon.Heading04)
        kit.TextInput(name, carbon.FieldOptions{Label: "名称", Placeholder: "输入名称"})
        kit.Button("清空", carbon.ButtonOptions{Icon: icons.Close}).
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

`fonts` 是可选子包，内嵌 IBM Plex Sans 和 Mono。项目可以自行提供这两种字体。中文字形依赖目标系统的字体回退。`carbon.Chinese()` 切换控件的辅助文案，应用标题、表单标签和正文由调用方提供。

## 组件索引

| 场景 | 主要 API |
| --- | --- |
| 主题、排版和栅格 | `Colors`、`Apply`、`Scope`、`Next`、`Text`、`Grid`、`AutoGrid`、`Divider` |
| 操作 | `Button`、`IconButton`、`Link`、`Tooltip`、`MenuButton`、`OverflowMenu` |
| 表单和文件 | `Form`、`Fieldset`、`TextInput`、`TextArea`、`PasswordInput`、`Search`、`NumberInput`、`FileUploader` |
| 选择 | `Checkbox`、`TriStateCheckbox`、`RadioGroup`、`Toggle`、`Select`、`MultiSelect`、`ComboBox`、`Slider` |
| 日期和时间 | `Calendar`、`RangeCalendar`、`DatePicker`、`DateRangePicker`、`TimePicker` |
| 导航 | `Header`、`SideNav`、`Breadcrumb`、`Tabs`、`ContentSwitcher`、`Accordion`、`ProgressIndicator` |
| 数据和列表 | `DataTable`、`Pagination`、`List`、`ContainedList`、`StructuredList`、`TreeView` |
| 浮层和反馈 | `Modal`、`Popover`、`Toggletip`、`AILabel`、`Tag`、`Status`、`InlineNotification`、`ToastViewport` |
| 进度 | `ProgressBar`、`Loading`、`InlineLoading`、`Skeleton` |
| 内容 | `Tile`、`ClickableTile`、`SelectableTile`、`ExpandableTile`、`CodeSnippet` |

所有组件在当前 MyGo 父节点上创建。状态放在业务侧的 `ui.Signal` 或 `ui.Set` 中。响应式属性里用 `Get()`，事件处理函数里用 `Peek()` 读快照。完整例子见 [samples.go](internal/gallery/samples.go) 和 [可编辑表格](internal/gallery/services.go)。

## 本地开发

跨仓库联调可以在使用方模块中临时执行 `go mod edit -replace=github.com/AkagiYui/carbon-mygo-ui=../carbon-mygo-ui`。恢复发布版本时运行 `go mod edit -dropreplace=github.com/AkagiYui/carbon-mygo-ui` 和 `go mod tidy`。

## 验证与预览

```sh
go mod tidy -diff
go mod verify
go test ./...
go test -race ./...
go vet ./...
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.18 vet .
go build ./...
go run ./cmd/gallery -theme white -png preview.png
go run ./cmd/gallery -page table -width 390 -height 844 -theme g100 -png narrow.png
```

`-png` 通过 `ui.NewTester` 绘制同一个 Go 视图，可用于无界面环境。测试覆盖主题切换、宽窄窗口、键盘、表单、原生拖放事件、日期选择、弹层焦点、剪贴板以及表格选择等场景。文件选择测试注入模拟的选择器，桌面示例接入 `mygo.Dialog.Open`。

当前在 macOS arm64 上运行测试并验证了原生窗口启动。Windows 和 Linux 仅做了 amd64 交叉编译。MyGo 仍处于 beta 阶段，升级依赖时建议重新运行上述检查。

## 许可

项目代码按 [Apache License 2.0](LICENSE) 发布，详见 [NOTICE](NOTICE)。Carbon 设计令牌和图标、IBM Plex 字体及 Go 依赖的来源和许可证见[第三方声明](THIRD_PARTY_NOTICES.md)。分发包含 `fonts` 字体的应用时，请随应用提供 [IBM Plex 的版权和 OFL 1.1 许可](fonts/OFL.txt)。
