package service

import (
	"bufio"
	"context"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"compose-studio/util"
)

// DockerEnv 描述本机 Docker 与 Compose CLI 可用性。
type DockerEnv struct {
	CLIAvailable   bool
	DaemonOK       bool
	ServerVersion  string
	ComposeVersion string
	Message        string
	CheckedAt      time.Time
}

// CheckDockerEnv 检测 docker 与 docker compose 是否可用。
func CheckDockerEnv(ctx context.Context) DockerEnv {
	res := DockerEnv{CheckedAt: time.Now()}
	dockerPath, err := exec.LookPath("docker")
	if err != nil {
		res.Message = "未在系统 PATH 中找到 docker 命令，请安装 Docker Desktop 或 Docker Engine 后重试。"
		return res
	}
	res.CLIAvailable = true
	vctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	verOut, err := runOnce(vctx, "version", "--format", "{{.Server.Version}}")
	if err != nil {
		res.Message = "Docker 客户端已安装（" + filepath.Base(dockerPath) + "），但守护进程未连接：" + strings.TrimSpace(lastLines(verOut, 2))
	} else {
		res.DaemonOK = true
		res.ServerVersion = strings.TrimSpace(verOut)
		res.Message = "Docker 守护进程连接正常，可以直接执行 Compose 运维操作。"
	}
	cOut, cErr := runOnce(vctx, "compose", "version", "--short")
	if cErr == nil {
		res.ComposeVersion = strings.TrimSpace(cOut)
	} else {
		res.Message += " 另外未检测到 Compose v2 插件（docker compose）。"
	}
	return res
}

func runOnce(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	configureChildProcess(cmd)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) <= n {
		return strings.TrimSpace(s)
	}
	return strings.Join(lines[len(lines)-n:], "；")
}

// RunComposeAction 在 goroutine 中调用 docker compose，通过 onOutput 流式回传输出。
// 临时文件总是基于当前编辑器中的 YAML 生成，因此未保存的修改也能先校验或部署。
func RunComposeAction(ctx context.Context, yamlText, envText, filePath, action string, onOutput func(string)) (string, error) {
	if _, err := exec.LookPath("docker"); err != nil {
		return "", util.NewError("DOCKER_MISSING", "未找到 docker 命令，请先安装并启动 Docker Desktop", nil)
	}
	workDir := ""
	if strings.TrimSpace(filePath) != "" {
		workDir = filepath.Dir(filePath)
	}
	if workDir == "" {
		workDir = "."
	}
	p := ParseCompose(yamlText)
	projectName := util.ComposeProjectName(ProjectNames(p, workDir))

	tmpFile, cleanup, err := PrepareTempComposeWithEnv(yamlText, envText)
	if err != nil {
		return "", err
	}
	defer cleanup()

	var sub []string
	switch action {
	case "config":
		sub = []string{"config", "--quiet"}
	case "config-verbose":
		sub = []string{"config"}
	case "up":
		sub = []string{"up", "-d", "--remove-orphans"}
	case "down":
		sub = []string{"down"}
	case "stop":
		sub = []string{"stop"}
	case "start":
		sub = []string{"start"}
	case "restart":
		sub = []string{"restart"}
	case "pull":
		sub = []string{"pull"}
	case "ps":
		sub = []string{"ps", "--format", "table {{.Name}}\t{{.Service}}\t{{.State}}\t{{.Status}}\t{{.Ports}}"}
	case "logs":
		sub = []string{"logs", "--no-color", "--tail", "200"}
	default:
		return "", util.NewError("ACTION_UNKNOWN", "不支持的 Docker Compose 操作："+action, nil)
	}
	args := []string{"compose", "--project-name", projectName, "--project-directory", workDir}
	if strings.TrimSpace(envText) != "" {
		args = append(args, "--env-file", filepath.Join(filepath.Dir(tmpFile), ".env"))
	}
	args = append(args, "-f", tmpFile)
	args = append(args, sub...)

	return streamCommand(ctx, workDir, onOutput, args)
}

func streamCommand(ctx context.Context, workDir string, onOutput func(string), args []string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Dir = workDir
	configureChildProcess(cmd)
	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		_ = pw.Close()
		_ = pr.Close()
		return "", util.NewError("DOCKER_START", "启动 Docker 进程失败，请检查 Docker 安装", err)
	}
	waitCh := make(chan error, 1)
	go func() {
		waitErr := cmd.Wait()
		_ = pw.CloseWithError(waitErr)
		waitCh <- waitErr
	}()

	lines := make(chan string, 256)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 4096), 256*1024)
		for sc.Scan() {
			select {
			case lines <- sc.Text() + "\n":
			case <-ctx.Done():
				return
			}
		}
		_ = pr.Close()
	}()

	var all strings.Builder
	var pending strings.Builder
	flush := func() {
		if pending.Len() > 0 && onOutput != nil {
			onOutput(pending.String())
			pending.Reset()
		}
	}
	ticker := time.NewTicker(120 * time.Millisecond)
	defer ticker.Stop()

	ch := lines
	for ch != nil {
		select {
		case line, ok := <-ch:
			if !ok {
				ch = nil
				flush()
				break
			}
			all.WriteString(line)
			pending.WriteString(line)
			if all.Len() > 2*1024*1024 {
				s := all.String()
				all.Reset()
				all.WriteString("…（早期输出已截断）…\n" + s[len(s)-1024*1024:])
			}
		case <-ticker.C:
			flush()
		case <-ctx.Done():
			_ = cmd.Process.Kill()
			<-waitCh
			flush()
			return all.String(), util.NewError("CANCELED", "操作已取消或超时", ctx.Err())
		}
	}
	waitErr := <-waitCh
	if ctx.Err() != nil {
		return all.String(), util.NewError("CANCELED", "操作已取消或超时", ctx.Err())
	}
	if waitErr != nil {
		return all.String(), util.NewError("DOCKER_EXIT", "Docker Compose 执行未成功："+lastLines(all.String(), 3), waitErr)
	}
	return all.String(), nil
}
