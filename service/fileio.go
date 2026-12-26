package service

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"compose-studio/util"
)

const maxComposeBytes = 10 << 20

// ReadComposeFile 读取 Compose 文件并去除 UTF-8 BOM。
func ReadComposeFile(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", util.NewError("FILE_NOT_FOUND", "找不到指定的 Compose 文件，文件可能已被移动或删除", err)
	}
	if info.IsDir() {
		return "", util.NewError("FILE_IS_DIR", "请选择具体的 YAML 文件，而不是文件夹", nil)
	}
	if info.Size() > maxComposeBytes {
		return "", util.NewError("FILE_TOO_LARGE", "文件超过 10MB，请确认选择的是 Compose 配置文件", nil)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", util.NewError("FILE_READ", "读取文件失败，请检查文件访问权限", err)
	}
	if !utf8.Valid(data) {
		return "", util.NewError("FILE_ENCODING", "文件编码不是 UTF-8，请先将文件另存为 UTF-8 编码", nil)
	}
	return strings.TrimPrefix(string(data), "\ufeff"), nil
}

// ReadEnvFile 读取同目录下的 .env 文件；不存在时返回空内容。
func ReadEnvFile(dir string) (string, string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", "", nil
	}
	path := filepath.Join(dir, ".env")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return path, "", nil
	}
	if err != nil {
		return path, "", util.NewError("ENV_READ", "无法读取同目录下的 .env 文件", err)
	}
	return path, strings.TrimPrefix(string(data), "\ufeff"), nil
}

// WriteComposeAtomic 安全写入 Compose 文件；覆盖已有文件前自动生成 .bak 备份。
func WriteComposeAtomic(path, content string) error {
	return writeAtomic(path, content)
}

// WriteEnvAtomic 安全写入 .env 文件。
func WriteEnvAtomic(path, content string) error {
	return writeAtomic(path, content)
}

func writeAtomic(path, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return util.NewError("DIR_CREATE", "无法创建目标目录，请检查路径是否有效", err)
	}
	if old, err := os.ReadFile(path); err == nil && len(old) > 0 && !bytes.Equal(old, []byte(content)) {
		_ = os.WriteFile(path+".bak", old, 0o644)
	}
	tmp, err := os.CreateTemp(dir, ".compose-*.tmp")
	if err != nil {
		return util.NewError("FILE_WRITE", "无法在目标目录创建临时文件，请检查目录写入权限", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return util.NewError("FILE_WRITE", "写入临时文件失败，磁盘空间可能不足", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return util.NewError("FILE_SYNC", "保存文件到磁盘失败", err)
	}
	if err := tmp.Close(); err != nil {
		return util.NewError("FILE_CLOSE", "关闭临时文件失败", err)
	}
	_ = os.Chmod(tmpName, 0o644)
	if err := os.Rename(tmpName, path); err != nil {
		// 某些 Windows 环境下重命名覆盖受限，回退为直接写入。
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return util.NewError("FILE_REPLACE", "替换目标文件失败，文件可能正被其他程序占用", err)
		}
	}
	return nil
}

// PrepareTempCompose 为 Docker CLI 创建临时 Compose 文件（执行完成后须调用 cleanup）。
func PrepareTempCompose(yamlText string) (string, func(), error) {
	dir, err := os.MkdirTemp("", "compose-studio-*")
	if err != nil {
		return "", func() {}, util.WrapError(err, "无法创建临时工作目录")
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	path := filepath.Join(dir, "compose.yaml")
	if err := os.WriteFile(path, []byte(yamlText), 0o600); err != nil {
		cleanup()
		return "", func() {}, util.WrapError(err, "无法准备临时 Compose 文件")
	}
	return path, cleanup, nil
}

// PrepareTempComposeWithEnv 写入临时 Compose 与 .env 文件。
func PrepareTempComposeWithEnv(yamlText, envText string) (string, func(), error) {
	path, cleanup, err := PrepareTempCompose(yamlText)
	if err != nil {
		return "", cleanup, err
	}
	if strings.TrimSpace(envText) != "" {
		envPath := filepath.Join(filepath.Dir(path), ".env")
		if err := os.WriteFile(envPath, []byte(envText), 0o600); err != nil {
			cleanup()
			return "", func() {}, util.WrapError(err, "无法准备临时 .env 文件")
		}
	}
	return path, cleanup, nil
}
