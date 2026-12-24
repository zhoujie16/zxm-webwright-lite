// 页面取图接口：把页面上的一张图片取回，base64 原样交给调用方
// 图片由扩展在页面主世界 fetch 读取（优先命中浏览器缓存），这里只做参数校验与结果透传
// 不落盘：存哪里、叫什么名字由调用方决定；与站点无关，给 url 或给页面选择器都能用
package handler

import (
	"net/http"
	"strings"
	"time"

	"webwright/server/internal/agent"
)

// 扩展侧还有自己的 timeoutMs，这里给整条链路留足余量
const imageWaitTimeout = 30 * time.Second

// imageRequest 页面取图参数：url 与 selector 至少给一个
type imageRequest struct {
	TabID    int    `json:"tabId"`
	URL      string `json:"url"`
	Selector string `json:"selector"`
	MaxBytes int    `json:"maxBytes"`
	Timeout  int    `json:"timeoutMs"`
}

// BrowserImage 从页面取一张图片，返回 base64 与元信息，不落盘
func BrowserImage(hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req imageRequest
		if !decodeBody(w, r, &req) {
			return
		}
		if strings.TrimSpace(req.URL) == "" && strings.TrimSpace(req.Selector) == "" {
			http.Error(w, "url 或 selector 至少给一个", http.StatusBadRequest)
			return
		}
		dispatch(w, r, hub, imageWaitTimeout, "image", map[string]any{
			"tabId":     req.TabID,
			"url":       req.URL,
			"selector":  req.Selector,
			"maxBytes":  req.MaxBytes,
			"timeoutMs": req.Timeout,
		})
	}
}
