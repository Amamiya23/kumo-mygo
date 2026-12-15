# Kumo 2.21.0 组件覆盖

以 [Cloudflare Kumo 2.21.0 的 `package.json`](https://github.com/cloudflare/kumo/blob/@cloudflare/kumo@2.21.0/packages/kumo/package.json) 中的 49 个 `./components/*` 导出为口径。**48/49 有原生入口或兼容别名，不等于 48 个都与 Web 版功能完全一致。** 同一导出下的子组件不重复计数；Blocks、样式、hooks、浏览器专用 API 和独立 `./code` 子路径不纳入分母。仍基于 MyGo v1.0.0-beta.13，不依赖 WebView、npm 或 JavaScript。

## 原有组件族（34）

| 类型 | 组件 |
| --- | --- |
| 基础与导航 | Badge、Breadcrumbs、Button、ButtonGroup、Link、Pagination、Sidebar、Tabs、Text |
| 输入与选择 | Checkbox、Field、Input、InputGroup、Label、Radio、Select、SensitiveInput、Slider、Switch |
| 浮层与反馈 | Banner、Dialog、DropdownMenu、Empty、Loader、Meter、Popover、Toast、Tooltip |
| 布局与文本 | ClipboardText、Code、Collapsible、LayerCard、Surface、Table |

本次也扩展了已有入口：`InputGroup` 支持前后自定义内容和按钮；`LinkButton`、`RefreshButton`、`SkeletonLine` 分别补足 Button / Loader 家族；`ToastManager` 支持一条通知的多个操作；`CodeHighlighted` 使用 MyGo 的 lexer，支持行号、行强调和复制，不依赖 Shiki。支持的语言随 MyGo 而不是 Shiki；不支持浏览器的 Provider、DOM 或 CSS API。

## 本次新增对应入口（14）

| 官方族 | 原生实现与边界 |
| --- | --- |
| Autocomplete、Combobox | 自由输入建议、单选过滤；支持静态或响应式字符串候选。候选弹层由 MyGo 提供，未做多选、对象选项、React compound slots。 |
| TagInput | 增删、去重、分隔符、批量粘贴、数量限制、校验；平台 IME 实际交互仍需桌面验证。 |
| DatePicker、DateRangePicker | 单日或连续范围，提供内嵌、弹层；后者是供兼容的范围别名。日期边界阻止提交，未逐格置灰；无不连续多选。 |
| CommandPalette | 原生搜索、禁用项、选择和焦点还原；目前为平铺列表，无 Web 分组插槽、自定义高亮。 |
| LayerDialog | 分层、固定操作区、小窗口底部布局；支持拒绝关闭。无滑动关闭、滚动时折叠描述或 Web 焦点属性。 |
| Toolbar | 横纵排列、方向键、保留文本编辑按键；控件自行构建，不自动统一尺寸。 |
| Grid | 响应式布局、9 种预设、4 档间距；按窗口逻辑宽度切换，不是 CSS 容器查询。 |
| TableOfContents | 分层目录和当前节；由应用接入滚动位置或路由，无 DOM 锚点自动追踪。 |
| InlineCopyText | 自定义显示/复制内容、键盘操作和复制失败回调。 |
| CloudflareLogo | 原版标志/云图标、品牌色/黑白及 PoweredByCloudflare；原始路径和授权见 `internal/cloudflare`。 |
| Chart | `TimeseriesChart`：折线、面积、分组柱、阈值、图例、鼠标/键盘查看数据。无 ECharts 配置兼容、地图/地球和桑基图。 |
| Flow | 横纵、嵌套分叉/合流和自定义内容；滚动查看。无拖动平移、自定义连线锚点或测量任意节点尺寸。 |

## 未移植（1）

`MenuBar` 已被官方标记弃用，推荐用带选中状态的 `Tabs`，或用 `Toolbar` 放置操作。此处不提供同名占位入口，也不把替代方案计入覆盖数。

运行 `go run ./examples/gallery` 后，可打开「新增组件」的三页。自动测试覆盖明暗两套画廊和主要交互；原生平台显示、系统输入法和读屏器仍适合用真机复核。
