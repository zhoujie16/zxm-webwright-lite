// 访问鉴权：单用户登录。token 由密码派生，密码不变 token 不变，改密码旧 token 立即失效。
// 三种入口认同一个 token：浏览器页面走 cookie（图片视频也要靠它），扩展与第三方工具走请求头，
// WebSocket 升级请求走 URL 参数（浏览器和扩展的 WebSocket 都加不了自定义头）。
package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"

	"webwright/server/internal/httpx"
	"webwright/server/internal/vlogs"
)

const (
	// authCookieName 登录成功后种的 cookie 名
	authCookieName = "auth"
	// authSalt token 派生用的固定盐；改了它会让所有已发出的 token 失效
	authSalt = "webwright-media-hub-v1"
	// authCookieMaxAge 一年。token 本身永久有效，cookie 也长期保存
	authCookieMaxAge = 365 * 24 * 60 * 60
)

// DeriveToken 由密码派生接口 token
func DeriveToken(password string) string {
	mac := hmac.New(sha256.New, []byte(authSalt))
	mac.Write([]byte(password))
	return hex.EncodeToString(mac.Sum(nil))
}

// Auth 单用户鉴权。用户名或密码为空时不启用校验（本地开发方便）
type Auth struct {
	user     string
	password string
	token    string
}

// NewAuth 创建鉴权器，token 在构造时一次性派生
func NewAuth(user, password string) *Auth {
	return &Auth{user: user, password: password, token: DeriveToken(password)}
}

// Enabled 是否启用鉴权
func (a *Auth) Enabled() bool {
	return a.user != "" && a.password != ""
}

// Wrap 包在整个 mux 外层：先鉴权再进业务
func (a *Auth) Wrap(next http.Handler) http.Handler {
	if !a.Enabled() {
		vlogs.Infof("鉴权未启用：authUser / authPassword 没配")
		return next
	}
	vlogs.Infof("鉴权已启用：用户 %s", a.user)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.authorized(r) {
			next.ServeHTTP(w, r)
			return
		}
		// 接口与媒体文件都返回 401 JSON；媒体请求不是页面导航，别重定向成登录页 HTML
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/media/") {
			httpx.WriteJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "未登录或凭证已失效"})
			return
		}
		// 页面类请求跳登录页，别把人甩到一屏 JSON 上
		http.Redirect(w, r, "/login", http.StatusFound)
	})
}

// authorized 判断请求是否带有效凭证
func (a *Auth) authorized(r *http.Request) bool {
	// CORS 预检请求带不了自定义头，必须放行，否则跨域上传连预检都过不去。
	// 预检不产生任何数据操作，真正的请求仍然要过下面的 token 校验
	if r.Method == http.MethodOptions {
		return true
	}
	if a.isPublic(r) {
		return true
	}
	// 浏览器页面与 <img>/<video>：cookie
	if cookie, err := r.Cookie(authCookieName); err == nil && a.tokenMatches(cookie.Value) {
		return true
	}
	// 扩展与第三方工具：请求头
	if token := requestToken(r); token != "" && a.tokenMatches(token) {
		return true
	}
	// WebSocket 升级请求：URL 参数。只认 /api/agent，其他接口不许用 query 传 token
	// （否则 token 会散落在浏览器历史和日志里）
	if r.URL.Path == "/api/agent" {
		if token := r.URL.Query().Get("token"); token != "" && a.tokenMatches(token) {
			return true
		}
	}
	return false
}

// isPublic 白名单：只有登录页与它渲染需要的静态资源放行；接口、媒体文件、
// 以及其它页面路由（/、/admin/* 等）未登录都不放行——页面类请求会被 302 到 /login。
func (a *Auth) isPublic(r *http.Request) bool {
	path := r.URL.Path
	switch {
	case path == "/healthz":
		return true
	case path == "/api/auth/login", path == "/api/auth/logout":
		return true
	case strings.HasPrefix(path, "/api/"), strings.HasPrefix(path, "/media/"):
		return false
	case path == "/login":
		// 登录页骨架：未登录也得能打开，否则会跳到自己
		return true
	default:
		return isStaticAsset(path)
	}
}

// isStaticAsset 静态资源：两个前端的 /assets/*、图标与 manifest。
// 只按路径前缀/文件白名单认，不做扩展名通配——页面路由（/、/admin/jobs 等）必须返回 false。
func isStaticAsset(path string) bool {
	switch {
	case strings.HasPrefix(path, "/assets/"), strings.HasPrefix(path, "/admin/assets/"):
		return true
	case strings.HasPrefix(path, "/icons/"):
		return true
	case path == "/manifest.webmanifest", path == "/favicon.ico":
		return true
	}
	return false
}

// requestToken 从请求头取 token：Authorization: Bearer xxx 或 X-Auth-Token: xxx
func requestToken(r *http.Request) string {
	if auth := r.Header.Get("Authorization"); len(auth) > 7 && strings.EqualFold(auth[:7], "bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return strings.TrimSpace(r.Header.Get("X-Auth-Token"))
}

// tokenMatches 定长比较，避免按响应时间猜 token
func (a *Auth) tokenMatches(candidate string) bool {
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(a.token)) == 1
}

// Login 登录：校验用户名密码，种 cookie 并返回 token（给扩展和工具配置用）
func (a *Auth) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.AllowCORS(w)
		if httpx.HandleOptions(w, r) {
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !a.Enabled() {
			// 没配凭证时直接放行，避免前端卡在登录页
			httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "data": map[string]any{"token": ""}})
			return
		}

		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := httpx.DecodeJSON(w, r, &req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		userOK := subtle.ConstantTimeCompare([]byte(req.Username), []byte(a.user)) == 1
		passOK := subtle.ConstantTimeCompare([]byte(req.Password), []byte(a.password)) == 1
		if !userOK || !passOK {
			vlogs.Infof("登录失败：用户名或密码错误")
			httpx.WriteJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "用户名或密码错误"})
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     authCookieName,
			Value:    a.token,
			Path:     "/",
			MaxAge:   authCookieMaxAge,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
		vlogs.Infof("登录成功")
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":   true,
			"data": map[string]any{"token": a.token},
		})
	}
}

// Token 返回当前接口 token，供登录后的页面复制到扩展或第三方工具
func (a *Auth) Token() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.AllowCORS(w)
		if httpx.HandleOptions(w, r) {
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":   true,
			"data": map[string]any{"token": a.token},
		})
	}
}

// Logout 清掉登录 cookie
func (a *Auth) Logout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.AllowCORS(w)
		if httpx.HandleOptions(w, r) {
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     authCookieName,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}
