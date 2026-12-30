// 浏览器输入与画面抓帧接口：键盘事件、坐标鼠标事件、视频抓帧
package handler

import (
	"net/http"
	"strings"
	"time"

	"webwright/server/internal/agent"
)

type keyRequest struct {
	TabID   int    `json:"tabId"`
	Type    string `json:"type"`
	Key     string `json:"key"`
	Code    string `json:"code"`
	KeyCode int    `json:"keyCode"`
	HoldMs  int    `json:"holdMs"`
}

type mouseRequest struct {
	TabID      int     `json:"tabId"`
	Type       string  `json:"type"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Button     int     `json:"button"`
	IntervalMs int     `json:"intervalMs"`
}

type frameRequest struct {
	TabID    int     `json:"tabId"`
	Selector string  `json:"selector"`
	MaxWidth int     `json:"maxWidth"`
	Quality  float64 `json:"quality"`
}

// BrowserKey 派发合成键盘事件：tap（默认，可带 holdMs 长按）/ down / up
func BrowserKey(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req keyRequest
		if !decodeBody(w, r, &req) {
			return
		}
		if strings.TrimSpace(req.Key) == "" && strings.TrimSpace(req.Code) == "" {
			http.Error(w, "key or code required", http.StatusBadRequest)
			return
		}
		if req.Type == "" {
			req.Type = "tap"
		}
		if req.Type != "tap" && req.Type != "down" && req.Type != "up" {
			http.Error(w, "type must be tap, down or up", http.StatusBadRequest)
			return
		}
		if req.HoldMs < 0 {
			req.HoldMs = 0
		}

		// 长按类指令的等待时间要覆盖按住时长，否则服务端先超时
		limit := defaultTimeout
		if need := time.Duration(req.HoldMs)*time.Millisecond + 3*time.Second; need > limit {
			limit = need
		}
		dispatch(w, r, hub, limit, "key", map[string]any{
			"tabId":   req.TabID,
			"type":    req.Type,
			"key":     req.Key,
			"code":    req.Code,
			"keyCode": req.KeyCode,
			"holdMs":  req.HoldMs,
		})
	}
}

// BrowserMouse 在页面坐标 (x, y) 派发合成鼠标事件：click（默认）/ down / up / move
func BrowserMouse(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req mouseRequest
		if !decodeBody(w, r, &req) {
			return
		}
		if req.Type == "" {
			req.Type = "click"
		}
		if req.Type != "click" && req.Type != "down" && req.Type != "up" && req.Type != "move" {
			http.Error(w, "type must be click, down, up or move", http.StatusBadRequest)
			return
		}
		dispatch(w, r, hub, defaultTimeout, "mouse", map[string]any{
			"tabId":      req.TabID,
			"type":       req.Type,
			"x":          req.X,
			"y":          req.Y,
			"button":     req.Button,
			"intervalMs": req.IntervalMs,
		})
	}
}

// BrowserFrame 从页面视频元素抓当前帧，返回 JPEG base64
func BrowserFrame(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req frameRequest
		if !decodeBody(w, r, &req) {
			return
		}
		if req.MaxWidth < 0 {
			req.MaxWidth = 0
		}
		dispatch(w, r, hub, defaultTimeout, "frame", map[string]any{
			"tabId":    req.TabID,
			"selector": req.Selector,
			"maxWidth": req.MaxWidth,
			"quality":  req.Quality,
		})
	}
}
