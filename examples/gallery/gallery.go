package main

import (
	"fmt"

	kumo "github.com/amigoer/kumo-mygo"
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// page is one entry of the sidebar.
type page struct {
	name  string
	icon  kumo.IconFunc
	group string
	build func(g *gallery)
}

// gallery holds the state of every demonstration, which the components
// edit through signals.
type gallery struct {
	newToasts                 kumo.ToastManager
	pages                     []page
	setAppearance             func(int)
	current                   *ui.Signal[int]
	collapsed                 *ui.Signal[bool]
	appear                    *ui.Signal[int] // 0 system, 1 light, 2 dark
	name, token, search, note *ui.Signal[string]
	region                    *ui.Signal[string]
	plan                      *ui.Signal[string]
	agree, analytics, mixed   *ui.Signal[bool]
	notifications, beta       *ui.Signal[bool]
	volume                    *ui.Signal[float64]
	tab, tab2                 *ui.Signal[int]
	crumb                     *ui.Signal[int]
	pageNo                    *ui.Signal[int]
	open, alert, pop, menu    *ui.Signal[bool]
	starred                   *ui.Signal[bool]
	more                      *ui.Signal[bool]
	banner                    *ui.Signal[bool]
	rows                      []worker
}

type worker struct {
	name, route, status string
	requests            int
	selected            *ui.Signal[bool]
}

func newGallery() *gallery {
	g := &gallery{current: ui.NewSignal(0), collapsed: ui.NewSignal(false), appear: ui.NewSignal(0), name: ui.NewSignal(""), token: ui.NewSignal(""), search: ui.NewSignal(""), note: ui.NewSignal(""), region: ui.NewSignal("weur"), plan: ui.NewSignal("pro"), agree: ui.NewSignal(false), analytics: ui.NewSignal(false), mixed: ui.NewSignal(false), notifications: ui.NewSignal(true), beta: ui.NewSignal(false), volume: ui.NewSignal(float64(40)), tab: ui.NewSignal(0), tab2: ui.NewSignal(0), crumb: ui.NewSignal(0), pageNo: ui.NewSignal(1), open: ui.NewSignal(false), alert: ui.NewSignal(false), pop: ui.NewSignal(false), menu: ui.NewSignal(false), starred: ui.NewSignal(false), more: ui.NewSignal(false), banner: ui.NewSignal(true)}
	g.rows = []worker{
		{name: "api-gateway", route: "api.example.com/*", status: "已部署", requests: 182340},
		{name: "image-resizer", route: "img.example.com/*", status: "已部署", requests: 92810},
		{name: "auth-edge", route: "example.com/login", status: "构建中", requests: 1204},
		{name: "cron-cleanup", route: "—", status: "失败", requests: 0},
	}
	for i := range g.rows {
		g.rows[i].selected = ui.NewSignal(false)
	}
	g.pages = []page{
		{"按钮 Button", phosphor.CursorClick, "基础", (*gallery).buttons},
		{"徽标 Badge", phosphor.Tag, "基础", (*gallery).badges},
		{"文本 Text", phosphor.TextAa, "基础", (*gallery).texts},
		{"加载 Loader", phosphor.CircleNotch, "基础", (*gallery).loaders},
		{"输入框 Input", phosphor.Textbox, "表单", (*gallery).inputs},
		{"选择器 Select", phosphor.CaretUpDown, "表单", (*gallery).selects},
		{"复选与单选", phosphor.CheckSquare, "表单", (*gallery).choices},
		{"开关 Switch", phosphor.ToggleRight, "表单", (*gallery).switches},
		{"滑块 Slider", phosphor.SlidersHorizontal, "表单", (*gallery).sliders},
		{"横幅 Banner", phosphor.Info, "反馈", (*gallery).banners},
		{"通知 Toast", phosphor.Bell, "反馈", (*gallery).toasts},
		{"进度 Meter", phosphor.Gauge, "反馈", (*gallery).meters},
		{"空状态 Empty", phosphor.Cube, "反馈", (*gallery).empties},
		{"对话框 Dialog", phosphor.AppWindow, "叠层", (*gallery).dialogs},
		{"弹出层 Popover", phosphor.ChatCenteredText, "叠层", (*gallery).popovers},
		{"标签页 Tabs", phosphor.Tabs, "导航", (*gallery).tabsPage},
		{"面包屑与分页", phosphor.Path, "导航", (*gallery).navigation},
		{"卡片 LayerCard", phosphor.Cards, "布局", (*gallery).cards},
		{"表格 Table", phosphor.Table, "布局", (*gallery).tables},
		{"代码 Code", phosphor.Code, "布局", (*gallery).code},
		{"进阶表单", phosphor.Textbox, "新增组件", (*gallery).advancedForms},
		{"进阶导航", phosphor.Path, "新增组件", (*gallery).advancedNavigation},
		{"进阶展示", phosphor.ChartBar, "新增组件", (*gallery).advancedDisplay},
	}
	return g
}

func (g *gallery) view() {
	theme.Apply()
	theme.Follow(func() {
		k := theme.Of()
		kumo.Toaster(&g.newToasts)
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(k.Canvas)).Children(func() {
			g.sidebar()
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill)).Children(func() {
				g.topBar()
				ui.DynamicOn(g.current.Get, func(i int) {
					ui.ScrollView().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
						ui.Column().Style(style.Padding(32, 40), style.Gap(24), style.MaxWidth(920), style.Width(style.Fill)).Children(func() {
							p := g.pages[i]
							kumo.Text(p.name, kumo.TextOptions{Variant: kumo.TextHeading2})
							p.build(g)
						})
					})
				})
			})
		})
	})
}

