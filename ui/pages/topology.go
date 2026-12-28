package pages

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/service"
	"compose-studio/ui/components"
	"compose-studio/ui/styles"
)

type topoPoint struct{ x, y float32 }

type topoEdge struct {
	x0, y0, x1, y1 float32
	from, to       string
}

// TopologyPage 以分层 DAG 画布展示 depends_on 依赖关系，点击卡片直接进入服务编辑。
func TopologyPage(st *State) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(14), s.Padding(22, styles.PageSidePadding, 20, styles.PageSidePadding)).Children(func() {
		ui.Row().Style(styles.PanelRow, s.Wrap(false)).Children(func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text("服务依赖拓扑").Style(styles.PageTitle).Role(ui.RoleHeading).Level(1)
				ui.Text("按 depends_on 拓扑分层从左向右推进：左侧先启动，右侧后启动。点击任意卡片可直接编辑该服务。").Style(styles.Subtitle)
			})
			ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
				components.StatusPillFunc(func() string { return itoa(st.ServiceCount.Get()) + " 个节点" }, func() string { return "accent" })
				components.StatusPillFunc(func() string { return itoa(st.DepCount.Get()) + " 条依赖" }, func() string { return "blue" })
				components.SecondaryIcon(components.Plus, "添加服务", func() { st.NewServiceOpen.Set(true) })
			})
		})

		components.CardTight(func() {
			ui.Row().Style(styles.Row, s.Justify(s.SpaceBetween)).Children(func() {
				ui.Row().Style(styles.RowNoWrap).Children(func() {
					ui.Box().Style(s.Width(22), s.Height(2), s.Background(s.Hex("#14B8A6")))
					ui.Text("箭头方向：被依赖方 → 依赖方").Style(styles.Caption)
					components.Chip("层次布局自动避让")
				})
				components.GhostBtn("前往服务编排编辑配置", func() { st.Router.Push("/services") })
			})
		})

		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				st.DocYAML.Get() // 仅拓扑结构刷新时重建画布
				p := service.ParseCompose(st.DocYAML.Peek())
				if len(p.Services) == 0 {
					components.EmptyState(components.Topology, "暂无拓扑节点", "添加服务后即可生成依赖关系拓扑图。", func() {
						components.PrimaryIcon(components.Plus, "新建服务", func() { st.NewServiceOpen.Set(true) })
					})
					return
				}
				layers := service.BuildTopology(p)
				renderTopologyCanvas(st, p, layers)
			})
		})
	})
}

