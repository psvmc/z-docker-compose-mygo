package repository

import (
	"context"
	"time"

	"compose-studio/model"
	"compose-studio/util"
)

// GetSetting 读取字符串配置项；不存在时返回空字符串。
func (s *Store) GetSetting(ctx context.Context, key string) (string, error) {
	if s == nil || s.db == nil {
		return "", nil
	}
	rows, err := s.db.Query(ctx, `SELECT value FROM settings WHERE key = ?`, key)
	if err != nil {
		return "", util.NewError("DB_READ", "读取本地偏好设置失败", err)
	}
	if len(rows.Values) == 0 || len(rows.Values[0]) == 0 {
		return "", nil
	}
	return asString(rows.Values[0][0]), nil
}

// SetSetting 写入字符串配置项（存在则覆盖）。
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	if s == nil || s.db == nil {
		return nil
	}
	_, err := s.db.Execute(ctx,
		`INSERT INTO settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	if err != nil {
		return util.NewError("DB_WRITE", "保存本地偏好设置失败", err)
	}
	return nil
}

// SaveCustomTemplate 保存用户自定义模板。
func (s *Store) SaveCustomTemplate(ctx context.Context, t model.CustomTemplate) (int64, error) {
	if s == nil || s.db == nil {
		return 0, util.NewError("DB_CLOSED", "本地数据库尚未初始化", nil)
	}
	res, err := s.db.Execute(ctx,
		`INSERT INTO custom_templates (name, description, category, yaml_content, created_at)
		 VALUES (?, ?, ?, ?, ?)`, t.Name, t.Description, t.Category, t.YAML, formatTime(time.Now()))
	if err != nil {
		return 0, util.NewError("DB_WRITE", "保存自定义模板失败", err)
	}
	return res.LastInsertID, nil
}

// ListCustomTemplates 读取全部自定义模板。
func (s *Store) ListCustomTemplates(ctx context.Context) ([]model.CustomTemplate, error) {
	if s == nil || s.db == nil {
		return []model.CustomTemplate{}, nil
	}
	rows, err := s.db.Query(ctx,
		`SELECT id, name, description, category, yaml_content, created_at
		 FROM custom_templates ORDER BY id DESC`)
	if err != nil {
		return nil, util.NewError("DB_READ", "读取自定义模板失败", err)
	}
	out := make([]model.CustomTemplate, 0, len(rows.Values))
	for _, v := range rows.Values {
		if len(v) < 6 {
			continue
		}
		out = append(out, model.CustomTemplate{
			ID: asInt64(v[0]), Name: asString(v[1]), Description: asString(v[2]),
			Category: asString(v[3]), YAML: asString(v[4]), CreatedAt: parseTime(asString(v[5])),
		})
	}
	return out, nil
}

// DeleteCustomTemplate 删除自定义模板。
func (s *Store) DeleteCustomTemplate(ctx context.Context, id int64) error {
	if _, err := s.db.Execute(ctx, `DELETE FROM custom_templates WHERE id = ?`, id); err != nil {
		return util.NewError("DB_WRITE", "删除自定义模板失败", err)
	}
	return nil
}
