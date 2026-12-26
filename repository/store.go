// Package repository 使用 MyGo 官方 SQLite 插件持久化本地数据。
// 所有 SQL 均使用参数化查询；SQLite 由 Zig 预编译原生模块提供，不依赖 cgo。
package repository

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/sqlite"

	"compose-studio/util"
)

// Store 封装本地 SQLite 数据库连接。
type Store struct {
	db *sqlite.DB
}

var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS recent_projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		path TEXT NOT NULL UNIQUE,
		name TEXT NOT NULL,
		service_count INTEGER NOT NULL DEFAULT 0,
		pinned INTEGER NOT NULL DEFAULT 0,
		last_opened TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS snapshots (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_key TEXT NOT NULL,
		label TEXT NOT NULL,
		note TEXT NOT NULL DEFAULT '',
		yaml_content TEXT NOT NULL,
		env_content TEXT NOT NULL DEFAULT '',
		service_count INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_snapshots_project ON snapshots(project_key, id DESC)`,
	`CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS custom_templates (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		category TEXT NOT NULL DEFAULT '自定义',
		yaml_content TEXT NOT NULL,
		created_at TEXT NOT NULL
	)`,
}

// Open 在应用用户数据目录打开数据库。
func Open() (*Store, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return nil, util.NewError("DATA_DIR", "无法获取系统应用数据目录", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, util.NewError("DATA_DIR", "无法创建本地数据库目录", err)
	}
	return OpenPath(filepath.Join(dir, "compose-studio.db"))
}

// OpenPath 打开指定路径的 SQLite 数据库；传入 ":memory:" 可用于测试。
func OpenPath(path string) (*Store, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := sqlite.Open(ctx, path, sqlite.OpenOptions{BusyTimeout: 5 * time.Second})
	if err != nil {
		return nil, util.NewError("DB_OPEN", "无法打开本地 SQLite 数据库", err)
	}
	for _, ddl := range schemaStatements {
		if _, err := db.Execute(ctx, ddl); err != nil {
			_ = db.Close()
			return nil, util.NewError("DB_SCHEMA", "初始化本地数据库表结构失败", err)
		}
	}
	return &Store{db: db}, nil
}

// Close 关闭数据库连接，可安全重复调用。
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTime(s string) time.Time {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.Local()
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.Local()
	}
	return time.Time{}
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	case nil:
		return ""
	default:
		return ""
	}
}

func asInt64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	default:
		return 0
	}
}
