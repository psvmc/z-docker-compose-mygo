package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"compose-studio/model"
	"compose-studio/ui/styles"
)

type kvRow struct {
	id      int
	key     *ui.Signal[string]
	val     *ui.Signal[string]
	noValue *ui.Signal[bool]
}

// KVEditorProps 配置键值对编辑器（环境变量、标签）。
type KVEditorProps struct {
	Title          string
	Hint           string
	KeyPlaceholder string
	ValPlaceholder string
	ShowInherit    bool
	Initial        []model.KV
	OnSave         func(items []model.KV) error
}

// KVEditor 管理本地草稿行，点击“应用”时一次性校验并写入 YAML。
func KVEditor(p KVEditorProps) ui.Element {
	rows := make([]*kvRow, 0, len(p.Initial))
	nextID := 1
	for _, kv := range p.Initial {
		rows = append(rows, &kvRow{
			id: nextID, key: ui.NewSignal(kv.Key), val: ui.NewSignal(kv.Value), noValue: ui.NewSignal(!kv.HasValue),
		})
		nextID++
	}
	rowsSig := ui.NewSignalFunc(rows, func(a, b []*kvRow) bool { return sameRowPtrs(a, b) })
	errMsg := ui.NewSignal("")

	collect := func() []model.KV {
		out := make([]model.KV, 0, len(rowsSig.Peek()))
		for _, r := range rowsSig.Peek() {
			k := r.key.Peek()
			if k == "" {
				continue
			}
			out = append(out, model.KV{Key: k, Value: r.val.Peek(), HasValue: !r.noValue.Peek()})
		}
		return out
	}
	save := func() {
		if p.OnSave == nil {
			return
		}
		if err := p.OnSave(collect()); err != nil {
			errMsg.Set(err.Error())
			return
		}
		errMsg.Set("")
	}

	return Card(func() {
		CardHeader(p.Title, p.Hint, func() {
			SecondaryIcon(Plus, "添加一行", func() {
				rowsSig.Update(func(xs []*kvRow) []*kvRow {
					r := &kvRow{id: nextID, key: ui.NewSignal(""), val: ui.NewSignal(""), noValue: ui.NewSignal(false)}
					nextID++
					return append(xs, r)
				})
			})
		})
		Divider()
		ui.Show(func() bool { return len(rowsSig.Get()) == 0 }, func() {
			ui.Text(p.Hint).Style(styles.Caption).Style(s.Padding(8, 2))
		})
		ui.For(rowsSig, func(r *kvRow) int { return r.id }, func(r *kvRow) {
			ui.Row().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.TextInput(r.key).Placeholder(p.KeyPlaceholder).Label("键名").Style(s.Width(200), s.NoShrink(true))
				ui.TextInput(r.val).OnSubmit(save).Placeholder(p.ValPlaceholder).Label("值").
					Disabled(r.noValue).Style(s.Grow(1), s.MinWidth(0))
				if p.ShowInherit {
					ui.Checkbox(r.noValue, "仅键名").Style(s.NoShrink(true))
				}
				IconBtn(Trash, "删除该键值", "删除此行", func() {
					rowsSig.Update(func(xs []*kvRow) []*kvRow {
						out := make([]*kvRow, 0, len(xs)-1)
						for _, x := range xs {
							if x.id != r.id {
								out = append(out, x)
							}
						}
						return out
					})
				})
			})
		})
		ui.Show(func() bool { return errMsg.Get() != "" }, func() {
			ui.Text(errMsg).Style(s.TextColor(s.Palette.Danger), s.FontSize(12)).Role(ui.RoleAlert)
		})
		ui.Row().Style(styles.Row, s.Justify(s.End)).Children(func() {
			PrimaryIcon(Check, "应用"+p.Title, save)
		})
	})
}

