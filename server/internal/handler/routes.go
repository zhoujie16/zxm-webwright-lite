// 路由注册（探针版）：只挂通用浏览器操作 + 网络记录
package handler

import (
	"net/http"

	"webwright/server/internal/agent"
	"webwright/server/internal/httpx"
	"webwright/server/internal/store"
)

func Register(mux *http.ServeMux, st *store.Store, hub *agent.Hub, auth *Auth) {
	mux.HandleFunc("/api/auth/login", auth.Login())
	mux.HandleFunc("/api/auth/logout", auth.Logout())
	mux.HandleFunc("/api/auth/token", auth.Token())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.AllowCORS(w)
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/agent", AgentWS(hub))
	mux.HandleFunc("/api/browser/status", BrowserStatus(hub))
	mux.HandleFunc("/api/browser/tabs", BrowserTabs(hub))
	mux.HandleFunc("/api/browser/bookmarks", BrowserBookmarks(hub))
	mux.HandleFunc("/api/browser/snapshot", BrowserSnapshot(hub))
	mux.HandleFunc("/api/browser/text", BrowserText(hub))
	mux.HandleFunc("/api/browser/click", BrowserClick(hub))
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
}
