package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	projectURL  = "https://github.com/zc310/mytoolbox"
	mygoURL     = "https://github.com/egoist/mygo"
	aboutWidth  = 520
	aboutHeight = 370
)

// Version is set by the release build; local builds display dev.
var Version = "dev"

func aboutView(c *ui.Context, close func()) {
	if c.Shortcut(0, ui.KeyEscape) {
		close()
	}
	ui.Column(c).Fill().Padding(24).Gap(12).Children(func() {
		ui.Text(c, "码农工具箱").FontSize(22).Bold()
		ui.Text(c, "版本："+Version).TextColor(c.Theme().TextMuted)
		ui.Text(c, "本地编码、哈希、代码压缩与时间戳转换工具。")
		ui.Divider(c)
		ui.Text(c, "项目地址")
		ui.Link(c, projectURL, projectURL)
		ui.Row(c).Gap(6).Children(func() {
			ui.Text(c, "桌面界面：")
			ui.Link(c, "MyGo", mygoURL)
		})
		ui.Text(c, "本项目采用 Apache-2.0 开源许可证。")
		ui.Spacer(c)
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			if ui.Button(c.Key("close"), "关闭").Clicked() {
				close()
			}
		})
	})
}

func (a *app) showAbout() {
	if a.window == nil {
		return
	}
	if a.aboutWindow == nil {
		var w *mygo.Window
		w = mygo.NewWindow(mygo.WindowOptions{
			Title: "关于码农工具箱", Width: aboutWidth, Height: aboutHeight, Parent: a.window,
			Content: ui.View(func(c *ui.Context) { aboutView(c, w.Close) }),
		})
		w.OnClosed(func() { a.aboutWindow = nil })
		a.aboutWindow = w
	}
	a.aboutWindow.Show()
	a.aboutWindow.Focus()
}
