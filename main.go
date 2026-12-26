package main

import (
	"log"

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
		ErrorDetail: func(error) string {
			return "请检查网络连接后重试；若仍失败，可前往 GitHub Releases 页面手动下载最新安装包。"
		},
	}))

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
