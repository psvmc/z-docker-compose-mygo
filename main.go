package main

import (
	"log"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"compose-studio/repository"
	"compose-studio/ui/pages"
	"compose-studio/util"
)

func main() {
	util.InitConsole()
	log.SetFlags(log.LstdFlags)
	mygo.Use(updater.New(updater.Options{
		Language: "zh-Hans",
		ErrorDetail: func(err error) string {
			detail := ""
			if err != nil {
				detail = strings.TrimSpace(err.Error())
			}
			if detail == "" {
				detail = "网络连接或 GitHub 下载暂时不可用"
			}
			return detail + "。若 GitHub 下载受限，可设置 ZCOMPOSE_UPDATE_MIRRORS 指定加速镜像，或前往 GitHub Releases 页面手动下载最新安装包。"
		},
	}))
	// 为自动更新启用短超时重试与镜像回退，缓解 GitHub Releases 下载限流。
	mygo.Updater.SetHTTPClient(util.NewUpdateHTTPClient())

	mygo.App.WhenReady(func() {
		store, err := repository.Open()
		if err != nil {
			log.Fatalf("无法初始化本地数据库：%v", err)
		}
		mygo.App.OnQuit(func() {
			if err := store.Close(); err != nil {
				log.Printf("关闭本地数据库时出错：%v", err)
			}
		})
		st := pages.NewState(store)
		var win *mygo.Window
		win = mygo.NewWindow(mygo.WindowOptions{
			Title:     Title,
			Width:     1400,
			Height:    880,
			MinWidth:  1080,
			MinHeight: 700,
			StateKey:  "main",
			Content:   ui.View(func() { pages.RootView(st, Title, win) }),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatalf("应用运行失败：%v", err)
	}
}
