// 路由注册：全部接口都在这里挂（加接口改这个文件）
package handler

import (
	"net/http"

	"webwright/server/internal/agent"
	"webwright/server/internal/httpx"
	"webwright/server/internal/store"
	"webwright/server/internal/webui"
)

// helpText 浏览器打开根路径时给的说明（未登录会被 302 到 /login，两个路径挂同一段）
const helpText = `webwright-lite 正在运行。

看抓到的网络请求：http://127.0.0.1:50050/ui （页面里填 token，见 README）
接口文档在 skill/webwright-browser-ops/references/api/README.md（一个接口一页）。
先看扩展连没连：GET /api/browser/status（要带请求头 X-Auth-Token，见 README）。
`

func Register(mux *http.ServeMux, st *store.Store, hub *agent.Hub, auth *Auth) {
	mux.HandleFunc("/api/auth/login", auth.Login())
	mux.HandleFunc("/api/auth/logout", auth.Logout())
	mux.HandleFunc("/api/auth/token", auth.Token())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.AllowCORS(w)
		w.Write([]byte("ok"))
	})
	// 扩展连进来的指令通道（WebSocket）
	mux.HandleFunc("/api/agent", AgentWS(hub))
	mux.HandleFunc("/api/browser/status", BrowserStatus(hub))
	mux.HandleFunc("/api/browser/tabs", BrowserTabs(hub))
	mux.HandleFunc("/api/browser/bookmarks", BrowserBookmarks(hub))
	mux.HandleFunc("/api/browser/snapshot", BrowserSnapshot(hub))
	mux.HandleFunc("/api/browser/text", BrowserText(hub))
	mux.HandleFunc("/api/browser/click", BrowserClick(hub))
	mux.HandleFunc("/api/browser/key", BrowserKey(hub))
	mux.HandleFunc("/api/browser/mouse", BrowserMouse(hub))
	mux.HandleFunc("/api/browser/frame", BrowserFrame(hub))
	mux.HandleFunc("/api/browser/input", BrowserInput(hub))
	mux.HandleFunc("/api/browser/wait", BrowserWait(hub))
	mux.HandleFunc("/api/browser/scroll", BrowserScroll(hub))
	mux.HandleFunc("/api/browser/js", BrowserJS(hub))
	mux.HandleFunc("/api/browser/image", BrowserImage(hub))
	mux.HandleFunc("/api/browser/open", BrowserOpen(hub))
	mux.HandleFunc("/api/browser/close", BrowserClose(hub))
	mux.HandleFunc("/api/browser/network", BrowserNetwork(st, hub))
	mux.HandleFunc("/api/browser/network/records", BrowserNetworkUpload(st))
	mux.HandleFunc("/api/browser/network/records/{id}", BrowserNetworkRecordDelete(st))

	// 没匹配到的 /api 路径统一回 JSON 404，而不是 Go 默认的纯文本 404
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		httpx.AllowCORS(w)
		if httpx.HandleOptions(w, r) {
			return
		}
		httpx.WriteJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "not found"})
	})

	// 网络记录查看页（单文件页面，内嵌在二进制里；不需要 token，页面里填）
	mux.HandleFunc("/ui", webui.Handler())

	// 根路径（以及未登录被 302 到的 /login）给一段说明文字
	help := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(helpText))
	}
	mux.HandleFunc("/", help)
	mux.HandleFunc("/login", help)
}
