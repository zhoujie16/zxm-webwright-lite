// Web UI：内嵌的单文件只读页面（网络记录浏览），不依赖任何前端构建。
// 页面本身不含数据，打开后由用户在页面里填 token；数据接口仍走 /api/browser/*
package webui

import (
	_ "embed"
	"net/http"
)

//go:embed index.html
var indexHTML []byte

// Handler 返回内嵌页面。不需要鉴权：页面里没有任何数据，接口调用自己带 X-Auth-Token
func Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(indexHTML)
	}
}
