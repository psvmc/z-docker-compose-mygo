// Package styles 集中定义 ZCompose 的 MyGo 原生 UI 设计系统与主题。
// 所有可复用样式均通过 s.Of 创建；颜色使用 s.LightDark 自动适配系统深浅色。
package styles

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageSidePadding 是所有页面主体与顶栏统一的左右内边距，避免不同页面边缘错位。
const PageSidePadding = 28

var (
	Root = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal), s.Align(s.Stretch))

	// 左侧导航栏
	Sidebar = s.Of(s.Width(232), s.Height(s.Fill), s.Direction(s.Vertical), s.Padding(16, 14, 14, 14), s.Gap(4),
		s.Background(s.LightDark(s.Hex("#FBFDFD"), s.Hex("#111B1E"))),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border), s.NoShrink(true))
	BrandRow   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(11), s.Padding(2, 4, 18, 4), s.Width(s.Fill))
	BrandTitle = s.Of(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
	BrandSub   = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	NavCaption = s.Of(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted),
		s.Padding(12, 10, 5, 10), s.LetterSpacing(0.8))
	NavBase = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Gap(10),
		s.Padding(9, 11), s.Radius(9), s.BorderWidth(0), s.Background(s.Transparent),
		s.TextColor(s.LightDark(s.Hex("#476361"), s.Hex("#9AB8B5"))), s.FontSize(13), s.FontWeight(s.Medium),
		s.Hover(s.Background(s.LightDark(s.Hex("#EEF7F5"), s.Hex("#192A2D"))), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.LightDark(s.Hex("#E1F2EE"), s.Hex("#21363A")))))
	NavActive = s.Of(
		s.Background(s.LightDark(s.Hex("#E3F7F1"), s.Hex("#123A34"))),
		s.TextColor(s.LightDark(s.Hex("#0B7A6B"), s.Hex("#5EEAD4"))), s.FontWeight(s.Semibold))
	NavIcon      = s.Of(s.Width(17), s.Height(17), s.NoShrink(true))
	NavLabel     = s.Of(s.FontSize(13), s.Grow(1), s.NoWrap(true))
	SidebarSpace = s.Of(s.Grow(1))
	SidebarCard  = s.Of(s.Direction(s.Vertical), s.Gap(8), s.Padding(11, 12), s.Radius(11),
		s.Background(s.LightDark(s.Hex("#F0F9F6"), s.Hex("#152629"))),
		s.BorderWidth(1), s.BorderColor(s.LightDark(s.Hex("#D7F0E8"), s.Hex("#21403B"))))

	// 右侧主体
	Main   = s.Of(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Direction(s.Vertical), s.Align(s.Stretch), s.Background(s.Palette.Background))
	TopBar = s.Of(s.Width(s.Fill), s.Height(60), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Padding(0, PageSidePadding), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		s.Background(s.LightDark(s.Hex("#FFFFFF"), s.Hex("#131E21"))), s.NoShrink(true))
	TopTitle   = s.Of(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	TopPath    = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true), s.MaxWidth(360))
	ToolScroll = s.Of(s.Grow(1), s.Height(s.Fill), s.MinHeight(0), s.Width(s.Fill))
	PageCenter = s.Of(s.Width(s.Fill), s.Align(s.Center))
	// PageNarrow 保留独立命名，但左右边距与 Page 严格一致，避免窄页因居中产生额外侧向留白。
	Page       = s.Of(s.Width(s.Fill), s.MaxWidth(1380), s.Direction(s.Vertical), s.Gap(18), s.Padding(22, PageSidePadding, 32, PageSidePadding))
	PageNarrow = s.Of(s.Width(s.Fill), s.MaxWidth(1380), s.Direction(s.Vertical), s.Gap(18), s.Padding(22, PageSidePadding, 32, PageSidePadding))

	// 卡片容器
	ShadowSoft = s.BoxShadow{Y: 1, Blur: 4, Color: s.RGBA(15, 50, 45, 0.05)}
	Card       = s.Of(s.Direction(s.Vertical), s.Gap(14), s.Padding(18), s.Radius(14),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(ShadowSoft))
	CardTight = s.Of(Card, s.Gap(10), s.Padding(14))
	CardHover = s.Of(s.Hover(s.BorderColor(s.Palette.Accent), s.Background(s.LightDark(s.Hex("#FAFEFD"), s.Hex("#172629")))))
	ListCard  = s.Of(s.Direction(s.Vertical), s.Gap(0), s.Padding(4, 8), s.Radius(14),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(ShadowSoft))
	HeroCard = s.Of(s.Direction(s.Vertical), s.Gap(12), s.Padding(20, 22), s.Radius(16),
		s.Background(s.LightDark(s.Hex("#EAF9F4"), s.Hex("#102A26"))),
		s.BorderWidth(1), s.BorderColor(s.LightDark(s.Hex("#C4EFE2"), s.Hex("#1E4D45"))))
	PanelRow = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Wrap(true))

	// 网格
	StatGrid4    = s.Of(s.Columns(s.Repeat(4, s.Fr(1))), s.Gap(12), s.Width(s.Fill))
	StatCardBox  = s.Of(Card, s.Gap(6), s.Padding(12, 14), s.Radius(13))
	Grid2        = s.Of(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(14), s.Width(s.Fill), s.Align(s.Start))
	Grid3        = s.Of(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(14), s.Width(s.Fill), s.Align(s.Start))
	FormGrid2    = s.Of(s.Columns(s.Repeat(2, s.Fr(1))), s.GapX(16), s.GapY(12), s.Width(s.Fill), s.Align(s.Start))
	TemplateGrid = s.Of(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(16), s.Width(s.Fill), s.Align(s.Stretch))

	// 文字
	PageTitle    = s.Of(s.FontSize(23), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.LetterSpacing(-0.2))
	PageSubtitle = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.55))
	CardTitle    = s.Of(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	Body         = s.Of(s.FontSize(13), s.TextColor(s.Palette.Text), s.LineHeight(1.5))
	Subtitle     = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.45))
	Caption      = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	CompactText  = s.Of(s.MinWidth(0), s.MaxWidth(s.Fill), s.SingleLine(true))
	StatValue    = s.Of(s.FontSize(23), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.LetterSpacing(-0.4))
	Mono         = s.Of(s.Font("monospace"), s.FontSize(12), s.LineHeight(1.55))
	CodeBlock    = s.Of(s.Direction(s.Vertical), s.Gap(0), s.Padding(12, 14), s.Radius(10),
		s.Background(s.Hex("#0F1B1E")), s.BorderWidth(1), s.BorderColor(s.Hex("#22353A")))
	CodeText = s.Of(s.Font("monospace"), s.FontSize(12), s.TextColor(s.Hex("#C6F4EA")), s.LineHeight(1.6))

	// 行布局
	Row       = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Wrap(true))
	RowNoWrap = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8))
	Stack     = s.Of(s.Direction(s.Vertical), s.Gap(12), s.Width(s.Fill))
	Divider   = s.Of(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
	ListRow   = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
		s.Gap(12), s.Padding(12, 10), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))

	// 按钮
	BtnPrimary = s.Of(s.Padding(9, 15), s.Radius(9), s.FontSize(13), s.FontWeight(s.Semibold), s.BorderWidth(0),
		s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover)), s.Pressed(s.Background(s.Palette.AccentPressed)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(7))
	BtnSecondary = s.Of(s.Padding(8, 13), s.Radius(9), s.FontSize(12), s.FontWeight(s.Medium),
		s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.BorderStrong)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(6))
	BtnGhost = s.Of(s.Padding(7, 10), s.Radius(8), s.FontSize(12), s.FontWeight(s.Medium), s.BorderWidth(0),
		s.Background(s.Transparent), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(5))
	BtnDanger = s.Of(s.Padding(7, 10), s.Radius(8), s.FontSize(12), s.FontWeight(s.Medium), s.BorderWidth(1),
		s.BorderColor(s.LightDark(s.Hex("#FECACA"), s.Hex("#5F2A2A"))), s.Background(s.Transparent),
		s.TextColor(s.Palette.Danger),
		s.Hover(s.Background(s.LightDark(s.Hex("#FEF2F2"), s.Hex("#361D20")))),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(5))
	BtnSmall    = s.Of(s.Padding(5, 9), s.Radius(7), s.FontSize(11))
	BtnToolIcon = s.Of(s.Width(34), s.Height(32), s.Padding(0), s.Radius(8), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)))
	BtnIcon = s.Of(s.Width(30), s.Height(28), s.Padding(0), s.Radius(8), s.BorderWidth(0), s.Background(s.Transparent),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))

	// 表单与输入
	FieldGroup = s.Of(s.Direction(s.Vertical), s.Gap(6), s.Width(s.Fill), s.MinWidth(0))
	FieldLabel = s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
	Input      = s.Of(s.Width(s.Fill), s.MinWidth(0))
	SwitchRow  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12),
		s.Padding(8, 10), s.Radius(9), s.Background(s.LightDark(s.Hex("#F7FAFA"), s.Hex("#172326"))))

	// 图标与标签
	IconBox = s.Of(s.Width(36), s.Height(36), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
	Chip    = s.Of(CompactText, s.Padding(2, 8), s.Radius(6), s.FontSize(11), s.FontWeight(s.Medium),
		s.Background(s.LightDark(s.Hex("#EFF5F4"), s.Hex("#1E2E31"))), s.TextColor(s.Palette.TextMuted))
	PortChip = s.Of(CompactText, s.Padding(3, 8), s.Radius(6), s.FontSize(11), s.Font("monospace"),
		s.Background(s.LightDark(s.Hex("#E6F6F2"), s.Hex("#143831"))), s.TextColor(s.LightDark(s.Hex("#0F766E"), s.Hex("#5EEAD4"))))
	SelectListItem = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
		s.Padding(10, 12), s.Radius(10), s.Gap(10),
		s.Hover(s.Background(s.LightDark(s.Hex("#F1F8F6"), s.Hex("#1A2C2E")))))
	RecentItem = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
		s.Padding(10, 12), s.Radius(11), s.Gap(10), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.LightDark(s.Hex("#F0FBF7"), s.Hex("#18302B"))), s.BorderColor(s.Palette.Accent)))

	// 拓扑画布
	TopoCard = s.Of(s.Width(248), s.Height(164), s.Direction(s.Vertical), s.Gap(8), s.Padding(13, 14), s.Radius(13),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(ShadowSoft),
		s.Cursor(s.CursorPointer), s.Hover(s.BorderColor(s.Palette.Accent)))

	ToolbarCard = s.Of(CardTight, s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(false))

	SelectedCard = s.Of(
		s.BorderColor(s.Palette.Accent),
		s.Background(s.LightDark(s.Hex("#F0FBF7"), s.Hex("#152F2B"))))

	// 工作区专用布局
	WorkspaceSplit   = s.Of(s.Columns(s.Tracks(s.Fixed(272), s.Fr(1))), s.Gap(16), s.Width(s.Fill), s.Align(s.Start))
	ServiceListGroup = s.Of(s.Width(s.Fill), s.Direction(s.Vertical), s.Gap(8), s.Padding(8, 6))

	ServicesWorkspace = s.Of(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Direction(s.Horizontal),
		s.Align(s.Stretch), s.Gap(16), s.Padding(0, 0, 20, 0))
	ServiceListPane = s.Of(s.Width(276), s.NoShrink(true), s.Height(s.Fill), s.Direction(s.Vertical),
		s.Gap(0), s.Radius(14), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface), s.Shadow(ShadowSoft))
	ServiceListHeader = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Justify(s.SpaceBetween), s.Padding(12, 14), s.Gap(8))
	ServiceDetailScroll = s.Of(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))

	// 项目概览主内容网格（左右卡片等高拉伸）
	OverviewMainGrid    = s.Of(s.Columns(s.Tracks(s.Fr(1.45), s.Fr(1))), s.Gap(18), s.Width(s.Fill), s.Align(s.Stretch))
	OverviewCard        = s.Of(Card, s.Grow(1), s.Gap(14))
	OverviewServiceGrid = s.Of(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(12), s.Width(s.Fill), s.Align(s.Stretch))
	OverviewServiceItem = s.Of(CardTight, s.Gap(10), s.Padding(13, 14), s.Radius(12), s.Cursor(s.CursorPointer),
		s.Hover(s.BorderColor(s.Palette.Accent), s.Background(s.LightDark(s.Hex("#FAFEFD"), s.Hex("#162A29")))))
	SoftStrip = s.Of(s.Width(s.Fill), s.Direction(s.Vertical), s.Gap(6), s.Padding(12, 14), s.Radius(12),
		s.Background(s.LightDark(s.Hex("#F2FAF7"), s.Hex("#142A25"))),
		s.BorderWidth(1), s.BorderColor(s.LightDark(s.Hex("#DDF1EA"), s.Hex("#1E423A"))))
	MiniStatGrid = s.Of(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(8), s.Width(s.Fill), s.Align(s.Stretch))
	MiniStatBox  = s.Of(s.Direction(s.Vertical), s.Gap(4), s.Padding(10, 12), s.Radius(10),
		s.Background(s.LightDark(s.Hex("#F5F9F8"), s.Hex("#182A2D"))))

	// 通用分段标签（Segmented）：选中项主色背景 + 纯白文字（各页面统一复用）
	TabTrack = s.Of(s.Padding(5), s.Gap(6), s.Radius(12), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.LightDark(s.Hex("#ECF4F2"), s.Hex("#101C1F"))))
	TabItem = s.Of(s.Padding(8, 16), s.Radius(9), s.FontSize(13), s.FontWeight(s.Medium),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.LightDark(s.Hex("#DFEFEA"), s.Hex("#1C3336"))), s.TextColor(s.Palette.Text)),
		s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Hex("#FFFFFF")), s.FontWeight(s.Semibold),
			s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Spread: -1, Color: s.RGBA(13, 148, 136, 0.34)})))
)

