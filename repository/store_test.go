package repository

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"compose-studio/model"
)

func TestStoreLifecycle(t *testing.T) {
	s, err := OpenPath(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	defer s.Close()
	ctx := context.Background()

	if err := s.TouchRecent(ctx, "D:/demo/compose.yml", "demo", 2); err != nil {
		t.Fatal(err)
	}
	if err := s.TouchRecent(ctx, "D:/demo/compose.yml", "demo-renamed", 3); err != nil {
		t.Fatal(err)
	}
	if err := s.TogglePinRecent(ctx, "D:/demo/compose.yml", true); err != nil {
		t.Fatal(err)
	}
	recents, err := s.ListRecent(ctx, 10)
	if err != nil || len(recents) != 1 || recents[0].Name != "demo-renamed" || !recents[0].Pinned || recents[0].ServiceCount != 3 {
		t.Fatalf("最近记录异常: %+v err=%v", recents, err)
	}

	id, err := s.SaveSnapshot(ctx, model.Snapshot{
		ProjectKey: "k1", Label: "初始版本", Note: "测试", YAML: "services: {}", Env: "A=1", ServiceCount: 1, CreatedAt: time.Now(),
	})
	if err != nil || id <= 0 {
		t.Fatalf("保存快照失败: %d %v", id, err)
	}
	snaps, err := s.ListSnapshots(ctx, "k1", 10)
	if err != nil || len(snaps) != 1 || snaps[0].YAML != "services: {}" {
		t.Fatalf("快照列表异常: %+v %v", snaps, err)
	}
	got, err := s.GetSnapshot(ctx, id)
	if err != nil || got.Env != "A=1" {
		t.Fatalf("快照详情异常: %+v %v", got, err)
	}
	if err := s.DeleteSnapshot(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetSnapshot(ctx, id); err == nil {
		t.Fatal("已删除快照不应再被读到")
	}

	if err := s.SetSetting(ctx, "theme", "system"); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.GetSetting(ctx, "theme"); v != "system" {
		t.Fatalf("设置读取不符: %s", v)
	}
	tid, err := s.SaveCustomTemplate(ctx, model.CustomTemplate{Name: "自定义模板", Category: "团队", YAML: "services: {}"})
	if err != nil || tid <= 0 {
		t.Fatalf("保存模板失败: %v", err)
	}
	tpls, err := s.ListCustomTemplates(ctx)
	if err != nil || len(tpls) != 1 || tpls[0].Category != "团队" {
		t.Fatalf("自定义模板列表异常: %+v %v", tpls, err)
	}
}
