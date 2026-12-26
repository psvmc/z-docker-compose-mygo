package pages

import (
	"context"
	"fmt"
	"strings"
	"time"

	"compose-studio/service"
)

// CheckDockerAsync 在 goroutine 中检测 Docker 与 Compose CLI 环境。
func (st *State) CheckDockerAsync() {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		env := service.CheckDockerEnv(ctx)
		st.post(func() { st.DockerEnv.Set(env) })
	}()
}

// RunDockerAsync 启动 Docker Compose 任务并通过 c.Post 流式回写输出。
func (st *State) RunDockerAsync(action, label string) {
	if st.DockerRunning.Peek() {
		st.Notify("info", "已有 Docker 任务正在执行，请先等待完成或点击「终止任务」")
		return
	}
	p := service.ParseCompose(st.DocYAML.Peek())
	if p.ParseErr != "" {
		st.Notify("error", "YAML 存在语法错误，请先修复后再执行 Docker 操作")
		return
	}
	if action == "down" || action == "stop" {
		if st.ConfirmDown.Peek() {
			msg := "即将停止并移除当前编排创建的容器与默认网络（不会删除命名数据卷）。项目：" + service.ProjectNames(p, st.projectDir())
			if action == "stop" {
				msg = "将停止当前项目的所有运行容器。项目：" + service.ProjectNames(p, st.projectDir())
			}
			st.AskConfirm("确认执行「"+label+"」？", msg, func() { st.startDocker(action, label) })
			return
		}
	}
	st.startDocker(action, label)
}

func (st *State) startDocker(action, label string) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	st.dockerCancel = cancel
	st.DockerRunning.Set(true)
	st.DockerAction.Set(label)
	yamlText := st.DocYAML.Peek()
	envText := st.EnvContent.Peek()
	filePath := st.FilePath.Peek()
	st.DockerOutput.Set(fmt.Sprintf("正在执行：docker compose %s\n项目：%s\n时间：%s\n%s\n",
		label, st.ProjectName.Peek(), time.Now().Format("15:04:05"), strings.Repeat("─", 56)))
	if st.Router.Path() != "/validate" {
		st.Router.Push("/validate")
	}
	go func() {
		defer cancel()
		_, err := service.RunComposeAction(ctx, yamlText, envText, filePath, action, func(chunk string) {
			st.post(func() {
				st.DockerOutput.Update(func(s string) string {
					next := s + chunk
					if len(next) > 512*1024 {
						next = "…（旧输出已省略）…\n" + next[len(next)-400*1024:]
					}
					return next
				})
			})
		})
		st.post(func() {
			st.DockerRunning.Set(false)
			st.DockerAction.Set("")
			st.dockerCancel = nil
			if err != nil {
				st.DockerOutput.Update(func(s string) string { return s + "\n[未成功] " + err.Error() + "\n" })
				if ctx.Err() != nil {
					st.Notify("warning", "Docker 操作已终止或超时")
				} else {
					st.Notify("error", "「"+label+"」执行失败，请查看下方输出日志")
				}
				return
			}
			st.DockerOutput.Update(func(s string) string { return s + "\n[完成] 命令执行成功。\n" })
			st.Notify("ok", "「"+label+"」执行完成")
		})
	}()
}

// CancelDocker 终止正在执行的 Docker 任务。
func (st *State) CancelDocker() {
	if st.dockerCancel != nil {
		st.dockerCancel()
		st.Notify("info", "正在终止当前 Docker 任务…")
	}
}

// ClearDockerOutput 清空控制台输出。
func (st *State) ClearDockerOutput() {
	st.DockerOutput.Set("控制台已清空。")
}
