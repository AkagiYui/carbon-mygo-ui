# 组件与交互

每个例子假设在 MyGo 的视图函数内运行，`c` 为根包别名，`kit := c.New(c.White)` 已经执行了 `kit.Apply()`。更多可运行的代码在 [展示程序](../internal/gallery/samples.go)。

## 状态与生命周期

- `kit` 是样式上下文。应用持有字段值、选中项、展开状态和业务数据。需要跨页面保留的状态放在 `ui.Show` 或 `ui.DynamicOn` 的外部。
- `kit.Apply()` 改变当前窗口。`kit.Scope(func(){ ... })` 只为该子树设置 MyGo 主题。子树中的 Carbon 控件也应通过同一个 `kit` 创建。
- 需要改变界面时，使用响应式属性或信号。耗时任务放到后台，将结果通过在 UI 线程中保存的 `ctx := ui.Current()` 的 `ctx.Post` 送回 UI 线程。
- `XS`、`SM`、`MD`、`LG`、`XL`、`XXL` 是 24、32、40、48、64、80 DIP 的标准高度。控件按其支持范围选择，标签和开关有自己的尺寸表。

## 表单

`FieldOptions` 的 `Error`、`Warning` 返回空字符串代表当前没有该信息。错误优先于警告，警告优先于辅助文案。`HideLabel` 隐藏视觉标签，仍应传入有意义的 `Label`。`ReadOnly` 保留只读语义，`DisabledWhen` 支持动态禁用。

```go
name := ui.NewSignal("")
kit.Form(c.FormOptions{
    Label: "项目",
    SubmitText: "保存",
    CanSubmit: func() bool { return strings.TrimSpace(name.Get()) != "" },
    OnSubmit: func() { log.Println("保存", name.Peek()) },
}, func(submit func()) {
    kit.TextInput(name, c.FieldOptions{
        Label: "名称", MaxLength: 64,
        Error: func() string {
            if strings.TrimSpace(name.Get()) == "" { return "名称不能为空" }
            return ""
        },
    }).OnSubmit(submit)
})
```

`Form` 把提交函数交给内容回调。将它绑定到输入框的 `OnSubmit`，回车和提交按钮就使用同一套校验。异步提交期间把 `Busy` 绑定到业务信号。错误提示本身不会阻止提交，需要设置 `CanSubmit`。

`FileUploader` 接受本地路径信号，支持多选、移除、拖放、选择数量限制和调用方校验。同一批文件中任一项校验失败就保留原列表。`Browse` 在后台运行，可以调用 `mygo.Dialog.Open`。省略 `Browse` 时只接收拖放。选择器不负责网络传输，文件读取、上传、服务端校验和重试都由业务代码完成。

## 选择、日期和导航

- `Select` 和 `ComboBox` 允许合法的零值。想显示占位符时，将初值设为选项之外的值。`Choice.Value` 需要唯一。多选使用 `ui.NewSignalFunc([]string{}, slices.Equal[[]string])`，外部更新时提供新切片。
- `Search` 可用 Escape 清空。`RadioGroup` 用方向键切换。`Tabs` 和 `ContentSwitcher` 的当前索引从 0 开始。`Tabs` 的隐藏内容保留状态，手动组合标签和内容时可省略 `Tab.Content`。
- 日期弹层使用方向键移动，Page Up / Page Down 切换月份，Enter 或空格确认，Escape 取消。`CalendarOptions.DisabledDay` 收到 UTC 零点表示的日历日期。区间检查两个端点。`TimePicker` 使用 MyGo 的本地化时间输入段。
- `ProgressIndicator` 用从零开始的步骤索引，索引等于步骤数表示全部完成。要支持直接跳步，可用 `OnSelect` 在业务层判断是否允许。
- `TreeView` 使用原生虚拟列表。每一项的键在整棵树中都要唯一，叶子的 `Children` 返回 `nil`，空目录可返回非 nil 的空切片。

## 表格

```go
type server struct { ID, Name, Zone string }
rows := ui.NewSignalFunc([]server{
    {"srv-1", "API", "Dallas"},
    {"srv-2", "Worker", "Tokyo"},
}, slices.Equal[[]server])
query := ui.NewSignal("")
selected := ui.NewSet[string]()
kit.Search(query, c.FieldOptions{Label: "筛选服务器", HideLabel: true, Placeholder: "搜索"})
kit.DataTable(c.TableOptions[server]{
    Label: "服务器", Rows: rows.Get,
    Key: func(r server) string { return r.ID },
    RowLabel: func(r server) string { return r.Name },
    Query: query, Selected: selected, PageSize: 10,
    Columns: []c.Column[server]{
        {Title: "名称", Text: func(r server) string { return r.Name }, Sortable: true},
        {Title: "区域", Text: func(r server) string { return r.Zone }, Sortable: true},
    },
})
```

`Key` 应使用稳定的业务 ID。`Selected` 省略时不显示勾选列。全选只处理当前页，跨页和跨筛选保留选择。批量操作的业务代码如果只处理可见行，需要自行取交集。移除记录时也要从集合中移除对应键。

`Column.Text` 用于默认显示、搜索和字符串排序。可用 `Render` 绘制状态、标签等，用 `Compare` 实现数值或日期比较。列标题可按升序、降序、原始顺序循环排序，排序不会修改源切片。列 ID 默认取标题，应避免重复。`Page` 从 1 开始，`PageSize` 默认 10，负值表示全部显示。

表格按当前页创建行，搜索和排序在本地对全部传入的记录执行。大规模数据可以让后端筛选和排序，只传入当前页，设 `PageSize: -1`，另用 `kit.Pagination` 管理总数与页码。`PageRange` 返回可直接切片的左闭右开区间。

## 弹层和通知

```go
kit.ToastViewport() // 在每个窗口中挂载一次
open := ui.NewSignal(false)
kit.Button("删除", c.ButtonOptions{Kind: c.Danger}).OnClick(func() {
    open.Set(true)
})
kit.Modal(open, c.ModalOptions{
    Title: "删除记录？", Danger: true, SubmitText: "删除",
    OnSubmit: func() bool {
        ui.Current().AddToast(ui.Toast{Type: "success", Title: "记录已删除"})
        return true
    },
})
```

返回 `false` 让对话框继续打开。取消、关闭、Escape 会触发 `OnCancel`，直接修改 `open` 不触发回调。危险操作禁止点击遮罩关闭。`ToastViewport` 支持 `info`、`success`、`warning` 和 `error`。`InlineNotification`、可移除的 `Tag` 由调用方通过回调更新可见状态。

`ProgressBar` 默认量程为 0 到 100。传入 `nil` 或 NaN 表示进度未知。加载动画遵守减少动态效果的设置。`AILabel` 仅提供来源说明界面，具体内容由应用提供。
