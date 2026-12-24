// 浏览器操作接口：供 AI 工具同步调用，实际动作由扩展执行
package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"webwright/server/internal/agent"
	"webwright/server/internal/httpx"

	"webwright/server/internal/vlogs"
)

// 等待指令的默认值与服务端额外余量
const (
	defaultWaitMS = 3000
	waitMargin    = 5 * time.Second
	// 页面内 JS 执行的默认超时（毫秒），代码里可能带 await 网络请求，给得比快照类操作宽
	defaultJSTimeoutMS = 10000
)

type clickRequest struct {
	TabID    int    `json:"tabId"`
	Ref      string `json:"ref"`
	Selector string `json:"selector"`
}

type inputRequest struct {
	TabID  int    `json:"tabId"`
	Ref    string `json:"ref"`
	Text   string `json:"text"`
	Submit bool   `json:"submit"`
}

type openRequest struct {
	URL string `json:"url"`
}

type closeRequest struct {
	TabID int `json:"tabId"`
}

type waitRequest struct {
	TabID    int    `json:"tabId"`
	Selector string `json:"selector"`
	Timeout  int    `json:"timeout"`
}

type tabRequest struct {
	TabID int `json:"tabId"`
}

type readRequest struct {
	TabID    int    `json:"tabId"`
	Selector string `json:"selector"`
	Format   string `json:"format"`
}

type scrollRequest struct {
	TabID      int    `json:"tabId"`
	Selector   string `json:"selector"`
	DY         int    `json:"dy"`
	Times      int    `json:"times"`
	IntervalMs int    `json:"intervalMs"`
}

// networkRequest 已随网络记录改查库迁到 network.go

// jsRequest 在页面主世界执行一段 JS
// code 作为 async 函数体传入，可以写 return 和 await；extension 侧会做 JSON 安全化后回传
// allFrames 为 true 时注入所有 frame，返回 results 数组
type jsRequest struct {
	TabID     int    `json:"tabId"`
	Code      string `json:"code"`
	TimeoutMs int    `json:"timeoutMs"`
	AllFrames bool   `json:"allFrames"`
}

// BrowserTabs 列出所有标签页
func BrowserTabs(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dispatch(w, r, hub, defaultTimeout, "tabs", nil)
	}
}

// BrowserBookmarks 查询 Chrome 书签：query 为空返回全部，按标题或 URL 过滤
func BrowserBookmarks(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		dispatch(w, r, hub, defaultTimeout, "bookmarks", map[string]any{
			"query": q.Get("query"),
			"limit": atoiOr(q.Get("limit"), 0),
		})
	}
}

// writeDispatchError 统一指令失败响应：扩展离线 503，其余 504
func writeDispatchError(w http.ResponseWriter, typ string, err error) {
	if errors.Is(err, agent.ErrOffline) {
		httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok": false, "error": "extension_offline",
		})
		return
	}
	vlogs.Errorf("指令 %s 执行失败: %v", typ, err)
	httpx.WriteJSON(w, http.StatusGatewayTimeout, map[string]any{"ok": false, "error": err.Error()})
}

// BrowserSnapshot 返回页面可交互元素快照，元素带 ref 供后续操作
// tabId 可放在查询串或 JSON 请求体里，两者都给时以请求体为准
func BrowserSnapshot(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tabID := 0
		if r.Method == http.MethodPost {
			var req tabRequest
			// 允许空请求体，解析失败时退回查询参数
			if err := httpx.DecodeJSON(w, r, &req); err == nil {
				tabID = req.TabID
			}
		}
		if tabID == 0 {
			tabID = atoiOr(r.URL.Query().Get("tabId"), 0)
		}
		dispatch(w, r, hub, defaultTimeout, "snapshot", map[string]any{"tabId": tabID})
	}
}

// BrowserText 读取页面文本，selector 为空时读整个 body
func BrowserText(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req readRequest
		if r.Method == http.MethodPost {
			if err := httpx.DecodeJSON(w, r, &req); err != nil {
				req = readRequest{}
			}
		}

		q := r.URL.Query()
		if req.TabID == 0 {
			req.TabID = atoiOr(q.Get("tabId"), 0)
		}
		if req.Selector == "" {
			req.Selector = q.Get("selector")
		}
		if req.Format == "" {
			req.Format = q.Get("format")
		}

		dispatch(w, r, hub, defaultTimeout, "read", map[string]any{
			"tabId":    req.TabID,
			"selector": req.Selector,
			"format":   req.Format,
		})
	}
}

