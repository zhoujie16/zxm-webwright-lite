# 改代码 / 重新编译 / 调试

## 目录

```
server/                                  Go 后端（源码）
├── cmd/server/main.go                   入口：读 config.json + flag、装配路由、ListenAndServe
└── internal/
    ├── agent/hub.go                     指令通道：客户端连接表、pending 请求、超时分发
    ├── ws/ws.go                         最小 WebSocket 实现（无第三方依赖）
    ├── httpx/httpx.go                   CORS、JSON 响应、请求体解析
    ├── store/network.go                 网络记录表：建表、插入、查询、删除
    ├── store/store.go                   SQLite 打开/关闭
    ├── vlogs/vlogs.go                   日志（这里就是 stdlib log 的薄封装）
    ├── webui/webui.go                   Web UI 的 handler：把 index.html 原样吐出去
    ├── webui/index.html                 单文件页面（原生 JS，无构建）：网络记录浏览
    └── handler/
        ├── routes.go                    路由注册（唯一的地方，加接口改这里）
        ├── agent.go                     /api/agent WebSocket + /api/browser/status + dispatch()
        ├── browser.go                   tabs/bookmarks/snapshot/text/click/input/wait/scroll/js/open/close
        ├── browser_input.go             /api/browser/key、mouse、frame（键盘 / 坐标鼠标 / 视频抓帧）
        ├── image.go                     /api/browser/image
        ├── network_admin.go             /api/browser/network 查询 + records 上报/删除
        ├── network.go                   查询结果组装、pick 投影、path 取值
        ├── auth.go                      单用户登录、token 派生（HMAC-SHA256）、鉴权中间件
        └── util.go                      atoiOr

extension/                               Chrome MV3 扩展（也是源码，无构建）
├── manifest.json                        权限、content_scripts 加载顺序、Service Worker
├── background/                          Service Worker（ES module）
│   ├── index.js                         入口：注册监听、启通道
│   ├── agent.js                         WS 连接、心跳、重连、指令收发
│   ├── actions.js                       指令分发 handleByType + tabs/open/close/switch/bookmarks
│   ├── page.js                          主世界注入：scroll / runJs / saveImage
│   ├── tab.js                           解析 tabId（省略 → 活动标签页）
│   ├── config.js                        服务地址 / token / 客户端名（读 chrome.storage.local）
│   ├── net.js                           动态注册网络 hook（开关 zxm_net_enabled）
│   ├── api.js                           消息监听：网络记录上报（失败重试）
│   └── debug.js                         Eruda 调试面板注入（开关 zxm_eruda_enabled，默认关）
├── content/
│   ├── ns.js                            命名空间 window.ZXM_WB 初始化
│   ├── agent/{dom,snapshot,actions,wait,index}.js   页面代理（隔离世界）：snapshot/read/click/input/key/mouse/frame/wait
│   └── net/{hook,bridge}.js             网络 hook（主世界）+ 桥接（隔离世界）
├── popup/                               工具栏弹窗（状态 + 服务地址/token + 两个开关）
└── vendor/eruda.js                      Eruda 3.x，调试面板
```

## 重新编译

```bash
bash scripts/build.sh          # 编 linux + 两个 mac 二进制，并重新打包 dist/webwright-lite-macos.zip
```

只要单个平台：

```bash
cd server
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o ../dist/webwright-lite-darwin-arm64 ./cmd/server
```

- `go.mod` 只有 `modernc.org/sqlite` 一个直接依赖（纯 Go，不需要 cgo），所以交叉编译直接可用
- 改动 `server/` 后要重启进程；改动 `extension/` 后要到 `chrome://extensions` 点**刷新**，**再刷新页面**（老页面还在跑旧 content script）

## 加一个指令要改四个地方

1. `server/internal/handler/routes.go` —— 挂路由
2. `server/internal/handler/browser.go`（或新文件）—— 解析参数 → `dispatch(w, r, hub, timeout, "<type>", payload)`
3. `extension/background/actions.js` 的 `handleByType` —— 后台做的写这里，要进页面的继续转下去
4. `extension/content/agent/index.js` 的 `HANDLERS`（隔离世界）或 `background/page.js`（主世界）

注意：**注入函数会被序列化**到页面里执行，不能引用模块作用域变量，参数只能走 `args`。
未知的 `cmd.type` 会返回 `{"ok":false,"error":"unknown command: xxx"}`；而**旧代码会忽略它不认识的新参数**
（不报错，照常返回 ok），所以改完扩展一定要先刷新扩展 + 刷新页面再测 —— 否则跑的还是老代码，
测试看着过了其实是假通过。

## 调试

- **扩展日志**：`chrome://extensions` → 该扩展的「Service Worker」链接打开控制台；页面侧日志在该页面的 Console
- **Eruda 面板**：弹窗里「调试面板」开关（`chrome.storage.local.zxm_eruda_enabled`，**默认关**），
  打开后刷新页面即注入，页面右下角出现入口
- **后端日志**：直接打到 stdout（启动窗口里）
- **看库**：`sqlite3 data/webwright.db "select id,method,status,url from browser_network_records order by id desc limit 20"`
- **看页面**：浏览器开 `http://127.0.0.1:50050/ui`（改 `internal/webui/index.html` 后**要重新 `go build`**，它是 `go:embed` 进二进制的；不用重新加载扩展）

## 数据与清理

| 东西 | 位置 |
|---|---|
| SQLite | `config.json` 的 `dbPath`（默认 `data/webwright.db`） |
| 扩展设置 | `chrome.storage.local`：`zxm_server_url` / `zxm_server_token` / `zxm_client_name` / `zxm_net_enabled` / `zxm_eruda_enabled`（另有旧版遗留的 `zxm_server_port`，读不到新键时兜底） |
| 日志 | stdout |

删掉 `data/` 目录 = 清空历史记录（扩展设置不受影响）。

## 约定（想长期维护的话）

- 一个接口一页文档：`references/api/browser/<接口>.md`，并在 `references/api/README.md` 的索引表里登记
- 业务错误走 `{"ok":false,"error":"..."}`；入参错误（400）与方法错误（405）用的是 `http.Error` 纯文本，别混用别的形态
- 扩展示例里的时间戳统一 13 位毫秒
- `server/` 单个 Go 文件不超过 500 行
