// 指令通道：扩展连入的 WebSocket 与连接状态
package handler

import (
	"errors"
	"net/http"
	"time"

	"webwright/server/internal/agent"
	"webwright/server/internal/httpx"

	"webwright/server/internal/vlogs"
)

// 指令等待上限：页面操作较快，打开新标签页需要等加载
const (
	defaultTimeout = 15 * time.Second
	openTimeout    = 30 * time.Second
)

// AgentWS 扩展主动连入的指令通道
func AgentWS(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hub.ServeWS(w, r)
	}
}

// BrowserStatus 扩展连接状态：clients 列出当前在线的客户端名
func BrowserStatus(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.AllowCORS(w)
		if httpx.HandleOptions(w, r) {
			return
		}
		clients := hub.OnlineClients()
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":        true,
			"connected": len(clients) > 0,
			"clients":   clients,
		})
	}
}

// dispatch 统一处理 CORS、方法校验、连接检查与错误映射
func dispatch(w http.ResponseWriter, r *http.Request, hub *agent.Hub, timeout time.Duration, typ string, payload any) {
	httpx.AllowCORS(w)
	if httpx.HandleOptions(w, r) {
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 可选 ?client=xxx：多台扩展时指定由哪台执行（如远程那台能访问外网），不填走本机 local
	ctx := r.Context()
	if client := r.URL.Query().Get("client"); client != "" {
		ctx = agent.WithClient(ctx, client)
	}

	res, err := hub.Dispatch(ctx, timeout, typ, payload)
	if err != nil {
		if errors.Is(err, agent.ErrOffline) {
			httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]any{
				"ok": false, "error": "extension_offline",
			})
			return
		}
		vlogs.Errorf("指令 %s 执行失败: %v", typ, err)
		httpx.WriteJSON(w, http.StatusGatewayTimeout, map[string]any{
			"ok": false, "error": err.Error(),
		})
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": res.OK, "data": res.Data, "error": res.Error})
}

// decodeBody 解析 JSON 请求体，失败时直接回 400
func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := httpx.DecodeJSON(w, r, dst); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return false
	}
	return true
}
