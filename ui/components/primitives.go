// Package components 提供 ZCompose 可复用的原生 UI 公共组件。
package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/ui/styles"
)

type tonePalette struct{ bg, fg, border, dot s.Color }

func toneOf(tone string) tonePalette {
	switch tone {
	case "ok", "success":
		return tonePalette{s.LightDark(s.Hex("#E8F8F2"), s.Hex("#10352B")), s.LightDark(s.Hex("#067647"), s.Hex("#4ADE80")), s.LightDark(s.Hex("#B7EED8"), s.Hex("#1E5C4A")), s.Hex("#10B981")}
	case "warn", "warning":
		return tonePalette{s.LightDark(s.Hex("#FFFBEB"), s.Hex("#2C2412")), s.LightDark(s.Hex("#B45309"), s.Hex("#FBBF24")), s.LightDark(s.Hex("#FDE68A"), s.Hex("#5C4718")), s.Hex("#F59E0B")}
	case "error", "danger", "fail":
		return tonePalette{s.LightDark(s.Hex("#FEF2F2"), s.Hex("#301A1D")), s.LightDark(s.Hex("#B42318"), s.Hex("#F87171")), s.LightDark(s.Hex("#FECACA"), s.Hex("#5E282D")), s.Hex("#EF4444")}
	case "blue", "info":
		return tonePalette{s.LightDark(s.Hex("#EFF6FF"), s.Hex("#14283A")), s.LightDark(s.Hex("#1D4ED8"), s.Hex("#60A5FA")), s.LightDark(s.Hex("#BFDBFE"), s.Hex("#1F4466")), s.Hex("#3B82F6")}
	case "accent":
		return tonePalette{s.LightDark(s.Hex("#E6F8F3"), s.Hex("#113B34")), s.LightDark(s.Hex("#0F766E"), s.Hex("#5EEAD4")), s.LightDark(s.Hex("#B8EDE0"), s.Hex("#1D5B50")), s.Hex("#14B8A6")}
	default:
		return tonePalette{s.LightDark(s.Hex("#F1F5F5"), s.Hex("#1B292C")), s.LightDark(s.Hex("#4B6462"), s.Hex("#B4CCC8")), s.Palette.Border, s.Hex("#94A3B8")}
	}
}

func Card(fn func()) ui.Element { return ui.Column().Style(styles.Card).Children(fn) }

func CardTight(fn func()) ui.Element { return ui.Column().Style(styles.CardTight).Children(fn) }

func ListCard(fn func()) ui.Element { return ui.Column().Style(styles.ListCard).Children(fn) }

func Divider() ui.Element { return ui.Box().Style(styles.Divider) }

// CardHeader 显示卡片标题、说明与右侧操作区。
func CardHeader(title, subtitle string, trailing ...func()) ui.Element {
	return ui.Row().Style(styles.PanelRow, s.Wrap(false)).Children(func() {
		ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(styles.CardTitle).Role(ui.RoleHeading).Level(2)
			if subtitle != "" {
				ui.Text(subtitle).Style(styles.Subtitle)
			}
		})
		if len(trailing) > 0 && trailing[0] != nil {
			ui.Row().Style(styles.Row, s.Gap(8)).Children(trailing[0])
		}
	})
}

// SectionHeader 显示页面标题、说明与右侧操作区。
func SectionHeader(title, subtitle string, actions ...func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(16), s.Wrap(true)).Children(func() {
		ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(styles.PageTitle).Role(ui.RoleHeading).Level(1)
			ui.Text(subtitle).Style(styles.PageSubtitle)
		})
		if len(actions) > 0 && actions[0] != nil {
			ui.Row().Style(styles.Row, s.Gap(8), s.Justify(s.End)).Children(actions[0])
		}
	})
}

// StatusPill 显示带状态圆点的胶囊标签。
func StatusPill(text, tone string) ui.Element {
	return StatusPillFunc(func() string { return text }, func() string { return tone })
}

