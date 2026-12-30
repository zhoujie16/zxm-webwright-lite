# 它是怎么工作的（原理 + 数据）

一页看完通道结构、三档注入、网络记录链路和数据库表。想改代码或排查问题时看这页。

## 一句话

```
脚本 / AI ──HTTP──> webwright-lite（Go，127.0.0.1:50050）──WebSocket──> Chrome 扩展 ──> 当前标签页
                        阻塞等结果，超时返回 504
```

- **后端**是一个 Go 二进制（`server/`），SQLite 存抓到的请求记录。除 `modernc.org/sqlite`（纯 Go）外无第三方依赖，不需要 cgo。
- **Web UI** 是 `server/internal/webui/index.html` 一个文件，用 `go:embed` 打进二进制，挂在 `/ui`（只读浏览网络记录，页面里填 token 后照常调 `/api/browser/network`）。
- **扩展**是 Chrome MV3，无构建步骤：`manifest.json` 里的 `js` 数组就是加载顺序。
- **没有 CDP / remote debugging**：扩展主动连后端，所以不用重启浏览器、不用牺牲登录态。

## 指令通道

| 环节 | 实现 |
|---|---|
| 连接 | 扩展连 `ws(s)://<你的地址>/api/agent?client=<客户端名>&token=<token>` |
| 心跳 / 重连 | 扩展每 5s ping，断线 3s 后重连；`chrome.alarms` 每 30s 唤活 Service Worker |
| 服务端 | `server/internal/agent/hub.go`：按客户端名维护多条连接 + `pending` 请求表 |
| 超时 | 服务端读 deadline 90s；单条指令的超时由 `dispatch()` 传入（默认 15s，`open` 30s，`js` = timeoutMs + 5s） |
| 失败 | 目标客户端没连 → HTTP `503` `extension_offline`；等待超时 → `504` `command timeout` |
| 多台 | 同一客户端名重连会顶掉旧连接并立刻让挂起请求失败；`?client=<名>` 指定由哪台执行，默认 `local` |

## 指令分发：三种落点

扩展收到指令后，在 `background/actions.js` 的 `handleByType` 里分流：

| 落点 | 指令 | 说明 |
|---|---|---|
| 后台 `chrome.tabs` | `tabs` / `open` / `close` / `switch` / `bookmarks` | 不碰页面 |
| **主世界** `chrome.scripting.executeScript({world:'MAIN'})` | `scroll` / `js` / `image` | 看得到页面自己的 JS 全局变量（`window.__INITIAL_STATE__` 之类） |
| **隔离世界** content script | `snapshot` / `read` / `click` / `input` / `wait` | 由 manifest 静态注入（`document_idle`），看得到 DOM、看不到页面 JS 变量 |

要点：

- 注入函数**会被序列化**到页面里执行：不能引用模块作用域变量，参数只能走 `args`
- `snapshot` 给元素打 `data-zxm-ref="e1…"` 标记，每次快照先清掉旧的；所以 **ref 只在下一次快照前有效**
- `click` 派发序列 `pointerdown → mousedown → pointerup → mouseup → click`；`input` 走**原型链原生 setter** 再派发 `input`/`change`（React/Vue 受控组件才收得到）
- 都是**合成事件**：`event.isTrusted === false`，页面若校验它（滑块、风控表单）会失效
- `wait` 用 MutationObserver + 100ms 轮询，元素可见才算出现
- `scroll` 自动挑页面里 `scrollHeight` 最大的可滚容器（很多站点的滚动条不在 `window` 上）

## 网络记录链路

```
页面 fetch/XHR ──hook（主世界，document_start）──postMessage──> bridge（隔离世界）───> background ──HTTP POST──> 后端落库
                                                                                        /api/browser/network/records
```

- `content/net/hook.js` 用 `chrome.scripting.registerContentScripts` **动态注册**（`world:'MAIN'`、`runAt:'document_start'`、`persistAcrossSessions:false`）。之所以不用 manifest 静态条目：静态条目撤不掉，而开关得能跟着变
- 开关存 `chrome.storage.local` 的 `zxm_net_enabled`，**默认开**；切换只对之后加载的页面生效 → **要刷新页面**
- 只拦 `fetch` 与 XHR（旁路记录，原函数照常调用）；`img` / `script` / `css` 不记
- 打给后端自己地址的请求在上报前丢掉（`uploadNetworkRecord` 里比对配置的服务地址，`url` 或 `pageUrl` 命中即跳）——`/ui` 页面的轮询不会入库
- 每条完成后 `postMessage` 给 `content/net/bridge.js`，background 异步 POST 落库；`uuid` 是唯一键，重复上报按幂等处理
- 上报失败等 10 秒重试，最多 3 次（共最多 4 次请求）
- 页面里**不存**记录数组：查询一律查库（`GET /api/browser/network`），所以重页面也不会超时
- 查询接口本身不向扩展发指令——**例外**：不带 `tabId` 又没带 `page` / `uuid` / `pick` 时，会去问扩展「当前活动标签页是哪个」

### 记录字段