func (g *gallery) sidebar() {
	kumo.Sidebar(kumo.SidebarOptions{
		Collapsed: g.collapsed,
		Header: func() {
			ui.Show(func() bool { return !g.collapsed.Get() }, func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Grow(1)).Children(func() {
					kumo.Icon(phosphor.Cloud).Style(style.Width(22), style.Height(22), style.TextColor(theme.Of().TextBrand))
					kumo.Text("Kumo", kumo.TextOptions{Bold: true, Size: kumo.SizeLG})
					kumo.Badge("MyGo", kumo.BadgeOptions{Variant: kumo.BadgeBeta})
				})
			})
			kumo.SidebarTrigger(g.collapsed, phosphor.Sidebar)
		}, Footer: func() {
			ui.Show(func() bool { return !g.collapsed.Get() }, func() {
				kumo.Text("原生 · 无 WebView", kumo.TextOptions{Variant: kumo.TextSecondary, Size: kumo.SizeSM})
			})
		},
	}, func() {
		for first := 0; first < len(g.pages); {
			last := first + 1
			for last < len(g.pages) && g.pages[last].group == g.pages[first].group {
				last++
			}
			start, end := first, last
			ui.DynamicOn(g.collapsed.Get, func(collapsed bool) {
				group := g.pages[start].group
				if collapsed {
					group = ""
				}
				kumo.SidebarGroup(group, func() {
					for i := start; i < end; i++ {
						p := g.pages[i]
						kumo.SidebarItem(p.name, p.icon, false, collapsed).Style(style.When(func() bool { return g.current.Get() == i }, style.Background(theme.Of().Tint), style.TextColor(theme.Of().TextStrong))).OnClick(func() { g.current.Set(i) })
					}
				})
			})
			first = last
		}
	})
}

func (g *gallery) topBar() {
	k := theme.Of()
	ui.Row().Style(style.Height(58), style.NoShrink(true), style.Padding(0, 24), style.Gap(12), style.Align(style.Center), style.Background(k.Base), style.BorderColor(k.Line), style.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Box().Style(style.Grow(1)).Children(func() {
			ui.DynamicOn(g.current.Get, func(i int) {
				kumo.Breadcrumbs([]string{"Kumo", g.pages[i].group, g.pages[i].name}, g.crumb, kumo.BreadcrumbsOptions{Size: kumo.SizeSM})
			})
		})
		kumo.RadioSegmented(g.appear, []int{0, 1, 2}, []string{"跟随系统", "浅色", "深色"})
		if g.setAppearance != nil {
			ui.Watch(g.appear.Get, func(v, previous int) {
				if v != previous {
					g.setAppearance(v)
				}
			})
		}
	})
}

