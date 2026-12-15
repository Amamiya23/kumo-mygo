package main

import (
	"slices"
	"time"

	kumo "github.com/amigoer/kumo-mygo"
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (g *gallery) advancedForms() {
	region := ui.NewSignal("West Europe")
	domain := ui.NewSignal("")
	tags := ui.NewSignalFunc([]string{"Go", "MyGo"}, slices.Equal[[]string])
	section("原生搜索与标签", "输入筛选候选，用方向键和 Enter 选择。", func() {
		kumo.Combobox(region, []string{"West Europe", "East Europe", "Singapore", "Tokyo"}, kumo.ComboboxOptions{
			FieldOptions: kumo.FieldOptions{Label: "选择区域"}, Placeholder: "筛选区域…",
		})
		kumo.Autocomplete(domain, []string{"workers.dev", "example.com", "example.org"}, kumo.AutocompleteOptions{
			FieldOptions: kumo.FieldOptions{Label: "可自由输入的域名"}, Placeholder: "输入或选取候选…",
		})
		kumo.TagInput(tags, kumo.TagInputOptions{FieldOptions: kumo.FieldOptions{Label: "标签"}, Placeholder: "输入标签后按 Enter", MaxValues: 6})
		kumo.InputGroup(domain, kumo.InputGroupOptions{
			InputOptions: kumo.InputOptions{FieldOptions: kumo.FieldOptions{Label: "预览地址"}, Placeholder: "example.com"},
			Leading:      func() { kumo.InputGroupAddon("https://", phosphor.Link) },
			Trailing: func() {
				kumo.InputGroupButton("应用").OnClick(func() { kumo.Notify("地址已选定", domain.Peek(), kumo.ToastInfo) })
			},
		})
	})
	today := time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC)
	day := ui.NewSignal(today)
	dates := ui.NewSignal(ui.DateRange{Start: today, End: today.AddDate(0, 0, 3)})
	section("DatePicker", "使用 MyGo 原生日历。范围在选中第二个日期时提交。", func() {
		kumo.DatePickerPopover(day, kumo.DatePickerPopoverOptions{DatePickerOptions: kumo.DatePickerOptions{Label: "选择日期"}, Placeholder: "选择日期"})
		ui.Text(func() string { return "日期：" + day.Get().Format(time.DateOnly) })
		kumo.DatePicker(dates, kumo.DatePickerOptions{Label: "选择起止日期", Months: 2})
		ui.Text(func() string {
			v := dates.Get()
			return "范围：" + v.Start.Format(time.DateOnly) + " — " + v.End.Format(time.DateOnly)
		})
	})
}

func (g *gallery) advancedNavigation() {
	commands := kumo.NewCommandPaletteState()
	open := ui.NewSignal(false)
	active := ui.NewSignal("intro")
	section("Toolbar、CommandPalette 与 LayerDialog", "Tab 进入工具栏，方向键切换按钮。", func() {
		kumo.Toolbar(kumo.ToolbarOptions{Label: "演示操作"},
			func() {
				kumo.ToolbarButton("命令", kumo.ButtonOptions{Icon: phosphor.MagnifyingGlass}).OnClick(func() { commands.Open.Set(true) })
			},
			func() {
				kumo.ToolbarButton("打开分层对话框", kumo.ButtonOptions{Icon: phosphor.AppWindow}).OnClick(func() { open.Set(true) })
			},
		)
		kumo.CommandPalette(commands, []kumo.CommandItem{
			{ID: "open", Title: "打开分层对话框", Keywords: "open dialog"},
			{ID: "notify", Title: "发送演示通知", Keywords: "notify toast"},
			{ID: "disabled", Title: "不可用命令", Disabled: true},
		}, func(id string) {
			switch id {
			case "open":
				open.Set(true)
			case "notify":
				kumo.Notify("命令已执行", "", kumo.ToastSuccess)
			}
		})
		kumo.LayerDialog(open, kumo.LayerDialogOptions{
			Title: "分层对话框", Description: "原生可滚动内容与固定操作区。",
			Actions: func() {
				kumo.Button("完成", kumo.ButtonOptions{Variant: kumo.ButtonPrimary}).OnClick(func() { open.Set(false) })
			},
		}, func() { kumo.Text("可在较窄的窗口中体验底部面板。") })
	})
	section("Grid、TableOfContents 与 InlineCopyText", "目录维护选中状态；可用回调联动应用正文。", func() {
		kumo.Grid(func() {
			kumo.GridItem(func() {
				kumo.TableOfContents(active, []kumo.TableOfContentsItem{
					{ID: "intro", Label: "介绍"},
					{Label: "参考", Children: []kumo.TableOfContentsItem{{ID: "api", Label: "API"}, {ID: "notes", Label: "说明"}}},
				}, kumo.TableOfContentsOptions{Title: "本页内容"})
			})
			kumo.GridItem(func() {
				ui.Column().Style(style.Gap(8)).Children(func() {
					ui.Text(func() string { return "当前页面：" + active.Get() })
					kumo.InlineCopyText("go test ./...")
				})
			})
		}, kumo.GridOptions{Variant: kumo.Grid2Up})
	})
}

