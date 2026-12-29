# 主题、图标与资源更新

## 主题与局部样式

`c.New(c.White)`、`c.New(c.Gray10)`、`c.New(c.Gray90)`、`c.New(c.Gray100)` 返回独立的样式上下文。`c.New(c.System)` 随系统外观在 White 和 Gray 100 间切换，控件可以保持输入状态与焦点。`kit.Apply()` 在当前窗口内安装默认字体、颜色、间距和焦点样式。

```go
kit := c.New(c.White)
kit.Apply()
kit.Tile(func(layer *c.UI) {
    layer.Text("Layer 01", c.Heading02)
    layer.TextInput(ui.NewSignal(""), c.FieldOptions{Label: "Field 02"})
})

dark := c.New(c.Gray100)
dark.Scope(func() {
    dark.Text("局部深色", c.Heading02)
}).Style(s.Background(dark.Background), s.Padding(16))
```

`kit.Layer()` 给出当前画布、下一层背景、字段和边框颜色。`kit.Next()` 返回下一层上下文，最多到第三级。`Tile`、`Modal` 和 `Popover` 会把嵌套控件所需的上下文传给回调。可以在挂载前改写独立实例的颜色，例如 `kit.ButtonPrimary`。同一实例的不同深度共享一份令牌。

### 覆盖组件默认样式

组件通过 MyGo 的 `BaseStyle` 提供可覆盖的默认外观。调用方在返回的控件上串接 `.Style(...)`，也可以使用信号。显式设置按钮宽度时可以超过默认上限 320 DIP。字段的错误状态、容器响应式布局和原生控件内部行为仍由动态样式处理。

```go
width := ui.NewSignal(float32(360))
kit.Button("保存").Style(s.Width(width), s.Height(48)).OnClick(func() {
    width.Set(400)
})
```

`TextInput`、`TextArea` 和 `NumberInput` 返回编辑器，单独设置整个字段的宽度时可以在外面包一层 `ui.Column()`。应用层调用 `BaseStyle` 会重置控件布局。详见 [MyGo 自定义控件](https://mygo.run/zh/docs/ui/custom-widgets)。

## 设计资源

| 资源 | 来源 | 项目内入口 |
| --- | --- | --- |
| 每个主题 312 个语义色和组件色 | `@carbon/themes` 11.88.0 | [Tokens](../tokens_gen.go) |
| 常用图标 102 个 | `@carbon/icons` 11.94.0 | [icons](../icons/icons_gen.go) |
| 字体样式 | `@carbon/type` 11.73.0 | [typography.go](../typography.go) |
| 间距与断点 | `@carbon/layout` 11.65.0 | [grid.go](../grid.go) |
| 组件尺寸与状态 | `@carbon/styles` 1.122.0 | 各组件 Go 源码 |

颜色生成器提取四个主题文件中的静态颜色以及 button、content-switcher、notification、status 和 tag 的组件令牌。`rgba` 转为八位十六进制 RGBA，透明度按最近的 8 位整数舍入。生成器不执行 npm 包中的脚本。`System` 使用 MyGo 的 `style.LightDark` 颜色对，读取实际像素值时应通过当前主题解析颜色。

`Space01` 到 `Space13` 分别为 2、4、8、12、16、24、32、40、48、64、80、96、160 DIP。`kit.Grid` 根据自身宽度响应式排版，宽度小于 672 时使用 4 列，672 到 1055 使用 8 列，1056 以上使用 16 列。`Span` 中为零的值表示占满该断点的所有列。`c.AutoGrid` 适合根据可用宽度自动换列的图标或磁贴。

## 更新生成文件

项目已包含生成结果。只有升级资源或增加图标时需要 npm。下面在独立临时目录里安装指定版本，再从模块根目录运行 Go 生成器。

```sh
assets="$(mktemp -d)"
npm install --prefix "$assets" --ignore-scripts --no-audit --no-fund \
  @carbon/themes@11.88.0 @carbon/icons@11.94.0
go run ./tools/tokens -dir "$assets/node_modules/@carbon/themes"
go run ./tools/icons -dir "$assets/node_modules/@carbon/icons"
go test ./...
```

图标列表在 [tools/icons/main.go](../tools/icons/main.go) 的 `names` 中。名称使用 Carbon 原名，例如 `arrow--right`。生成器读取对应的 `es/<name>/16.js` 静态描述，保留 viewBox，生成可直接用于 `ui.Icon` 的 `*ui.SVG`。`icons.All()` 返回按名称排列的清单。

只验证可重复性时给生成器传入 `-out`，再与仓库里的文件比较。资源升级后请核对新增和移除的令牌、排版、图标渲染、许可证与[第三方声明](../THIRD_PARTY_NOTICES.md)。

## 截图

```sh
go run ./cmd/gallery -width 1360 -height 920 -theme white -png docs/gallery-white.png
go run ./cmd/gallery -width 1360 -height 920 -theme g100 -png docs/gallery-gray100.png
```

主题参数支持 `white`、`g10`、`g90`、`g100`。`-page` 可选值为 `overview`、`start`、`colors`、`type`、`icons`、`layout`、`buttons`、`inputs`、`choices`、`dates`、`forms`、`navigation`、`table`、`lists`、`feedback`、`overlays`、`tiles`。