// section titles a group of demonstrations.
func section(title, desc string, fn func()) {
	ui.Column().Style(style.Gap(12), style.Width(style.Fill)).Children(func() {
		ui.Column().Style(style.Gap(4)).Children(func() {
			kumo.Text(title, kumo.TextOptions{Variant: kumo.TextHeading3})
			if desc != "" {
				kumo.Text(desc, kumo.TextOptions{Variant: kumo.TextSecondary})
			}
		})
		kumo.Surface().Style(style.Padding(20)).Style(style.Gap(16)).Style(style.Width(style.Fill)).Children(fn)
	})
}

func row(fn func()) {
	ui.Row().Style(style.Gap(12), style.Align(style.Center), style.Wrap(true)).Children(fn)
}

func (g *gallery) buttons() {
	section("变体", "与 Kumo 相同的六种变体，默认为 secondary。", func() {
		row(func() {
			kumo.Button("Primary", kumo.ButtonOptions{Variant: kumo.ButtonPrimary})
			kumo.Button("Secondary")
			kumo.Button("Ghost", kumo.ButtonOptions{Variant: kumo.ButtonGhost})
			kumo.Button("Outline", kumo.ButtonOptions{Variant: kumo.ButtonOutline})
			kumo.Button("Destructive", kumo.ButtonOptions{Variant: kumo.ButtonDestructive})
			kumo.Button("Secondary destructive", kumo.ButtonOptions{Variant: kumo.ButtonSecondaryDestructive})
		})
	})
	section("尺寸", "xs 20 · sm 26 · base 36 · lg 40 DIP。", func() {
		row(func() {
			for _, s := range []kumo.Size{kumo.SizeXS, kumo.SizeSM, kumo.SizeBase, kumo.SizeLG} {
				kumo.Button("部署", kumo.ButtonOptions{Variant: kumo.ButtonPrimary, Size: s, Icon: phosphor.Rocket})
			}
		})
	})
	section("图标、形状与状态", "", func() {
		row(func() {
			kumo.Button("新建", kumo.ButtonOptions{Icon: phosphor.Plus})
			kumo.Button("设置", kumo.ButtonOptions{Shape: kumo.ShapeSquare, Icon: phosphor.Gear})
			kumo.Button("收藏", kumo.ButtonOptions{Shape: kumo.ShapeCircle, Icon: phosphor.Star, Variant: kumo.ButtonOutline})
			kumo.Button("保存中", kumo.ButtonOptions{Variant: kumo.ButtonPrimary, Loading: true})
			kumo.Button("不可用", kumo.ButtonOptions{Disabled: true})
		})
		row(func() {
			kumo.ButtonGroup([]kumo.ButtonGroupItem{
				{Label: "左对齐", Icon: phosphor.TextAlignLeft, IconOnly: true},
				{Label: "居中", Icon: phosphor.TextAlignCenter, IconOnly: true},
				{Label: "右对齐", Icon: phosphor.TextAlignRight, IconOnly: true},
			}, kumo.ButtonOptions{}, func(int) {
				kumo.Notify("对齐方式已更改", "", kumo.ToastDefault)
			})
		})
	})
}

