package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/ui/styles"
)

// PrimaryBtn 是主强调按钮。
func PrimaryBtn[V ui.StringValue](label V, onClick func()) ui.Element {
	return ui.PrimaryButton(label).Style(styles.BtnPrimary).OnClick(onClick)
}

// PrimaryIcon 是带前置图标的主按钮。
func PrimaryIcon(iconSVG *ui.SVG, label string, onClick func()) ui.Element {
	return ui.Button("").Label(label).Style(styles.BtnPrimary).OnClick(onClick).Children(func() {
		ui.Icon(iconSVG).Style(s.Width(14), s.Height(14))
		ui.Text(label).Style(s.NoWrap(true))
	})
}

// SecondaryBtn 是描边次按钮。
func SecondaryBtn[V ui.StringValue](label V, onClick func()) ui.Element {
	return ui.Button(label).Style(styles.BtnSecondary).OnClick(onClick)
}

// SecondaryIcon 是带图标的次按钮。
func SecondaryIcon(iconSVG *ui.SVG, label string, onClick func()) ui.Element {
	return ui.Button("").Label(label).Style(styles.BtnSecondary).OnClick(onClick).Children(func() {
		ui.Icon(iconSVG).Style(s.Width(14), s.Height(14))
		ui.Text(label).Style(s.NoWrap(true))
	})
}

// GhostBtn 是低强调文字按钮。
func GhostBtn[V ui.StringValue](label V, onClick func()) ui.Element {
	return ui.Button(label).Style(styles.BtnGhost).OnClick(onClick)
}

// DangerBtn 是危险操作按钮（描边红字）。
func DangerBtn(label string, onClick func()) ui.Element {
	return ui.Button(label).Style(styles.BtnDanger).OnClick(onClick)
}

// SmallBtn 是小号描边按钮。
func SmallBtn(label string, onClick func()) ui.Element {
	return ui.Button(label).Style(styles.BtnSecondary, styles.BtnSmall).OnClick(onClick)
}

// IconBtn 是仅显示图标的按钮，必须提供无障碍名称。
func IconBtn(iconSVG *ui.SVG, label, tip string, onClick func()) ui.Element {
	return ui.Button("").Label(label).Tooltip(tip).Style(styles.BtnIcon).OnClick(onClick).Children(func() {
		ui.Icon(iconSVG).Style(s.Width(15), s.Height(15))
	})
}
