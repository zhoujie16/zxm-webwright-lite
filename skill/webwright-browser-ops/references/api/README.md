# 接口文档

给 AI 助手 / 脚本调用的 HTTP 接口。调用方发一个 HTTP 请求，后端通过 WebSocket 把指令下发给 Chrome 扩展，
扩展在你正在用的那个页面里执行，结果原路返回。

```
AI 助手 --HTTP--> 后端 --WebSocket--> Chrome 扩展 --> 当前标签页
               阻塞等结果，超时返回错误
```

Base URL：`http://127.0.0.1:50050`

## 调用约定

- 所有接口**同步**返回，不需要轮询任务状态
- `tabId` 省略时使用**当前活动标签页**（例外：传了 `page`、`uuid` 或 `pick` 的查询不受此限，见 network）
- 结果统一为 `{"ok": bool, "data": any, "error": string}`（业务失败也是这个结构，看 `ok`/`error`；只有 400/405 的入参错误是纯文本，见下面「错误码」）
- 页面里的定位靠 `ref`，不靠 CSS 选择器：先 `snapshot` 拿 ref，再 `click` / `input`
- `ref` 只在本次快照内有效，再次 `snapshot` 后旧 ref 全部失效

## 错误码

| HTTP | body | 说明 |
|---|---|---|
| 200 | `{"ok":false,"error":"..."}` | 指令执行失败（元素找不到、页面报错）—— 响应成功但 `ok:false` |
| 400 | **纯文本**：`url required` / `code required` / `tabId required` / `ref required` / `selector required` / `ref or selector required` / `url 或 selector 至少给一个` / `key or code required` / `type must be tap, down or up` / `type must be click, down, up or move` / `invalid json` | 参数没给、取值非法或 JSON 解析不了。⚠️ 这几个走的是 `http.Error`，**不是 JSON**，别去 `json.Unmarshal` |
| 400 | `{"ok":false,"error":"invalid id"}` | `DELETE /api/browser/network/records/{id}` 的 id 不是正整数（这个是 JSON） |
| 401 | `{"ok":false,"error":"未登录或凭证已失效"}` | token 没带或填错 |
| 404 | `{"ok":false,"error":"not found"}` | 路径不存在（`/api/*` 统一回 JSON 404） |
| 405 | **纯文本** `method not allowed` | HTTP 方法不对（同样不是 JSON） |
| 500 | `{"ok":false,"error":"delete failed"}` | 删网络记录失败 |
| 503 | `{"ok":false,"error":"extension_offline"}` | 扩展没连上（先查 `/api/browser/status`） |
| 504 | `{"ok":false,"error":"command timeout"}` 或其它 | 后端等指令超时（页面卡住、选择器对不上） |

## 鉴权

所有 `/api/*` 都要凭证。三个入口认同一个 token：

| 场景 | 传法 |
|---|---|
| curl / 脚本 / AI | 请求头 `X-Auth-Token: <token>` 或 `Authorization: Bearer <token>` |
| 浏览器页面 | Cookie `auth=<token>` |
| WebSocket `/api/agent` | 查询参数 `?token=<token>`（扩展自己会带） |

拿 token：

```
POST /api/auth/login
{"username": "friend", "password": "***"}
→ {"ok": true, "data": {"token": "…"}}
```

（包里的 README 已经把那串 token 写好了，直接复制。）

## 接口清单

| 用途 | 方法 | 路径 | 文档 |
|---|---|---|---|
| 扩展是否在线 | GET | `/api/browser/status` | [browser/status.md](browser/status.md) |
| 列出标签页 | GET | `/api/browser/tabs` | [browser/tabs.md](browser/tabs.md) |
| 查书签 | GET | `/api/browser/bookmarks` | [browser/bookmarks.md](browser/bookmarks.md) |
| 打开标签页 | POST | `/api/browser/open` | [browser/open.md](browser/open.md) |
| 关闭标签页 | POST | `/api/browser/close` | [browser/close.md](browser/close.md) |
| 页面元素快照 | POST | `/api/browser/snapshot` | [browser/snapshot.md](browser/snapshot.md) |
| 读取文本 / HTML | GET、POST | `/api/browser/text` | [browser/text.md](browser/text.md) |
| 点击元素 | POST | `/api/browser/click` | [browser/click.md](browser/click.md) |
| 键盘事件（合成） | POST | `/api/browser/key` | [browser/key.md](browser/key.md) |
| 坐标鼠标事件（合成） | POST | `/api/browser/mouse` | [browser/mouse.md](browser/mouse.md) |
| 视频抓帧 | POST | `/api/browser/frame` | [browser/frame.md](browser/frame.md) |
| 输入文本 | POST | `/api/browser/input` | [browser/input.md](browser/input.md) |
| 等元素出现 | POST | `/api/browser/wait` | [browser/wait.md](browser/wait.md) |
| 滚动页面 | POST | `/api/browser/scroll` | [browser/scroll.md](browser/scroll.md) |
| 执行页面 JS | POST | `/api/browser/js` | [browser/js.md](browser/js.md) |
| 取页面图片（base64） | POST | `/api/browser/image` | [browser/image.md](browser/image.md) |
| 查询网络请求记录 | GET | `/api/browser/network` | [browser/network.md](browser/network.md) |
| 上报 / 删除网络记录 | POST、DELETE | `/api/browser/network/records`、`/{id}` | [browser/network-records.md](browser/network-records.md) |
| 健康检查 / 登录 / 扩展通道 | GET、POST | `/healthz`、`/api/auth/*`、`/api/agent` | [system.md](system.md) |

## 典型流程

| 场景 | 步骤 | 文档 |
|---|---|---|
| 在搜索框输入 | snapshot → input | [guides/type-in-search.md](guides/type-in-search.md) |
| 读列表页并点开详情 | tabs → snapshot → click → wait → text | [guides/read-list-page.md](guides/read-list-page.md) |
| 打开详情页、读完关闭 | open → text → close | [guides/open-detail-and-close.md](guides/open-detail-and-close.md) |
| 抓某个操作触发的接口 | 取时间戳 → click → network(since) | [guides/capture-triggered-api.md](guides/capture-triggered-api.md) |
| 读页面 SSR 内嵌状态 | network 找不到接口 → js 读全局变量 | [guides/read-ssr-state.md](guides/read-ssr-state.md) |

## 还想知道更多

- 通道原理、三档注入、网络 hook 链路、数据库表、已知限制 → [../how-it-works.md](../how-it-works.md)
- 改代码 / 重新编译 / 加一个指令要改哪四处 / 调试 → [../devel.md](../devel.md)