func (g *gallery) badges() {
	section("语义变体", "", func() {
		row(func() {
			for _, b := range []struct {
				name string
				v    kumo.BadgeVariant
			}{{"Primary", kumo.BadgePrimary}, {"Secondary", kumo.BadgeSecondary}, {"Info", kumo.BadgeInfo},
				{"Success", kumo.BadgeSuccess}, {"Warning", kumo.BadgeWarning}, {"Error", kumo.BadgeError},
				{"Destructive", kumo.BadgeDestructive}, {"Outline", kumo.BadgeOutline}, {"Beta", kumo.BadgeBeta}} {
				kumo.Badge(b.name, kumo.BadgeOptions{Variant: b.v})
			}
		})
	})
	section("颜色与状态点", "", func() {
		row(func() {
			for _, b := range []struct {
				name string
				v    kumo.BadgeVariant
			}{{"Red", kumo.BadgeRed}, {"Green", kumo.BadgeGreen}, {"Orange", kumo.BadgeOrange}, {"Purple", kumo.BadgePurple},
				{"Teal", kumo.BadgeTeal}, {"Blue", kumo.BadgeBlue}, {"Neutral", kumo.BadgeNeutral}} {
				kumo.Badge(b.name, kumo.BadgeOptions{Variant: b.v})
			}
		})
		row(func() {
			kumo.Badge("运行中", kumo.BadgeOptions{Variant: kumo.BadgeSuccess, Dot: true})
			kumo.Badge("降级", kumo.BadgeOptions{Variant: kumo.BadgeWarning, Dot: true})
			kumo.Badge("离线", kumo.BadgeOptions{Variant: kumo.BadgeError, Dot: true})
			kumo.Badge("已暂停", kumo.BadgeOptions{Variant: kumo.BadgeNeutral, Dot: true})
			kumo.Badge("Workers", kumo.BadgeOptions{Variant: kumo.BadgeSecondary, Icon: phosphor.Lightning})
		})
	})
}

func (g *gallery) texts() {
	section("排版", "", func() {
		kumo.Text("Heading 1", kumo.TextOptions{Variant: kumo.TextHeading1})
		kumo.Text("Heading 2", kumo.TextOptions{Variant: kumo.TextHeading2})
		kumo.Text("Heading 3", kumo.TextOptions{Variant: kumo.TextHeading3})
		kumo.Text("正文：Kumo 的组件直接由 MyGo 在 GPU 上绘制，没有 HTML、没有 JavaScript。")
		kumo.Text("次要文本，用于说明。", kumo.TextOptions{Variant: kumo.TextSecondary})
		kumo.Text("部署成功", kumo.TextOptions{Variant: kumo.TextSuccess})
		kumo.Text("部署失败：超出配额", kumo.TextOptions{Variant: kumo.TextError})
		kumo.Text("wrangler deploy --env production", kumo.TextOptions{Variant: kumo.TextMono})
	})
	section("链接", "", func() {
		row(func() {
			kumo.Link("Kumo 文档", "https://kumo-ui.com")
			kumo.Link("随文字颜色", "https://kumo-ui.com", kumo.LinkOptions{Variant: kumo.LinkCurrent})
			kumo.Link("无下划线", "https://kumo-ui.com", kumo.LinkOptions{Variant: kumo.LinkPlain})
			kumo.Link("MyGo", "https://github.com/egoist/mygo", kumo.LinkOptions{External: true})
		})
	})
}

func (g *gallery) loaders() {
	section("Loader", "sm 16 · base 24 · lg 32", func() {
		row(func() {
			kumo.Loader(kumo.LoaderSM)
			kumo.Loader(kumo.LoaderBase)
			kumo.Loader(kumo.LoaderLG, theme.Of().Brand)
		})
	})
}