func renderTopologyCanvas(st *State, p model.Project, layers []service.TopologyLayer) {
	const (
		cardW  = float32(248)
		cardH  = float32(164)
		colGap = float32(86)
		rowGap = float32(34)
		leftX  = float32(24)
		topY   = float32(56)
	)
	maxRows := 1
	for _, l := range layers {
		if len(l.Services) > maxRows {
			maxRows = len(l.Services)
		}
	}
	canvasW := leftX*2 + float32(len(layers))*cardW + float32(len(layers)-1)*colGap
	canvasH := topY + float32(maxRows)*cardH + float32(maxRows-1)*rowGap + 34
	if canvasW < 820 {
		canvasW = 820
	}
	if canvasH < 430 {
		canvasH = 430
	}

	pos := map[string]topoPoint{}
	for i, layer := range layers {
		for j, svc := range layer.Services {
			pos[svc.Name] = topoPoint{
				x: leftX + float32(i)*(cardW+colGap),
				y: topY + float32(j)*(cardH+rowGap),
			}
		}
	}
	edges := []topoEdge{}
	for _, svc := range p.Services {
		p1, ok1 := pos[svc.Name]
		if !ok1 {
			continue
		}
		for _, dep := range svc.DependsOn {
			if p0, ok0 := pos[dep]; ok0 {
				edges = append(edges, topoEdge{
					x0: p0.x + cardW, y0: p0.y + cardH/2,
					x1: p1.x, y1: p1.y + cardH/2,
					from: dep, to: svc.Name,
				})
			}
		}
	}

	ui.ScrollView().Style(styles.ToolScroll).Children(func() {
		ui.Column().Style(s.Width(canvasW), s.Height(canvasH), s.Gap(0), s.Padding(0)).Children(func() {
			// 底层：分层背景带与贝塞尔依赖连线
			ui.Box().Style(s.Width(canvasW), s.Height(canvasH), s.Position(s.Absolute), s.Left(0), s.Top(0)).
				PassThrough(true).
				Draw(func(pa *ui.Painter, box ui.Rect) {
					ox, oy := box.X, box.Y
					for i := range layers {
						bx := leftX + float32(i)*(cardW+colGap) - 14
						pa.Fill(ui.Rect{X: ox + bx, Y: oy + 44, W: cardW + 28, H: canvasH - 66}, s.RGBA(13, 148, 136, 0.045), 14)
					}
					for _, e := range edges {
						mx := (e.x0 + e.x1) / 2
						path := new(ui.Path).MoveTo(ox+e.x0, oy+e.y0).CubeTo(ox+mx, oy+e.y0, ox+mx, oy+e.y1, ox+e.x1, oy+e.y1)
						pa.StrokePath(path, 2.2, s.RGBA(20, 184, 166, 0.62))
						pa.Fill(ui.Rect{X: ox + e.x0 - 3.5, Y: oy + e.y0 - 3.5, W: 7, H: 7}, s.Hex("#14B8A6"), 3.5)
						pa.Fill(ui.Rect{X: ox + e.x1 - 4, Y: oy + e.y1 - 4, W: 8, H: 8}, s.Hex("#0D9488"), 4)
					}
				})

			for i, layer := range layers {
				x := leftX + float32(i)*(cardW+colGap)
				ui.Column().Style(s.Position(s.Absolute), s.Left(x), s.Top(8), s.Width(cardW), s.Gap(2)).Children(func() {
					ui.Text(layerCaption(i, len(layers))).Style(styles.Caption, s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
					ui.Text(fmt.Sprintf("%d 个服务节点", len(layer.Services))).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				})
			}
			for _, svc := range p.Services {
				pt := pos[svc.Name]
				topoServiceCard(st, svc, pt.x, pt.y)
			}
		})
	})
}

func topoServiceCard(st *State, svc model.Service, x, y float32) {
	ui.Column().Style(styles.TopoCard, s.Position(s.Absolute), s.Left(x), s.Top(y),
		s.When(func() bool { return st.SelectedService.Get() == svc.Name }, styles.SelectedCard)).
		Label("编辑服务 " + svc.Name).Tooltip("点击进入服务图形编辑").OnClick(func() { st.GoService(svc.Name) }).Children(func() {
		ui.Row().Style(styles.RowNoWrap, s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Row().Style(styles.RowNoWrap, s.MinWidth(0)).Children(func() {
				ui.Icon(components.Boxes).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(s.Palette.Accent))
				ui.Text(svc.Name).Style(styles.CardTitle, styles.CompactText).TooltipTruncated()
			})
			ui.Icon(components.ChevronRight).Style(s.Width(14), s.Height(14), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		})
		ui.Text(imageOrBuild(svc)).Style(styles.Caption, styles.CompactText).TooltipTruncated()
		ui.Row().Style(styles.Row, s.Width(s.Fill), s.MinWidth(0), s.Gap(4)).Children(func() {
			if len(svc.Ports) == 0 {
				components.Chip("内部网络服务")
			}
			for i, p := range svc.Ports {
				if i >= 2 {
					break
				}
				components.PortChip(p)
			}
		})
		ui.Box().Style(s.Grow(1))
		depText := "基础入口服务 · 无前置依赖"
		if len(svc.DependsOn) > 0 {
			depText = "依赖：" + joinShort(svc.DependsOn, 3)
		}
		ui.Text(depText).Style(styles.Caption, styles.CompactText).TooltipTruncated()
	})
}

func layerCaption(i, total int) string {
	if i == 0 {
		return "LAYER 1 · 基础依赖层"
	}
	if i == total-1 && total > 1 {
		return fmt.Sprintf("LAYER %d · 上层入口与编排", i+1)
	}
	return fmt.Sprintf("LAYER %d · 应用中间层", i+1)
}

func joinShort(items []string, max int) string {
	if len(items) <= max {
		return joinStrings(items, ", ")
	}
	return joinStrings(items[:max], ", ") + fmt.Sprintf(" 等 %d 项", len(items))
}

func joinStrings(items []string, sep string) string {
	out := ""
	for i, s := range items {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
