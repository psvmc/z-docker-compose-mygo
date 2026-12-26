package repository

import (
	"context"
	"time"

	"compose-studio/model"
	"compose-studio/util"
)

// SaveSnapshot 保存一份配置快照并返回主键 ID。
func (s *Store) SaveSnapshot(ctx context.Context, snap model.Snapshot) (int64, error) {
	if s == nil || s.db == nil {
		return 0, util.NewError("DB_CLOSED", "本地数据库尚未初始化", nil)
	}
	now := snap.CreatedAt
	if now.IsZero() {
		now = time.Now()
	}
	res, err := s.db.Execute(ctx,
		`INSERT INTO snapshots (project_key, label, note, yaml_content, env_content, service_count, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		snap.ProjectKey, snap.Label, snap.Note, snap.YAML, snap.Env, snap.ServiceCount, formatTime(now))
	if err != nil {
		return 0, util.NewError("DB_WRITE", "保存配置快照失败", err)
	}
	// 每个项目最多保留 80 份快照，超出自动清理最旧记录。
	_, _ = s.db.Execute(ctx,
		`DELETE FROM snapshots WHERE project_key = ? AND id NOT IN (
			SELECT id FROM snapshots WHERE project_key = ? ORDER BY id DESC LIMIT 80
		)`, snap.ProjectKey, snap.ProjectKey)
	return res.LastInsertID, nil
}

// ListSnapshots 按项目读取快照；projectKey 为空时返回最近 50 条全部快照。
func (s *Store) ListSnapshots(ctx context.Context, projectKey string, limit int) ([]model.Snapshot, error) {
	if s == nil || s.db == nil {
		return []model.Snapshot{}, nil
	}
	if limit <= 0 {
		limit = 50
	}
	query := `SELECT id, project_key, label, note, yaml_content, env_content, service_count, created_at
		FROM snapshots ORDER BY id DESC LIMIT ?`
	args := []any{limit}
	if projectKey != "" {
		query = `SELECT id, project_key, label, note, yaml_content, env_content, service_count, created_at
			FROM snapshots WHERE project_key = ? ORDER BY id DESC LIMIT ?`
		args = []any{projectKey, limit}
	}
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, util.NewError("DB_READ", "读取版本快照列表失败", err)
	}
	return scanSnapshots(rows.Values), nil
}

func scanSnapshots(values [][]any) []model.Snapshot {
	out := make([]model.Snapshot, 0, len(values))
	for _, v := range values {
		if len(v) < 8 {
			continue
		}
		out = append(out, model.Snapshot{
			ID:           asInt64(v[0]),
			ProjectKey:   asString(v[1]),
			Label:        asString(v[2]),
			Note:         asString(v[3]),
			YAML:         asString(v[4]),
			Env:          asString(v[5]),
			ServiceCount: int(asInt64(v[6])),
			CreatedAt:    parseTime(asString(v[7])),
		})
	}
	return out
}

// GetSnapshot 根据 ID 读取单份快照完整内容。
func (s *Store) GetSnapshot(ctx context.Context, id int64) (model.Snapshot, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, project_key, label, note, yaml_content, env_content, service_count, created_at
		 FROM snapshots WHERE id = ?`, id)
	if err != nil {
		return model.Snapshot{}, util.NewError("DB_READ", "读取快照内容失败", err)
	}
	items := scanSnapshots(rows.Values)
	if len(items) == 0 {
		return model.Snapshot{}, util.NewError("SNAPSHOT_MISSING", "该快照不存在或已被清理", nil)
	}
	return items[0], nil
}

// DeleteSnapshot 删除指定快照。
func (s *Store) DeleteSnapshot(ctx context.Context, id int64) error {
	if _, err := s.db.Execute(ctx, `DELETE FROM snapshots WHERE id = ?`, id); err != nil {
		return util.NewError("DB_WRITE", "删除版本快照失败", err)
	}
	return nil
}
