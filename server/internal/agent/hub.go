// 指令通道：按客户端名维护多条扩展 WebSocket 连接，把 HTTP 请求转成指令并同步等待结果
package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"webwright/server/internal/ws"
)

// ErrOffline 目标客户端未连接
var ErrOffline = errors.New("extension offline")

// DefaultClient 未指定客户端名时使用的名字（本机扩展）
const DefaultClient = "local"

// clientNamePattern 客户端名只允许字母、数字、下划线、短横：会出现在 URL 与日志里
var clientNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// clientKey 用 context 传目标客户端，避免每个 Dispatch 调用点都多带一个参数
type clientKey struct{}

// WithClient 指定后续指令发给哪个客户端；不调用则走 DefaultClient
func WithClient(ctx context.Context, name string) context.Context {
	if !clientNamePattern.MatchString(name) {
		name = DefaultClient
	}
	return context.WithValue(ctx, clientKey{}, name)
}

// ClientOf 取 context 里的目标客户端名，没设置时返回 DefaultClient
func ClientOf(ctx context.Context) string {
	if name, ok := ctx.Value(clientKey{}).(string); ok && name != "" {
		return name
	}
	return DefaultClient
}

// Result 扩展回传的执行结果
type Result struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data,omitempty"`
	Error string          `json:"error,omitempty"`
}

type inbound struct {
	Type  string          `json:"type"`
	ID    string          `json:"id"`
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error string          `json:"error"`
}

type outbound struct {
	ID      string `json:"id,omitempty"`
	Type    string `json:"type"`
	Payload any    `json:"payload,omitempty"`
}

// pendingReq 一条等待中的指令：记下所属客户端，断开时按客户端清理，不误伤别人
type pendingReq struct {
	client string
	ch     chan Result
}

// Hub 多客户端指令中心：每个客户端名各有一条连接
type Hub struct {
	mu      sync.Mutex
	conns   map[string]*ws.Conn
	servers map[string]string // 客户端连接时上报的服务地址（协议+host），供回传地址等场景使用
	pending map[string]pendingReq
	seq     atomic.Uint64
}

func NewHub() *Hub {
	return &Hub{
		conns:   make(map[string]*ws.Conn),
		servers: make(map[string]string),
		pending: make(map[string]pendingReq),
	}
}

// normalizeServerBase 校验并规范化扩展上报的服务地址，只保留协议与 host
func normalizeServerBase(raw string) string {
	text := strings.TrimSpace(raw)
	if text == "" {
		return ""
	}
	parsed, err := url.Parse(text)
	if err != nil || parsed.Host == "" {
		return ""
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ""
	}
	return parsed.Scheme + "://" + parsed.Host
}

// ServerBase 返回指定客户端连接时上报的服务地址，未连接或未上报返回空串
func (h *Hub) ServerBase(client string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.servers[client]
}

// Online 是否有任意客户端已连接
func (h *Hub) Online() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.conns) > 0
}

// OnlineClients 当前在线的客户端名，按字母序返回，供状态接口展示
func (h *Hub) OnlineClients() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	names := make([]string, 0, len(h.conns))
	for name := range h.conns {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// ServeWS 处理扩展的连接：按 ?client= 注册、?server= 记录扩展配置的服务地址、读循环、断开清理
// 同名客户端重连会顶掉自己的旧连接，但不影响其他客户端
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	client := r.URL.Query().Get("client")
	if !clientNamePattern.MatchString(client) {
		client = DefaultClient
	}
	serverBase := normalizeServerBase(r.URL.Query().Get("server"))

	conn, err := ws.Upgrade(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.mu.Lock()
	old := h.conns[client]
	// 在同一把锁里摘掉旧连接遗留的等待方并占位新连接：
	// 分两步做的话，新指令可能刚好在两步之间建好又被当成旧请求清掉
	failed := h.takePending(client)
	h.conns[client] = conn
	h.servers[client] = serverBase
	h.mu.Unlock()

	if old != nil {
		old.Close()
	}
	// 旧连接的等待方不会再有结果，立即失败而不是等超时
	wake(failed, "extension reconnected")

	defer func() {
		h.mu.Lock()
		var pending []chan Result
		isCurrent := h.conns[client] == conn
		if isCurrent {
			delete(h.conns, client)
			delete(h.servers, client)
			pending = h.takePending(client)
		}
		h.mu.Unlock()

		conn.Close()
		// 只有当前连接断开才清理等待队列，避免误伤同名的后续新连接
		wake(pending, "extension disconnected")
	}()

	for {
		// 扩展每 20s 发一次 ping，超过 90s 无消息视为掉线
		conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}

		var msg inbound
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "ping":
			conn.WriteMessage(ws.OpText, []byte(`{"type":"pong"}`))
		case "result":
			h.resolve(client, msg.ID, Result{OK: msg.OK, Data: msg.Data, Error: msg.Error})
		}
	}
}

// resolve 把结果交给等待方；不是发给该客户端的指令一律忽略，防止冒领
func (h *Hub) resolve(client, id string, res Result) {
	h.mu.Lock()
	req, ok := h.pending[id]
	if ok && req.client != client {
		h.mu.Unlock()
		return
	}
	delete(h.pending, id)
	h.mu.Unlock()
	if ok {
		req.ch <- res
	}
}

// takePending 摘掉指定客户端的等待方并返回，由调用方在锁外唤醒；必须在持有 h.mu 时调用
func (h *Hub) takePending(client string) []chan Result {
	failed := make([]chan Result, 0)
	for id, req := range h.pending {
		if req.client == client {
			failed = append(failed, req.ch)
			delete(h.pending, id)
		}
	}
	return failed
}

// wake 唤醒一批等待方并告知失败原因
func wake(failed []chan Result, reason string) {
	for _, ch := range failed {
		ch <- Result{OK: false, Error: reason}
	}
}

// Dispatch 按 context 里的客户端下发指令并等待结果
func (h *Hub) Dispatch(ctx context.Context, timeout time.Duration, typ string, payload any) (Result, error) {
	client := ClientOf(ctx)

	h.mu.Lock()
	conn := h.conns[client]
	if conn == nil {
		h.mu.Unlock()
		return Result{}, ErrOffline
	}

	id := fmt.Sprintf("%d", h.seq.Add(1))
	ch := make(chan Result, 1)
	h.pending[id] = pendingReq{client: client, ch: ch}
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.pending, id)
		h.mu.Unlock()
	}()

	body, err := json.Marshal(outbound{ID: id, Type: typ, Payload: payload})
	if err != nil {
		return Result{}, err
	}
	if err := conn.WriteMessage(ws.OpText, body); err != nil {
		return Result{}, err
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case res := <-ch:
		return res, nil
	case <-ctx.Done():
		return Result{}, ctx.Err()
	case <-timer.C:
		return Result{}, errors.New("command timeout")
	}
}