func sameRowPtrs(a, b []*kvRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

type strRow struct {
	id  int
	val *ui.Signal[string]
}

// ListEditorProps 配置字符串列表编辑器（端口、卷挂载、网络、依赖等）。
type ListEditorProps struct {
	Title         string
	Hint          string
	Placeholder   string
	Initial       []string
	Options       []string // 非空时使用下拉选择添加（如 depends_on、networks）
	QuickExamples []string // 快捷填入示例（如常见端口）
	OnSave        func(items []string) error
}

// StringListEditor 是支持内联编辑、快捷示例、下拉添加的列表编辑器。
func StringListEditor(p ListEditorProps) ui.Element {
	nextID := 1
	rows := make([]*strRow, 0, len(p.Initial))
	for _, s := range p.Initial {
		rows = append(rows, &strRow{id: nextID, val: ui.NewSignal(s)})
		nextID++
	}
	rowsSig := ui.NewSignalFunc(rows, func(a, b []*strRow) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
	newItem := ui.NewSignal("")
	selectedOpt := ui.NewSignal(pickFirst(p.Options))
	errMsg := ui.NewSignal("")

	collect := func() []string {
		out := make([]string, 0, len(rowsSig.Peek()))
		for _, r := range rowsSig.Peek() {
			out = append(out, r.val.Peek())
		}
		return out
	}
	save := func() {
		if p.OnSave == nil {
			return
		}
		if err := p.OnSave(collect()); err != nil {
			errMsg.Set(err.Error())
			return
		}
		errMsg.Set("")
	}
	appendItem := func(v string) {
		for _, x := range collect() {
			if x == v {
				return
			}
		}
		rowsSig.Update(func(xs []*strRow) []*strRow {
			r := &strRow{id: nextID, val: ui.NewSignal(v)}
			nextID++
			return append(xs, r)
		})
	}

	return Card(func() {
		CardHeader(p.Title, p.Hint, func() {
			PrimaryIcon(Check, "应用"+p.Title, save)
		})
		Divider()
		ui.Show(func() bool { return len(rowsSig.Get()) == 0 }, func() {
			ui.Text("暂未配置任何条目，可在下方添加。").Style(styles.Caption).Style(s.Padding(6, 2))
		})
		ui.For(rowsSig, func(r *strRow) int { return r.id }, func(r *strRow) {
			ui.Row().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.TextInput(r.val).OnSubmit(save).Placeholder(p.Placeholder).Label(p.Title+"条目").
					Style(s.Grow(1), s.MinWidth(0))
				IconBtn(Trash, "删除条目", "删除此项", func() {
					rowsSig.Update(func(xs []*strRow) []*strRow {
						out := make([]*strRow, 0, len(xs)-1)
						for _, x := range xs {
							if x.id != r.id {
								out = append(out, x)
							}
						}
						return out
					})
				})
			})
		})
		if len(p.Options) > 0 {
			ui.Row().Style(styles.RowNoWrap).Children(func() {
				ui.Select(selectedOpt, p.Options).Label("选择待添加项").Style(s.Grow(1))
				SecondaryIcon(Plus, "添加所选", func() {
					appendItem(selectedOpt.Peek())
				})
			})
		} else {
			ui.Row().Style(styles.RowNoWrap).Children(func() {
				ui.TextInput(newItem).Search().OnSubmit(func() {
					if newItem.Peek() != "" {
						appendItem(newItem.Peek())
						newItem.Set("")
					}
				}).Placeholder(p.Placeholder).Label("新增条目").
					Style(s.Grow(1), s.MinWidth(0))
				SecondaryIcon(Plus, "加入列表", func() {
					if newItem.Peek() != "" {
						appendItem(newItem.Peek())
						newItem.Set("")
					}
				})
			})
		}
		if len(p.QuickExamples) > 0 {
			ui.Row().Style(styles.Row).Children(func() {
				ui.Text("快捷填入：").Style(styles.Caption)
				for _, ex := range p.QuickExamples {
					ex := ex
					SecondaryBtn(ex, func() { appendItem(ex) }).Style(styles.BtnSmall)
				}
			})
		}
		ui.Show(func() bool { return errMsg.Get() != "" }, func() {
			ui.Text(errMsg).Style(s.TextColor(s.Palette.Danger), s.FontSize(12)).Role(ui.RoleAlert)
		})
	})
}

func pickFirst(opts []string) string {
	if len(opts) == 0 {
		return ""
	}
	return opts[0]
}
