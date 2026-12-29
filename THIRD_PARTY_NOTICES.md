# 第三方资源与依赖

本项目是 Carbon 设计语言的独立 MyGo 实现。下列说明只适用于各自的第三方材料。

## IBM Carbon

- [Carbon Design System](https://github.com/carbon-design-system/carbon) 的设计令牌和图标依据 [Apache License 2.0](third_party/Carbon-LICENSE) 提供。项目中保存了许可全文。
- [@carbon/themes 11.88.0](https://www.npmjs.com/package/@carbon/themes/v/11.88.0) 的四套主题颜色与部分组件颜色由 `tools/tokens` 转为 Go 字段及颜色数据，见 [tokens_gen.go](tokens_gen.go)。
- [@carbon/icons 11.94.0](https://www.npmjs.com/package/@carbon/icons/v/11.94.0) 的一部分单色图标由 `tools/icons` 从静态描述转换为内嵌 SVG，使用 MyGo 的图标着色机制，见 [icons_gen.go](icons/icons_gen.go)。
- 字号、行高、间距、断点和控件外观参考 [@carbon/type 11.73.0](https://www.npmjs.com/package/@carbon/type/v/11.73.0)、[@carbon/layout 11.65.0](https://www.npmjs.com/package/@carbon/layout/v/11.65.0) 与 [@carbon/styles 1.122.0](https://www.npmjs.com/package/@carbon/styles/v/1.122.0)。项目不包含这些包的 JavaScript 或 CSS 运行时。

## IBM Plex

[fonts](fonts/) 中的 TTF 文件来自 [IBM Plex v6.4.0](https://github.com/IBM/plex/tree/v6.4.0)。包括 IBM Plex Sans Light、Regular、SemiBold、Bold 和 IBM Plex Mono Regular。字体文件未修改。

Copyright © 2017 IBM Corp. with Reserved Font Name "Plex". [SIL Open Font License 1.1](fonts/OFL.txt)。

## Go 模块

- [MyGo v1.0.0-beta.18](https://github.com/egoist/mygo/tree/v1.0.0-beta.18) 提供原生 UI、绘制与测试框架，见 [MIT 许可](third_party/MyGo-LICENSE)。
- [MyGoUI v0.6.0](https://github.com/Cyenoch/mygoui/tree/v0.6.0) 的 `headless` 包提供控件行为，见 [MIT 许可](third_party/MyGoUI-LICENSE)。

Go 依赖由 [go.mod](go.mod) 与 [go.sum](go.sum) 管理，未将依赖源代码复制到此目录。不同目标平台及构建选项会引入不同的间接依赖。可在目标平台上通过 `go list -deps ./cmd/gallery` 查看实际编译的包。
