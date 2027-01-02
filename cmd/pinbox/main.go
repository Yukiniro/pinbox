package main

import (
	"flag"
	"log"
	"os"

	"github.com/egoist/mygo"
	myui "github.com/egoist/mygo/ui"

	"github.com/Yukiniro/pinbox/assets/icon"
	"github.com/Yukiniro/pinbox/internal/config"
	"github.com/Yukiniro/pinbox/internal/ui"
)

func main() {
	libraryPath := flag.String("library", "", "启动时打开的资料库文件夹")
	configPath := flag.String("config", "", "偏好设置文件路径，默认使用用户配置目录")
	flag.Parse()

	store, err := config.Open(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	sess := ui.NewSession(store, nil)
	sess.Restore(*libraryPath)
	defer sess.Close()
	ui.EnableNativeAppearance()
	ui.ApplySavedTitlebar(sess.Theme.Peek())

	mygo.App.SetName("Pinbox")
	ui.BindSettings(sess)
	ui.InstallAppMenu()
	mygo.App.WhenReady(func() {
		if err := mygo.App.Dock.SetIcon(icon.PNG); err != nil {
			log.Printf("设置 Dock 图标失败: %v", err)
		}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "Pinbox",
			Width:     1200,
			Height:    780,
			MinWidth:  880,
			MinHeight: 560,
			StateKey:  "main",
			Content:   myui.View(ui.View(sess)),
		})
		ui.BindMainWindow(win)
		if err := win.SetIcon(icon.PNG); err != nil {
			log.Printf("设置窗口图标失败: %v", err)
		}
		if themeName := sess.Theme.Peek(); themeName != "" {
			ui.ApplySavedTitlebar(themeName)
		}
		sess.SetPicker(&ui.NativePicker{Parent: win})
		sess.SetFilePicker(&ui.NativeFilePicker{Parent: win})
	})
	if err := mygo.App.Run(); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}
