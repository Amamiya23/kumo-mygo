# kumo-mygo

把 Cloudflare 的 [Kumo](https://github.com/cloudflare/kumo) 设计系统做成 **纯原生** 的 [MyGo](https://github.com/egoist/mygo) 组件库：同样的语义 token、变体和尺寸，由 MyGo 直接在 GPU 上绘制——没有 WebView、没有 HTML、没有 JavaScript，整个应用是一个几 MB 的 Go 二进制。

思路参考 [Onevra](https://github.com/oneo-me/onevra)：**行为交给 MyGo，外观交给我们**。每个组件都建立在 MyGo 的无样式基座（`ButtonBase`、`SelectBase`、`DialogBase`、`TabsBase`、`PopoverBase`、`ToastViewportBase`……）之上，键盘、焦点、无障碍和输入法由 MyGo 负责；本库只按 Kumo 的设计规范给它们上色、定尺寸。

```go
package main

import (
	"log"

	kumo "github.com/amigoer/kumo-mygo"
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	s "github.com/egoist/mygo/style"
)

func main() {
	name := ui.NewSignal("")
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Hello Kumo", Width: 480, Height: 320, Content: ui.View(func() {
			theme.Apply()
			theme.Follow(func() {
				kumo.Toaster()
				ui.Column().Style(s.Width(s.Fill), s.Padding(32), s.Gap(16)).Children(func() {
					kumo.Input(name, kumo.InputOptions{FieldOptions: kumo.FieldOptions{Label: "Worker 名称"}, Placeholder: "my-worker"})
					kumo.Button("部署", kumo.ButtonOptions{Variant: kumo.ButtonPrimary, Icon: phosphor.Rocket}).OnClick(func() {
						kumo.Notify("部署成功", name.Peek(), kumo.ToastSuccess)
					})
				})
			})
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## 安装

需要 Go 1.27.3+。本分支已适配 [MyGo v1.0.0-beta.13](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.13) 和 [Cloudflare Kumo 2.21.0](https://github.com/cloudflare/kumo/releases/tag/@cloudflare/kumo@2.21.0)，Kumo 用作原生组件的设计参考，不引入 npm 或浏览器依赖。

导入路径仍为 `github.com/amigoer/kumo-mygo`；包名仍为 `kumo`。试用 fork 分支时可克隆本仓库，在调用项目中用本地 `replace` 指向检出的目录，不必改应用的导入路径。旧 MyGo 0.x 调用方需要迁移：去掉组件的 `c` 参数、把可变值换成 `ui.Signal`，并将 `Clicked()/Changed()` 改为 `OnClick/OnChange` 或观察信号。详见 [兼容说明](KUMO_COMPATIBILITY.md)。

运行组件画廊：

```sh
go run ./examples/gallery                # 跟随系统
go run ./examples/gallery -theme dark    # 强制深色
go tool mygo dev                         # 热重载开发
go tool mygo build                       # 打包 .app / 安装包（读取 mygo.json）
```

## 包结构

| 包 | 内容 |
| --- | --- |
| `kumo` | 全部组件 |
| `kumo/theme` | Kumo 语义 token（`Tokens`）、明暗两套取值、`Apply` / `Of` / `Use` |
| `kumo/icons/phosphor` | Phosphor 图标 regular 字重，1512 个，按需解析（Kumo 用的就是 Phosphor） |
| `kumo/icons/phosphor/fill` | Phosphor fill 字重，同名 |
| `kumo/icons/phosphor/catalog` | 名称 → 访问器的全量表，仅供图标浏览器使用 |
| `tools/phosphorgen` | 从固定提交的 phosphor-icons/core 重新生成图标包 |

## 组件

| Kumo | 本库 | 说明 |
| --- | --- | --- |
| Button | `Button`、`StyleButton` | 6 种变体、xs/sm/base/lg、square/circle、loading；primary/destructive 的渐变面按 oklch color-mix 精确还原 |
| ButtonGroup | `ButtonGroup` | 相邻按钮直角拼接 |
| Badge | `Badge` | 17 种颜色 + `Dot` 状态点外观 |
| Banner | `Banner` | info/alert/error/secondary，base 与紧凑 sm，可关闭、可带操作 |
| Input / InputArea / InputGroup | `Input`、`InputArea` | 前缀/后缀/图标、错误态、只读 |
| SensitiveInput | `SensitiveInput` | 眼睛按钮切换显示 |
| Field / Label | `Field`、`Label` | 标签、描述、错误、(optional)、信息提示 |
| Checkbox | `Checkbox`、`CheckboxGroup` | 半选、错误、卡片外观 |
| Radio | `Radio`、`RadioGroup`、`RadioSegmented` | 卡片与分段外观 |
| Switch | `Switch` | sm/base/lg，蓝色与 neutral 两种 |
| Select | `Select` | 分组、图标、描述、占位符 |
| Slider | `Slider` | Kumo 的凹槽轨道 + 浮起填充 + 数值气泡 |
| Tabs | `Tabs` / `TabsItems` | segmented（默认）与 underline、指示器滑动、禁用单个标签 |
| Dialog | `Dialog` | sm/base/lg/自定义宽度，Alert 模式 |
| Popover | `Popover` | 标题、描述，四个方向 |
| DropdownMenu | `DropdownMenu` | 图标、快捷键、勾选项、危险项、分组标题、分隔线，方向键导航 |
| Tooltip | `Tooltip` | 四个方向 |
| Toast | `Toaster`、`Notify` | 默认/成功/信息/警告/错误，可带操作 |
| Loader | `Loader` | 与 Kumo SVG 动画一致的弧线 |
| Meter | `Meter` | |
| Empty | `Empty` | 图标、标题、可复制命令行、操作区 |
| Breadcrumbs | `Breadcrumbs` | |
| Pagination | `Pagination` | full / simple |
| LayerCard / Surface | `LayerCard`、`Surface` | |
| Table | `Table` | 斑马纹、紧凑表头、多选列、行点击 |
| Collapsible | `Collapsible` | |
| Link | `Link` | inline / current / plain、外链图标 |
| Text | `Text` | heading1-3、body、secondary、success、error、mono |
| Code / CodeBlock | `Code`、`CodeBlock` | 复制按钮 |
| ClipboardText | `ClipboardText` | |
| Sidebar | `Sidebar`、`SidebarGroup`、`SidebarItem`、`SidebarTrigger` | 可折叠到图标栏 |

新版进一步加入 Combobox、Autocomplete、TagInput、DatePicker、LayerDialog、Toolbar、CommandPalette、Grid、TableOfContents、InlineCopyText、CloudflareLogo、时间序列图和 Flow。**按 Kumo 2.21.0 的 49 个组件族计算，48 个有原生入口或兼容别名，不代表功能完全相同。** 完整清单和差异见 [组件覆盖表](COMPONENT_COVERAGE.md)。

## 设计约定

- **语义 token，不写死颜色。** 组件只读 `theme.Of(c)` 里的 `Base`、`Line`、`Tint`、`Brand`、`TextSubtle`……，与 Kumo 的 `bg-kumo-base`、`ring-kumo-line` 一一对应（去掉 `kumo-` 前缀）。取值是 Kumo CSS 实际解析出来的 oklch 值，通过 `ui.Oklch` 保留广色域。
- **明暗自动切换。** `theme.Apply()` 安装明暗主题；`theme.Follow(build)` 在外观、增强对比度或文字缩放变化时重建 Kumo 子树。把应用状态的信号放在该子树外。
- **Options 结构体 = Kumo 的 props。** 零值就是 Kumo 的默认值（如 `ButtonSecondary`、`SizeBase`、`TabsSegmented`）。
- **状态归应用。** 组件通过 `ui.Signal` 读写值；用 `OnClick`、`OnChange` 或信号绑定处理后续变化。
- **组件返回 `ui.Element`**，所以还能继续链式调整：`kumo.Button("保存").Style(s.Width(s.Fill))`。叠层组件自行注册挂载，不返回面板。
- Kumo 的 Tailwind 环（`ring`）用不占位的外扩阴影实现；聚焦环是 2px 品牌色，与 Kumo 的 `focus-visible:ring-2 ring-kumo-brand` 一致。

## 定制品牌

```go
l, d := theme.Light(), theme.Dark()
l.Brand, d.Brand = s.Hex("#7c3aed"), s.Hex("#8b5cf6")
l.BrandHover, d.BrandHover = s.Hex("#6d28d9"), s.Hex("#7c3aed")
theme.Use(l, d) // 在创建窗口前调用
```

主按钮的渐变、描边、高光都由 `Brand` 在 oklch 空间推导，改一个颜色即可。

## 本地化

组件自带的少量文字（“关闭”“复制”“(optional)”“上一页”……）集中在 `kumo.Strings`：

```go
kumo.Strings = kumo.StringsZhHans
```

## 开发

```sh
gofmt -l .
go vet ./...
go tool mygo vet .
go test ./...          # 无窗口测试交互和画廊全部页面（明暗两种外观）
```

重新生成图标：

```sh
git clone https://github.com/phosphor-icons/core ../phosphor-core
git -C ../phosphor-core checkout 2b75f3ad12b420c9504ef05df8d2564a28f8500e
go run ./tools/phosphorgen -upstream ../phosphor-core -commit 2b75f3ad12b420c9504ef05df8d2564a28f8500e
```

## 许可

MIT。设计 token 与规格移植自 Cloudflare Kumo（MIT）；Phosphor Icons 保留其 MIT 许可（`icons/phosphor/LICENSE`）。