// LightTheme 返回小清新浅色主题：薄荷青强调色 + 柔和冷灰背景。
func LightTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = s.Hex("#F3F7F6")
	t.Surface = s.Hex("#FFFFFF")
	t.SurfaceHover = s.Hex("#F1F8F6")
	t.SurfacePressed = s.Hex("#E4F2EE")
	t.Border = s.Hex("#E1EBE8")
	t.BorderStrong = s.Hex("#BFD3CE")
	t.Text = s.Hex("#132B29")
	t.TextMuted = s.Hex("#647E7B")
	t.Accent = s.Hex("#0D9488")
	t.AccentHover = s.Hex("#0F7C73")
	t.AccentPressed = s.Hex("#0B665E")
	t.AccentText = s.Hex("#FFFFFF")
	t.Success = s.Hex("#10B981")
	t.Warning = s.Hex("#D97706")
	t.Danger = s.Hex("#DC2626")
	t.Selection = s.RGBA(13, 148, 136, 0.16)
	t.Scrollbar = s.Hex("#C7D8D4")
	t.ScrollbarWidth = 8
	t.Radius = 9
	return t
}

// DarkTheme 返回清新深色主题：深墨青灰底 + 明亮薄荷青强调色。
func DarkTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = s.Hex("#0D1618")
	t.Surface = s.Hex("#142124")
	t.SurfaceHover = s.Hex("#1B2D31")
	t.SurfacePressed = s.Hex("#233A3E")
	t.Border = s.Hex("#24373B")
	t.BorderStrong = s.Hex("#385256")
	t.Text = s.Hex("#E5F3F1")
	t.TextMuted = s.Hex("#8DA9A5")
	t.Accent = s.Hex("#2DD4BF")
	t.AccentHover = s.Hex("#5EEAD4")
	t.AccentPressed = s.Hex("#14B8A6")
	t.AccentText = s.Hex("#042F2A")
	t.Success = s.Hex("#34D399")
	t.Warning = s.Hex("#FBBF24")
	t.Danger = s.Hex("#F87171")
	t.Selection = s.RGBA(45, 212, 191, 0.22)
	t.Scrollbar = s.Hex("#2E464B")
	t.ScrollbarWidth = 8
	t.Radius = 9
	return t
}
