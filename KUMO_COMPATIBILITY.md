# MyGo / Kumo 版本适配

- **MyGo**：[v1.0.0-beta.13](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.13)。迁到保留式 UI：使用信号、事件回调、响应式样式和原生的键盘/焦点基座。
- **Kumo**：[@cloudflare/kumo 2.21.0](https://github.com/cloudflare/kumo/releases/tag/@cloudflare/kumo@2.21.0)，源提交 `f7c629893ae517d0e93fd803f3c7df4372206d68`。使用源码作为设计参考，不依赖 npm 或 JavaScript。

## 从旧版迁移

| 旧写法 | 现在 |
| --- | --- |
| `func(c *ui.Context)`、`kumo.Button(c, …)` | `func()`、`kumo.Button(…)` |
| `if b.Clicked() { … }` | `b.OnClick(func() { … })` |
| `kumo.Input(c, &name)` | `name := ui.NewSignal(""); kumo.Input(name)` |
| 材料样式的链式调用 | `element.Style(style.Width(style.Fill), …)` |
| 等待 ButtonGroup 返回点击下标 | 用 ButtonGroup 的回调接收下标 |
| 保存叠层返回的面板 Element | 由 Dialog、Popover、DropdownMenu、Tooltip 的回调处理挂载 |
| 每帧检查选中项或隐藏状态 | 用 `ui.Show`、`ui.DynamicOn` 或样式绑定；状态放到对应子树外 |

根视图调用 `theme.Apply()`，并用 `theme.Follow(build)` 跟随主题变化；它会重建该子树。窗口中的新旧组件仍可混用 MyGo 基础控件，但不能把 MyGo 0.x 的每帧轮询 API 用在 1.0 上。

## Kumo 同步范围

- **Badge** 使用单独的 secondary token 和固定行高。
- **ButtonGroup** 在下一个按钮禁用时裁去重复分隔线，处理 RTL 和焦点环。
- **Tabs** 的 segmented 指示器充满轨道高度；`TabsItems` 支持禁用项，键盘导航遵守 MyGo 原生行为。
- **DropdownMenu** 默认对齐触发按钮的逻辑末端。
- **Toast** 同步标题、描述、内边距和状态操作按钮颜色。原生 Toast 保留 MyGo 的单操作接口，扩展的 ToastManager 支持多项操作。

浏览器专用属性（DOM、CSS、Base UI 表单提交和 HTML 焦点属性）不在移植范围内，不同原生实现的覆盖范围见 [组件覆盖表](COMPONENT_COVERAGE.md)。Kumo Web 将 Dialog 标为弃用；这里保留使用 MyGo 基座的原生 Dialog。