func (g *gallery) inputs() {
	section("Input", "", func() {
		kumo.Input(g.name, kumo.InputOptions{
			FieldOptions: kumo.FieldOptions{Label: "Worker 名称", Description: "只能包含小写字母、数字和连字符。"},
			Placeholder:  "my-worker",
		})
		kumo.Input(g.name, kumo.InputOptions{FieldOptions: kumo.FieldOptions{
			Label: "带校验", Optional: true, LabelTooltip: "与上方输入框共享同一个值",
			ErrorText: func() string {
				if n := len([]rune(g.name.Get())); n > 0 && n < 3 {
					return "名称至少需要 3 个字符"
				}
				return ""
			},
		}, Prefix: "https://", Suffix: ".workers.dev"})
		kumo.Input(g.search, kumo.InputOptions{Icon: phosphor.MagnifyingGlass, Placeholder: "搜索…", Size: kumo.SizeSM})
		kumo.SensitiveInput(g.token, kumo.InputOptions{FieldOptions: kumo.FieldOptions{Label: "API Token"}, Placeholder: "粘贴令牌"})
		kumo.InputArea(g.note, kumo.InputOptions{FieldOptions: kumo.FieldOptions{Label: "备注"}, Placeholder: "写点什么…"})
		kumo.Input(g.region, kumo.InputOptions{FieldOptions: kumo.FieldOptions{Label: "只读"}, ReadOnly: true})
	})
	section("ClipboardText", "", func() {
		kumo.ClipboardText("0f3d9a2c-77b1-4c4e-9e21-5c8f1d2a9b44", kumo.ClipboardTextOptions{Label: "Account ID"})
	})
}

func (g *gallery) selects() {
	section("Select", "", func() {
		kumo.Select(g.region, []kumo.SelectOption[string]{
			{Group: "欧洲", Value: "weur", Label: "西欧", Icon: phosphor.GlobeHemisphereEast},
			{Value: "eeur", Label: "东欧", Icon: phosphor.GlobeHemisphereEast},
			{Group: "北美", Value: "wnam", Label: "北美西部", Icon: phosphor.GlobeHemisphereWest},
			{Value: "enam", Label: "北美东部", Icon: phosphor.GlobeHemisphereWest},
			{Group: "亚太", Value: "apac", Label: "亚太", Description: "包括新加坡、东京与悉尼", Icon: phosphor.GlobeHemisphereEast},
		}, kumo.SelectOptions{FieldOptions: kumo.FieldOptions{Label: "区域", Description: "Durable Object 的位置提示。"}})
		empty := ui.NewSignal("")
		kumo.Select(empty, []kumo.SelectOption[string]{{Value: "a", Label: "选项 A"}, {Value: "b", Label: "选项 B"}},
			kumo.SelectOptions{Placeholder: "未选择", Size: kumo.SizeSM})
	})
}

func (g *gallery) choices() {
	section("Checkbox", "", func() {
		kumo.CheckboxGroup(kumo.CheckboxGroupOptions{Legend: "偏好设置"}, func() {
			kumo.Checkbox(g.agree, "我同意服务条款")
			kumo.Checkbox(g.analytics, "发送匿名使用数据", kumo.CheckboxOptions{Description: "帮助我们改进产品。"})
			kumo.Checkbox(g.mixed, "部分选中", kumo.CheckboxOptions{Indeterminate: true})
			kumo.Checkbox(ui.NewSignal(false), "不可用", kumo.CheckboxOptions{Disabled: true})
		})
	})
	section("Radio", "", func() {
		kumo.RadioGroup(kumo.CheckboxGroupOptions{Legend: "套餐"}, func() {
			kumo.Radio(g.plan, "free", "Free")
			kumo.Radio(g.plan, "pro", "Pro", kumo.RadioOptions{Description: "$20 / 月"})
			kumo.Radio(g.plan, "biz", "Business", kumo.RadioOptions{Description: "$200 / 月"})
		})
		ui.Row().Style(style.Gap(12)).Children(func() {
			kumo.Radio(g.plan, "free", "Free", kumo.RadioOptions{Card: true, Description: "个人项目"}).Style(style.Grow(1)).Style(style.Basis(0))
			kumo.Radio(g.plan, "pro", "Pro", kumo.RadioOptions{Card: true, Description: "小团队"}).Style(style.Grow(1)).Style(style.Basis(0))
			kumo.Radio(g.plan, "biz", "Business", kumo.RadioOptions{Card: true, Description: "企业"}).Style(style.Grow(1)).Style(style.Basis(0))
		})
		kumo.RadioSegmented(g.plan, []string{"free", "pro", "biz"}, []string{"Free", "Pro", "Business"})
	})
}

