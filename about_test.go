package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAboutView(t *testing.T) {
	old := Version
	Version = "v1.2.3"
	t.Cleanup(func() { Version = old })
	closed := false
	tt := ui.NewTester(func(c *ui.Context) { aboutView(c, func() { closed = true }) }, aboutWidth, aboutHeight)
	if !tt.HasText("版本：v1.2.3") || !tt.HasText(projectURL) || !tt.HasText("MyGo") {
		t.Fatal("关于窗口缺少版本、项目地址或框架信息")
	}
	for _, link := range []struct{ label, url string }{{projectURL, projectURL}, {"MyGo", mygoURL}} {
		if err := tt.Click(link.label); err != nil {
			t.Fatal(err)
		}
		opened := tt.OpenedURLs()
		if len(opened) == 0 || opened[len(opened)-1] != link.url {
			t.Fatalf("链接 %s 打开地址错误：%v", link.label, opened)
		}
	}
	tt.Key(0, ui.KeyEscape)
	if !closed {
		t.Fatal("Escape 未关闭关于窗口")
	}
	closed = false
	if err := tt.Click("关闭"); err != nil || !closed {
		t.Fatalf("关闭按钮未生效：%v", err)
	}
}