`id` `uuid` `client` `tabId` `pageId`（每次页面加载生成一次，刷新即变）`seq`（页面内自增）
`kind`（fetch/xhr）`method` `url` `pageUrl` `startAt`（前端 13 位毫秒）`receivedAt`（入库时间）
`durationMs` `status` `statusText` `reqHeaders` `reqBody` `reqBodySize` `resHeaders` `resBody` `resBodySize` `error`

细节与坑：

- `reqHeaders` **只有页面 JS 显式 set 的那些**（Fetch 用 `headers` 参数、XHR 用 `setRequestHeader`）；Cookie、User-Agent 这类浏览器自动加的一律拿不到
- `reqHeaders` / `resHeaders` 的**键统一小写**
- `resBody` 只对文本类 content-type 读（`json | text | javascript | xml | x-www-form-urlencoded`），其它写 `[skipped: <type>]`
- XHR 的 `responseType` 不是 text/json 时写 `[<type> response, skipped]`；跨域 opaque 响应拿不到 content-type，`resBody` 为 `[skipped: unknown content-type]`、`status` 为 0
- **响应体不截断**（列表接口常见几百 KB），列表查询可加 `withBody=0` 只拿大小

## 数据库

SQLite，默认在 `config.json` 的 `dbPath`（`data/webwright.db`）。只有一张表：

```sql
CREATE TABLE IF NOT EXISTS browser_network_records (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  uuid TEXT NOT NULL UNIQUE,                -- 幂等键
  client TEXT NOT NULL DEFAULT '',
  tab_id INTEGER NOT NULL DEFAULT 0,
  page_id TEXT NOT NULL DEFAULT '',
  seq INTEGER NOT NULL DEFAULT 0,
  kind TEXT NOT NULL DEFAULT '',
  method TEXT NOT NULL DEFAULT '',
  url TEXT NOT NULL DEFAULT '',
  page_url TEXT NOT NULL DEFAULT '',
  start_at INTEGER NOT NULL DEFAULT 0,      -- 前端记录时间，13 位毫秒
  received_at INTEGER NOT NULL DEFAULT 0,   -- 入库时间，13 位毫秒
  duration_ms INTEGER NOT NULL DEFAULT 0,
  status INTEGER NOT NULL DEFAULT 0,
  status_text TEXT NOT NULL DEFAULT '',
  req_headers TEXT NOT NULL DEFAULT '{}',
  req_body TEXT NOT NULL DEFAULT '',
  res_headers TEXT NOT NULL DEFAULT '{}',
  res_body TEXT NOT NULL DEFAULT '',
  error TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_network_tab_start ON browser_network_records(tab_id, start_at);
CREATE INDEX IF NOT EXISTS idx_network_page_seq  ON browser_network_records(page_id, seq);
```

`reqBodySize` / `resBodySize` 不是列，是查询时用 `length(req_body)` / `length(res_body)` 现算的。

想直接查库（可选）：`sqlite3 data/webwright.db "select method,status,url from browser_network_records order by id desc limit 20"`。
删掉 `data/webwright.db` = 清空所有历史记录。

## 配置与优先级

`config.json` → 命令行参数覆盖之 → 内置默认值兜底。

| 字段 | 默认 | 说明 |
|---|---|---|
| `addr` | `127.0.0.1:50050` | 监听地址。**别改 0.0.0.0** |
| `dbPath` | `data/webwright.db` | SQLite 路径（目录会自动建） |
| `authUser` / `authPassword` | 空 | 两个都为空 = 不校验。设了就所有 `/api/*` 都要 token |
| token | — | `HMAC-SHA256(key="webwright-media-hub-v1", msg=authPassword)` 的十六进制；改密码旧 token 立即失效 |

## 已知限制（说「做不到」之前先看这里）

| 想做的事 | 能不能 | 原因 |
|---|---|---|
| 读顶层页面 DOM / 文本 / 表单值 | ✅ | content script |
| 点 DOM 元素 / 填 input | ✅ | 合成事件；校验 `isTrusted` 的（滑块、验证码）会失败 |
| 抓 fetch / XHR | ✅ | 只这两类 |
| 读**同源** iframe 正文 | ✅ | `js` 里取 `iframe.contentDocument.body.innerText` |
| 读**跨域** iframe | ❌ | content script 只注入顶层框架（`all_frames: false`） |
| canvas / video / 地图上按坐标操作 | ✅ | `mouse` 视口坐标合成事件 + `frame` 抓视频帧；校验 `isTrusted` 的会失败 |
| 页面 JS 里的变量 | ⚠️ | 只能通过 `js` 在页面内取 |
| 单个返回值很大 | ⚠️ | 服务端不设上限，但几十 MB 一次回会很慢也吃内存，自己在 `code` 里裁字段 |

其他：

- 扩展重载后**必须刷新页面**，新 content script 才会装上去（老页面还是旧代码）
- 快照返回 0 个元素、network 返回 0 条，不等于页面是空白 —— 常见原因是主体在跨域 iframe 里
- 页面 CSP 不允许 `unsafe-eval` 时 `js` 会返回 `eval failed: ...`