func (g *gallery) switches() {
	section("Switch", "", func() {
		kumo.Switch(g.notifications, "邮件通知")
		kumo.Switch(g.beta, "启用 Beta 功能", kumo.SwitchOptions{Size: kumo.SizeLG})
		kumo.Switch(g.beta, "中性色", kumo.SwitchOptions{Neutral: true, Size: kumo.SizeSM})
		kumo.Switch(ui.NewSignal(false), "不可用", kumo.SwitchOptions{Disabled: true})
	})
}

func (g *gallery) sliders() {
	section("Slider", "", func() {
		kumo.Slider(g.volume, kumo.SliderOptions{Label: "并发上限", Format: func(v float64) string { return fmt.Sprintf("%.0f", v) }})
		kumo.Slider(g.volume, kumo.SliderOptions{Size: kumo.SizeSM, HideBounds: true})
	})
}

func (g *gallery) banners() {
	section("Banner", "", func() {
		ui.Show(g.banner, func() {
			kumo.Banner(kumo.BannerOptions{Icon: phosphor.Info, Title: "新版本可用",
				Description: "Kumo for MyGo 现已支持深色模式与高对比度。",
				Action: func() {
					kumo.Button("了解更多", kumo.ButtonOptions{Size: kumo.SizeSM})
				},
				OnDismiss: func() { g.banner.Set(false) }})
		}, func() { kumo.Button("重新显示横幅").OnClick(func() { g.banner.Set(true) }) })
		kumo.Banner(kumo.BannerOptions{Variant: kumo.BannerAlert, Icon: phosphor.Warning, Title: "用量接近上限", Description: "本月请求数已使用 92%。"})
		kumo.Banner(kumo.BannerOptions{Variant: kumo.BannerError, Icon: phosphor.WarningOctagon, Title: "部署失败", Description: "脚本超过 10 MB 的大小限制。"})
		kumo.Banner(kumo.BannerOptions{Variant: kumo.BannerSecondary, Size: kumo.SizeSM, Icon: phosphor.Lightbulb, Title: "提示", Description: "按 ⌘K 打开命令面板。"})
	})
}

func (g *gallery) toasts() {
	c := ui.Current()
	section("Toast", "通知堆叠在窗口右下角，鼠标停留时暂停计时。", func() {
		row(func() {
			kumo.Button("默认").OnClick(func() {
				kumo.Notify("已保存", "设置已同步到所有区域。", kumo.ToastDefault)
			})
			kumo.Button("成功").OnClick(func() {
				kumo.Notify("部署成功", "api-gateway 已发布到 312 个城市。", kumo.ToastSuccess)
			})
			kumo.Button("信息").OnClick(func() {
				kumo.Notify("维护通知", "周六 02:00 UTC 计划维护。", kumo.ToastInfo)
			})
			kumo.Button("警告").OnClick(func() {
				kumo.Notify("证书即将过期", "还剩 7 天。", kumo.ToastWarning)
			})
			kumo.Button("错误").OnClick(func() {
				kumo.Notify("构建失败", "第 42 行存在语法错误。", kumo.ToastError)
			})
			kumo.Button("带操作").OnClick(func() {
				c.AddToast(ui.Toast{Title: "已删除 worker", Description: "cron-cleanup", Action: "撤销",
					OnAction: func() { kumo.Notify("已恢复", "", kumo.ToastSuccess) }})
			})
		})
	})
}

func (g *gallery) meters() {
	k := theme.Of()
	section("Meter", "", func() {
		kumo.Meter(42, kumo.MeterOptions{Label: "KV 读取"})
		kumo.Meter(7.6, kumo.MeterOptions{Label: "R2 存储", Max: 10, Value: "7.6 GB / 10 GB"})
		kumo.Meter(96, kumo.MeterOptions{Label: "请求配额", Color: k.Danger})
	})
}

