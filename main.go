package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var operations = map[string][]string{
	"编码 / 解码": {"Base64", "URL", "Hex", "HTML", "Base64 + Zlib", "Base64 + 双重 Zlib"},
	"哈希":      {"Adler32", "CRC32", "MD2", "MD4", "MD5", "SHA1", "SHA224", "SHA256", "SHA512", "RIPEMD160"},
	"代码压缩":    {"HTML", "CSS", "JavaScript"},
	"时间戳":     {"Unix 时间戳"},
}

type app struct {
	category, operation, charset string
	input, output, message       string
	window, aboutWindow          *mygo.Window
}

func (a *app) run(decode bool) {
	result, err := transform(a.category, a.operation, a.charset, a.input, decode)
	if err != nil {
		a.message = err.Error()
		return
	}
	a.output, a.message = result, ""
}

func (a *app) view(c *ui.Context) {
	ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
		ui.Row(c).FillWidth().Children(func() {
			ui.Text(c, "码农工具箱").FontSize(24).Bold()
			ui.Spacer(c)
			if ui.Button(c.Key("about"), "关于").Clicked() {
				a.showAbout()
			}
		})
		ui.Row(c).Gap(12).Children(func() {
			if ui.Select(c.Key("category"), &a.category, []string{"编码 / 解码", "哈希", "代码压缩", "时间戳"}).Label("工具分类").Width(160).Changed() {
				a.operation = operations[a.category][0]
				a.message = ""
			}
			ui.Select(c.Key("operation"), &a.operation, operations[a.category]).Label("工具").Width(190)
			ui.Select(c.Key("charset"), &a.charset, []string{"UTF-8", "UTF-16", "UTF-32", "GBK", "GB2312", "GB18030"}).Label("字符集").Width(150)
		})
		ui.Text(c, "输入").Bold()
		ui.TextArea(c.Key("input"), &a.input).Label("输入").FillWidth().Grow(1)
		ui.Row(c).Gap(10).Children(func() {
			label := "转换"
			if a.category == "编码 / 解码" {
				label = "编码"
			}
			if ui.PrimaryButton(c.Key("run"), label).Clicked() {
				a.run(false)
			}
			if a.category == "编码 / 解码" && ui.Button(c.Key("decode"), "解码").Clicked() {
				a.run(true)
			}
			if ui.Button(c.Key("swap"), "结果放入输入").Clicked() {
				a.input = a.output
			}
			if ui.Button(c.Key("clear"), "清空").Clicked() {
				a.input, a.output, a.message = "", "", ""
			}
			if a.message != "" {
				ui.Text(c, a.message).TextColor(c.Theme().TextMuted)
			}
		})
		ui.Text(c, "结果").Bold()
		ui.TextArea(c.Key("output"), &a.output).Label("结果").FillWidth().Grow(1)
	})
}

func main() {
	a := &app{category: "编码 / 解码", operation: "Base64", charset: "UTF-8"}
	mygo.App.WhenReady(func() {
		a.window = mygo.NewWindow(mygo.WindowOptions{
			Title: "码农工具箱", Width: 900, Height: 700, Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
