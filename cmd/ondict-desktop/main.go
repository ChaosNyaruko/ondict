// ondict-desktop: 方案 1 的最小原型。
//
// 思路：进程内起一个只监听 127.0.0.1 随机端口的 ondict HTTP server，
// 再用系统 WebView（macOS 上是 WKWebView）开一个窗口指向它。
// 前端 HTML/CSS/JS 完全复用 internal/httpserver 里现有的模板。
package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	webview "github.com/webview/webview_go"

	"github.com/ChaosNyaruko/ondict/internal/httpserver"
	"github.com/ChaosNyaruko/ondict/sources"
)

func main() {
	word := flag.String("q", "", "启动时直接查询的单词")
	debug := flag.Bool("debug", true, "允许右键 Inspect Element 打开 WebView 开发者工具")
	flag.Parse()

	// 1. 加载词典（与 `ondict -serve` 相同的参数：非 aho、不 dump mdd、lazy）。
	if err := sources.G.Load(true, false, true); err != nil {
		log.Fatalf("load dicts: %v", err)
	}

	// 2. 复用现有路由。History 传 nil 表示不记录查询历史。
	gin.SetMode(gin.ReleaseMode)
	r := httpserver.New(httpserver.Options{
		ResourceHandler: httpserver.MddFileHandler,
	})

	// 端口 0 = 让系统分配空闲端口，避免和已经在跑的 ondict -serve 冲突。
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go http.Serve(l, r)
	base := "http://" + l.Addr().String()

	start := base + "/"
	if *word != "" {
		start = fmt.Sprintf("%s/dict?query=%s&engine=mdx&format=html", base, url.QueryEscape(*word))
	}

	// 3. 打开系统 WebView 窗口。Run() 会阻塞并占用主线程，直到窗口关闭。
	w := webview.New(*debug)
	defer w.Destroy()
	w.SetTitle("ondict")
	w.SetSize(1000, 760, webview.HintNone)

	// 演示 Go <-> JS 绑定：页面里可以直接 `await ondictNative.version()`。
	// 这是 webview 提供的“JS 调 Go”通道，不走 HTTP。
	w.Bind("__ondictVersion", func() string { return "ondict-desktop prototype" })
	w.Init(`window.ondictNative = { version: () => window.__ondictVersion() };`)

	w.Navigate(start)
	w.Run()
}