func (g *gallery) empties() {
	section("Empty", "", func() {
		kumo.Empty(kumo.EmptyOptions{
			Icon: phosphor.Cube, Title: "还没有 Worker",
			Description: "用命令行创建第一个 Worker，或从模板开始。",
			CommandLine: "npm create cloudflare@latest",
			Contents: func() {
				kumo.Button("从模板创建", kumo.ButtonOptions{Variant: kumo.ButtonPrimary, Icon: phosphor.Plus})
				kumo.Button("查看文档")
			},
		})
	})
}

func (g *gallery) dialogs() {
	section("Dialog", "", func() {
		row(func() {
			kumo.Button("打开对话框").OnClick(func() {
				g.open.Set(true)
			})
			kumo.Button("删除…", kumo.ButtonOptions{Variant: kumo.ButtonDestructive}).OnClick(func() {
				g.alert.Set(true)
			})
		})
	})
	g.exampleDialogs()
}

func (g *gallery) exampleDialogs() {
	kumo.Dialog(g.open, kumo.DialogOptions{
		Title: "重命名 Worker", Description: "新名称会立即生效，旧的路由将被保留。",
		Footer: func() {
			kumo.Button("取消").OnClick(func() {
				g.open.Set(false)
			})
			kumo.Button("保存", kumo.ButtonOptions{Variant: kumo.ButtonPrimary}).OnClick(func() {
				g.open.Set(false)
				kumo.Notify("已重命名", g.name.Peek(), kumo.ToastSuccess)
			})
		},
	}, func() {
		kumo.Input(g.name, kumo.InputOptions{FieldOptions: kumo.FieldOptions{Label: "名称"}, AutoFocus: true})
	})
	kumo.Dialog(g.alert, kumo.DialogOptions{
		Alert: true, Size: kumo.SizeSM, HideClose: true,
		Title: "删除 api-gateway？", Description: "此操作无法撤销，所有路由将停止响应。",
		Footer: func() {
			kumo.Button("取消").OnClick(func() {
				g.alert.Set(false)
			})
			kumo.Button("删除", kumo.ButtonOptions{Variant: kumo.ButtonDestructive}).OnClick(func() {
				g.alert.Set(false)
				kumo.Notify("已删除", "api-gateway", kumo.ToastError)
			})
		},
	}, nil)
}

func (g *gallery) popovers() {
	section("Popover、DropdownMenu 与 Tooltip", "", func() {
		row(func() {
			b := kumo.Button("分享", kumo.ButtonOptions{Icon: phosphor.ShareNetwork})
			b.OnClick(func() {
				g.pop.Set(!g.pop.Peek())
			})
			kumo.Popover(b, g.pop, kumo.PopoverOptions{Title: "分享链接", Description: "任何拥有链接的人都能查看。", Width: 320}, func() {
				kumo.ClipboardText("https://dash.example.com/s/8f2k", kumo.ClipboardTextOptions{Size: kumo.SizeSM})
			})
			m := kumo.Button("操作", kumo.ButtonOptions{Icon: phosphor.DotsThree})
			m.OnClick(func() {
				g.menu.Set(!g.menu.Peek())
			})
			kumo.DropdownMenu(m, g.menu, []kumo.MenuItem{
				{Header: true, Label: "Worker"},
				{Label: "重命名", Icon: phosphor.PencilSimple, Shortcut: "⌘R", OnSelect: func() { g.open.Set(true) }},
				{Label: "复制", Icon: phosphor.Copy, Shortcut: "⌘D"},
				{Label: "收藏", Checked: g.starred},
				{Separator: true},
				{Label: "删除", Icon: phosphor.Trash, Danger: true, OnSelect: func() { g.alert.Set(true) }},
			})
			t := kumo.Button("悬停查看提示", kumo.ButtonOptions{Variant: kumo.ButtonGhost})
			kumo.Tooltip(t, "Tooltip 在指针停留 0.6 秒后出现")
		})
	})
	g.exampleDialogs()
}

