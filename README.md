# 码农工具箱

使用 Go 和 MyGo 原生界面重写的本地桌面工具箱。

![码农工具箱界面截图](https://github.com/zc310/mytoolbox/releases/download/v0.0.1/Screenshot.From.2026-12-02.20-17-23.png)

提供 Base64、URL、Hex、HTML 和 Zlib 编码解码，多种哈希，HTML/CSS/JavaScript 压缩，以及批量 Unix 时间戳转换。编码和哈希支持 UTF-8、带 BOM 的 UTF-16/UTF-32、GBK、GB2312 和 GB18030；GB2312 使用兼容的 GBK 编解码器。

安装 Go 1.27.3 或更新版本后运行：

```sh
go run .
```

构建：

```sh
go build -o mytoolbox .
```

时间戳按位数识别秒、毫秒、微秒和纳秒，结果显示本地时区。所有操作均在本地完成。

右上角“关于”显示版本、项目地址和许可证；从源码运行时版本为 `dev`。

CI 使用最新稳定版 Go。推送 tag（例如 `v1.0.0`）后，GitHub Actions 会先运行测试，再构建 Linux、Windows 和 macOS 的 amd64/arm64 压缩包，生成 SHA256 校验文件并发布 GitHub Release。包含连字符的 tag 会标记为预发行版本。tag 只能包含字母、数字、点、下划线和连字符，且须以字母或数字开头。压缩包是未签名的便携版本，不包含安装程序。
