package repository

import (
	"context"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"

	"compose-studio/model"
	"compose-studio/util"
)

// TouchRecent 记录一次项目打开或保存；已存在的路径更新时间和数量但保留置顶状态。
func (s *Store) TouchRecent(ctx context.Context, path, name string, serviceCount int) error {
	if s == nil || s.db == nil || path == "" {
		return nil
	}
	_, err := s.db.Execute(ctx,
		`INSERT INTO recent_projects (path, name, service_count, pinned, last_opened)
		 VALUES (?, ?, ?, 0, ?)
		 ON CONFLICT(path) DO UPDATE SET name = excluded.name, service_count = excluded.service_count,
		 last_opened = excluded.last_opened`,
		path, name, serviceCount, formatTime(time.Now()))
	if err != nil {
		return util.NewError("DB_WRITE", "无法更新最近打开记录", err)
	}
	return nil
}

// ListRecent 读取最近项目，置顶项目优先，其余按最后打开时间倒序。
func (s *Store) ListRecent(ctx context.Context, limit int) ([]model.RecentProject, error) {
	if s == nil || s.db == nil {
		return []model.RecentProject{}, nil
	}
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.Query(ctx,
		`SELECT path, name, service_count, pinned, last_opened FROM recent_projects
		 ORDER BY pinned DESC, last_opened DESC LIMIT ?`, limit)
	if err != nil {
		return nil, util.NewError("DB_READ", "无法读取最近打开记录", err)
	}
	out := make([]model.RecentProject, 0, len(rows.Values))
	for _, v := range rows.Values {
		if len(v) < 5 {
			continue
		}
		out = append(out, model.RecentProject{
			Path:         asString(v[0]),
			Name:         asString(v[1]),
			ServiceCount: int(asInt64(v[2])),
			Pinned:       asInt64(v[3]) != 0,
			LastOpened:   parseTime(asString(v[4])),
		})
	}
	return out, nil
}

// LastOpenedPath returns the most recent path regardless of pinning.
func (s *Store) LastOpenedPath(ctx context.Context) (string, error) {
	if s == nil || s.db == nil {
		return "", nil
	}
	// The stored UTC timestamps have optional fractional seconds. Dropping Z
	// makes a whole second sort before the same second with a fraction.
	rows, err := s.db.Query(ctx, `SELECT path FROM recent_projects
		ORDER BY rtrim(last_opened, 'Z') DESC, id DESC LIMIT 1`)
	if err != nil {
		return "", util.NewError("DB_READ", "无法读取上次打开的项目", err)
	}
	if len(rows.Values) == 0 || len(rows.Values[0]) == 0 {
		return "", nil
	}
	return asString(rows.Values[0][0]), nil
}

// TogglePinRecent 切换最近项目的收藏置顶状态。
func (s *Store) TogglePinRecent(ctx context.Context, path string, pinned bool) error {
	v := 0
	if pinned {
		v = 1
	}
	_, err := s.db.Execute(ctx, `UPDATE recent_projects SET pinned = ? WHERE path = ?`, v, path)
	if err != nil {
		return util.NewError("DB_WRITE", "无法更新项目收藏状态", err)
	}
	return nil
}

// RemoveRecent 移除单条最近记录（不删除磁盘文件）。
func (s *Store) RemoveRecent(ctx context.Context, path string) error {
	_, err := s.db.Execute(ctx, `DELETE FROM recent_projects WHERE path = ?`, path)
	if err != nil {
		return util.NewError("DB_WRITE", "无法移除最近记录", err)
	}
	return nil
}

// ClearRecent 清空最近打开列表（不影响快照）。
func (s *Store) ClearRecent(ctx context.Context) error {
	_, err := s.db.Execute(ctx, `DELETE FROM recent_projects`)
	if err != nil {
		return util.NewError("DB_WRITE", "无法清空最近记录", err)
	}
	return nil
}

// SaveSnapshotWithRecent 在事务中同时写入快照与最近记录，避免状态不一致。
func (s *Store) SaveSnapshotWithRecent(ctx context.Context, snap model.Snapshot, path, name string) error {
	if s == nil || s.db == nil {
		return util.NewError("DB_CLOSED", "本地数据库尚未初始化", nil)
	}
	err := s.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		if _, err := tx.Execute(
			`INSERT INTO snapshots (project_key, label, note, yaml_content, env_content, service_count, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			snap.ProjectKey, snap.Label, snap.Note, snap.YAML, snap.Env, snap.ServiceCount, formatTime(time.Now())); err != nil {
			return err
		}
		if path != "" {
			if _, err := tx.Execute(
				`INSERT INTO recent_projects (path, name, service_count, pinned, last_opened)
				 VALUES (?, ?, ?, 0, ?)
				 ON CONFLICT(path) DO UPDATE SET name = excluded.name, service_count = excluded.service_count,
				 last_opened = excluded.last_opened`,
				path, name, snap.ServiceCount, formatTime(time.Now())); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return util.NewError("DB_WRITE", "保存版本快照失败", err)
	}
	return nil
}