func (g *gallery) tabsPage() {
	names := []string{"概览", "指标", "日志", "设置"}
	section("Segmented（默认）", "", func() {
		kumo.Tabs(g.tab, names)
		ui.Text(func() string { return "当前：" + names[g.tab.Get()] }).Style(style.TextColor(theme.Of().TextSubtle))
		kumo.Tabs(g.tab, names, kumo.TabsOptions{Size: kumo.SizeSM})
	})
	section("Underline", "", func() {
		kumo.Tabs(g.tab2, names, kumo.TabsOptions{Variant: kumo.TabsUnderline})
	})
}

func (g *gallery) navigation() {
	section("Breadcrumbs", "", func() {
		kumo.Breadcrumbs([]string{"账户", "Workers & Pages", "api-gateway", "设置"}, g.crumb)
	})
	section("Pagination", "", func() {
		kumo.Pagination(g.pageNo, kumo.PaginationOptions{PerPage: 20, Total: 238})
		kumo.Pagination(g.pageNo, kumo.PaginationOptions{PerPage: 20, Total: 238, Simple: true, HideSummary: true})
	})
	section("Collapsible", "", func() {
		kumo.Collapsible("高级设置", g.more, func() {
			kumo.Switch(g.beta, "兼容性标志 nodejs_compat")
			kumo.Text("这些设置会影响运行时行为。", kumo.TextOptions{Variant: kumo.TextSecondary})
		})
	})
}

func (g *gallery) cards() {
	ui.Row().Style(style.Gap(16), style.Width(style.Fill)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			kumo.LayerCard(kumo.LayerCardOptions{Title: "快速开始", Icon: phosphor.RocketLaunch, Actions: func() {
				kumo.Link("查看全部", "")
			}}, func() {
				kumo.Text("从模板创建 Worker", kumo.TextOptions{Bold: true})
				kumo.Text("几秒钟内部署到全球网络。", kumo.TextOptions{Variant: kumo.TextSecondary})
			})
		})
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			kumo.Surface().Style(style.Padding(16)).Style(style.Gap(8)).Children(func() {
				kumo.Text("Surface", kumo.TextOptions{Bold: true})
				kumo.Text("基础容器：base 底色、line 描边与轻阴影。", kumo.TextOptions{Variant: kumo.TextSecondary})
			})
		})
	})
}

func (g *gallery) tables() {
	cols := []kumo.TableColumn{{Header: "名称"}, {Header: "路由", Grow: 1.4}, {Header: "状态", Width: 110}, {Header: "请求数", Width: 110, Align: style.End}}
	kumo.LayerCard(kumo.LayerCardOptions{Title: "Workers"}, func() {
		kumo.Table(cols, len(g.rows), func(r, col int) {
			w := g.rows[r]
			switch col {
			case 0:
				kumo.Text(w.name, kumo.TextOptions{Bold: true})
			case 1:
				kumo.Text(w.route, kumo.TextOptions{Variant: kumo.TextMonoSecondary, Size: kumo.SizeSM, Truncate: true})
			case 2:
				v := kumo.BadgeSuccess
				switch w.status {
				case "构建中":
					v = kumo.BadgeWarning
				case "失败":
					v = kumo.BadgeError
				}
				kumo.Badge(w.status, kumo.BadgeOptions{Variant: v, Dot: true})
			case 3:
				kumo.Text(fmt.Sprint(w.requests))
			}
		}, kumo.TableOptions{Selected: func(r int) *ui.Signal[bool] { return g.rows[r].selected }})
	})
}

func (g *gallery) code() {
	section("CodeBlock", "", func() {
		kumo.CodeBlock(`export default {
  async fetch(request, env) {
    return new Response("Hello from the edge!");
  },
};`, kumo.CodeBlockOptions{Copy: true})
		ui.Row().Style(style.Gap(4), style.Align(style.Baseline), style.Wrap(true)).Children(func() {
			kumo.Text("行内代码：运行")
			kumo.Code("go tool mygo dev")
			kumo.Text("启动开发模式。")
		})
	})
}