// BrowserClick 按 ref 点击页面元素
func BrowserClick(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req clickRequest
		if !decodeBody(w, r, &req) {
			return
		}
		if req.Ref == "" && req.Selector == "" {
			http.Error(w, "ref or selector required", http.StatusBadRequest)
			return
		}
		dispatch(w, r, hub, defaultTimeout, "click", req)
	}
}

// BrowserInput 按 ref 填入内容，submit 为 true 时附带回车
func BrowserInput(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req inputRequest
		if !decodeBody(w, r, &req) {
			return
		}
		if req.Ref == "" {
			http.Error(w, "ref required", http.StatusBadRequest)
			return
		}
		dispatch(w, r, hub, defaultTimeout, "input", req)
	}
}

// BrowserWait 等待元素出现，timeout 单位为毫秒，默认 3000
func BrowserWait(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req waitRequest
		if !decodeBody(w, r, &req) {
			return
		}
		if req.Selector == "" {
			http.Error(w, "selector required", http.StatusBadRequest)
			return
		}
		if req.Timeout <= 0 {
			req.Timeout = defaultWaitMS
		}

		// 服务端等待要比页面等待多留余量，否则先于页面超时
		limit := time.Duration(req.Timeout)*time.Millisecond + waitMargin
		if limit < defaultTimeout {
			limit = defaultTimeout
		}
		dispatch(w, r, hub, limit, "wait", req)
	}
}

// BrowserOpen 打开新标签页，返回加载完成后的 tabId
// BrowserScroll 滚动页面，用于触发无限加载（滚动后页面才会请求下一页）
func BrowserScroll(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req scrollRequest
		if r.Method == http.MethodPost {
			if err := httpx.DecodeJSON(w, r, &req); err != nil {
				req = scrollRequest{}
			}
		}
		q := r.URL.Query()
		if req.TabID == 0 {
			req.TabID = atoiOr(q.Get("tabId"), 0)
		}
		if req.Selector == "" {
			req.Selector = q.Get("selector")
		}
		if req.DY == 0 {
			req.DY = atoiOr(q.Get("dy"), 0)
		}
		if req.Times == 0 {
			req.Times = atoiOr(q.Get("times"), 0)
		}
		if req.IntervalMs == 0 {
			req.IntervalMs = atoiOr(q.Get("intervalMs"), 0)
		}

		dispatch(w, r, hub, defaultTimeout, "scroll", map[string]any{
			"tabId":      req.TabID,
			"selector":   req.Selector,
			"dy":         req.DY,
			"times":      req.Times,
			"intervalMs": req.IntervalMs,
		})
	}
}

// BrowserJS 在页面主世界执行一段 JS，用于读取页面内嵌的状态数据
// 典型用法：小红书、Next.js 这类站点的 SSR 数据写在 window 全局变量里，没有对应的 XHR 接口；
// 另一种用法是调用页面自己的签名函数后再发请求，避免自行实现签名算法
func BrowserJS(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req jsRequest
		if !decodeBody(w, r, &req) {
			return
		}
		if strings.TrimSpace(req.Code) == "" {
			http.Error(w, "code required", http.StatusBadRequest)
			return
		}
		if req.TimeoutMs <= 0 {
			req.TimeoutMs = defaultJSTimeoutMS
		}

		// 服务端等待要比页面内超时多留余量，否则先于页面超时
		limit := time.Duration(req.TimeoutMs)*time.Millisecond + waitMargin
		if limit < defaultTimeout {
			limit = defaultTimeout
		}
		dispatch(w, r, hub, limit, "js", map[string]any{
			"tabId":     req.TabID,
			"code":      req.Code,
			"timeoutMs": req.TimeoutMs,
			"allFrames": req.AllFrames,
		})
	}
}

func BrowserOpen(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req openRequest
		if !decodeBody(w, r, &req) {
			return
		}
		if req.URL == "" {
			http.Error(w, "url required", http.StatusBadRequest)
			return
		}
		dispatch(w, r, hub, openTimeout, "open", req)
	}
}

// BrowserClose 关闭标签页
func BrowserClose(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req closeRequest
		if !decodeBody(w, r, &req) {
			return
		}
		if req.TabID == 0 {
			http.Error(w, "tabId required", http.StatusBadRequest)
			return
		}
		dispatch(w, r, hub, defaultTimeout, "close", req)
	}
}