// StatusPillFunc 支持动态文本与动态色调的状态胶囊。
func StatusPillFunc(text, tone func() string) ui.Element {
	look := s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Padding(3, 9), s.Radius(999),
		s.BorderWidth(1), s.NoWrap(true))
	return ui.Row().Style(look, s.Dynamic(func() s.Attr {
		p := toneOf(tone())
		return s.Of(s.Background(p.bg), s.BorderColor(p.border), s.TextColor(p.fg))
	})).Children(func() {
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(999), s.Dynamic(func() s.Attr {
			return s.Background(toneOf(tone()).dot)
		}))
		ui.Text(text).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.NoWrap(true))
	})
}

func Chip(text string) ui.Element { return ui.Text(text).Style(styles.Chip).TooltipTruncated() }

func ChipFunc(text func() string) ui.Element {
	return ui.Text(text).Style(styles.Chip).TooltipTruncated()
}

func PortChip(port string) ui.Element {
	return ui.Text(port).Style(styles.PortChip).TruncateMiddle().TooltipTruncated()
}

func IconTile(iconSVG *ui.SVG, tone string) ui.Element {
	p := toneOf(tone)
	return ui.Row().Style(styles.IconBox, s.Background(p.bg), s.TextColor(p.fg)).Children(func() {
		ui.Icon(iconSVG).Style(s.Width(18), s.Height(18))
	})
}

// StatCard 是仪表盘统计卡片。
func StatCard(iconSVG *ui.SVG, label string, value *ui.Memo[int], footnote, tone string) ui.Element {
	return ui.Column().Style(styles.StatCardBox).Children(func() {
		ui.Row().Style(styles.PanelRow, s.Wrap(false)).Children(func() {
			ui.Text(label).Style(styles.Subtitle, s.FontWeight(s.Medium))
			IconTile(iconSVG, tone).Style(s.Width(32), s.Height(32), s.Radius(9))
		})
		ui.Textf("%d", value).Style(styles.StatValue)
		ui.Text(footnote).Style(styles.Caption)
	})
}

// EmptyState 是列表为空时的友好占位提示。
func EmptyState(iconSVG *ui.SVG, title, desc string, action func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(9), s.Padding(28, 20)).Children(func() {
		ui.Row().Style(s.Width(46), s.Height(46), s.Radius(14), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.LightDark(s.Hex("#EFF8F5"), s.Hex("#1A2E2B"))), s.TextColor(s.Palette.Accent)).Children(func() {
			ui.Icon(iconSVG).Style(s.Width(22), s.Height(22))
		})
		ui.Text(title).Style(styles.CardTitle)
		ui.Text(desc).Style(styles.Subtitle, s.TextAlign(s.Center))
		if action != nil {
			action()
		}
	})
}

// Field 包装带标签与辅助说明的表单项。
func Field(label, hint string, content func()) ui.Element {
	return ui.Column().Style(styles.FieldGroup).Children(func() {
		ui.Text(label).Style(styles.FieldLabel)
		content()
		if hint != "" {
			ui.Text(hint).Style(styles.Caption)
		}
	})
}

// TextField 是一行式文本输入表单项。
func TextField(label, placeholder string, value *ui.Signal[string]) ui.Element {
	return Field(label, "", func() {
		ui.TextInput(value).Placeholder(placeholder).Label(label).Style(styles.Input)
	})
}

// SwitchRow 是带说明与开关的设置行。
func SwitchRow(label, desc string, on *ui.Signal[bool]) ui.Element {
	return ui.Row().Style(styles.SwitchRow).Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(label).Style(styles.Body, s.FontWeight(s.Medium))
			if desc != "" {
				ui.Text(desc).Style(styles.Caption)
			}
		})
		ui.Switch(on, "").Label(label)
	})
}

// CodeBlock 显示等宽深色代码或命令输出。
func CodeBlock(text any) ui.Element {
	return ui.Column().Style(styles.CodeBlock).Children(func() {
		switch v := text.(type) {
		case string:
			ui.Text(v).Style(styles.CodeText)
		case *ui.Signal[string]:
			ui.Text(v).Style(styles.CodeText)
		case func() string:
			ui.Text(v).Style(styles.CodeText)
		}
	})
}