func (g *gallery) advancedDisplay() {
	section("TimeseriesChart", "方向键或鼠标检查数据；演示不访问网络。", func() {
		start := time.Date(2026, time.December, 15, 8, 0, 0, 0, time.UTC)
		points := func(values ...float64) []kumo.TimeseriesPoint {
			p := make([]kumo.TimeseriesPoint, len(values))
			for i, v := range values {
				p[i] = kumo.TimeseriesPoint{Time: start.Add(time.Duration(i) * time.Hour), Value: v}
			}
			return p
		}
		kumo.TimeseriesChart([]kumo.TimeseriesData{
			{Name: "成功请求", Data: points(27, 48, 42, 68, 54)},
			{Name: "缓存命中", Data: points(10, 19, 16, 30, 28)},
		}, kumo.TimeseriesChartOptions{Label: "每小时请求", Type: kumo.ChartArea, Height: 190, Thresholds: []kumo.TimeseriesThreshold{{Name: "目标", Value: 65}}})
	})
	section("Flow 与多操作 Toast", "原生分支图；分支数量超出窗口时可滚动。", func() {
		kumo.Flow([]kumo.FlowNode{
			{Label: "接收请求"},
			{Parallel: [][]kumo.FlowNode{
				{{Label: "校验"}},
				{{Label: "读取缓存"}},
			}},
			{Label: "发送响应"},
		})
		kumo.Button("显示带两项操作的通知").OnClick(func() {
			g.newToasts.Show(kumo.ToastOptions{
				Title: "示例部署失败", Description: "这是画廊数据，不会触发部署。", Kind: kumo.ToastError,
				Actions: []kumo.ToastAction{
					{Label: "忽略"},
					{Label: "重试", Primary: true, OnClick: func() { kumo.Notify("已触发重试演示", "", kumo.ToastInfo) }},
				},
			})
		})
	})
	section("代码高亮、占位与标志", "MyGo 原生 lexer，高亮不依赖 WebView。", func() {
		kumo.CodeHighlighted("package main\n\nfunc main() {\n\tprintln(\"Hello, Kumo!\")\n}", kumo.CodeHighlightedOptions{
			Language: "go", ShowLineNumbers: true, HighlightLines: []int{4}, Copy: true,
		})
		kumo.SkeletonLine(kumo.SkeletonLineOptions{WidthPercent: 78})
		kumo.SkeletonLine(kumo.SkeletonLineOptions{WidthPercent: 52, Sketch: true, BlockHeight: 24})
		row(func() {
			kumo.CloudflareLogo()
			kumo.CloudflareLogo(kumo.CloudflareLogoOptions{Variant: kumo.CloudflareGlyph, Height: 22})
			kumo.PoweredByCloudflare()
		})
	})
}
