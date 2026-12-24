# 系统接口：健康检查 / 登录 / 扩展通道

这几个平时不用主动调，列出来是为了完整性。

## 其它路径

| 路径 | 行为 |
|---|---|
| `/` | 未登录会被 302 到 `/login`，那里是一段纯文本说明（不是页面） |
| `/login` | 同一段说明文字（不需要 token） |
| `/ui` | **网络记录查看页**（单文件页面，内嵌在二进制里；不需要 token，页面里填） |
| 其它 `/api/*` | 统一回 JSON：`404 {"ok":false,"error":"not found"}` |

## GET /ui

浏览器直接打开的一个只读页面，不用登录、也不带任何数据（页面里的接口调用自己带 `X-Auth-Token`）。

- 顶部：扩展在线状态（每 5 秒查一次 `/api/browser/status`）、刷新、清空全部、换 token
- 筛选：URL 关键字（`filter`）、客户端、tabId、方法、状态码、时间范围（`from`/`to`）、每页条数
- 列表：时间 / 方法 / 状态码 / 耗时 / 请求与响应大小 / URL，点一行看详情
- 详情：请求头体、响应头体（JSON 自动格式化），可复制响应体、删单条
- 背后调的就是 `GET /api/browser/network`、`GET /api/browser/network?uuid=`、`DELETE /api/browser/network/records[/{id}]`

页面源码在 `server/internal/webui/index.html`（`go:embed` 进二进制，改完要重新编译）。

## GET /healthz

健康检查，**不需要 token**（也用于扩展弹窗的「本机服务」判断）。

```
GET http://127.0.0.1:50050/healthz
→ 200  ok
```

返回的是纯文本 `ok`，不是 JSON。

## POST /api/auth/login

用 `config.json` 里的 `authUser` / `authPassword` 换 token。

```json
{"username": "friend", "password": "wl-**********"}
```

```json
{"ok": true, "data": {"token": "f669adb0…"}}
```

- 同时会种一个 HttpOnly 的 `auth` cookie（页面用），token 给扩展和 curl 用
- 用户名或密码错 → HTTP `401` `{"ok":false,"error":"用户名或密码错误"}`
- **没配** `authUser` / `authPassword`（鉴权关闭）时：直接返回 `{"ok":true,"data":{"token":""}}`
- 不需要 token（它本身就是换 token 的）

## POST /api/auth/logout

清掉 `auth` cookie，token 本身**不失效**（它由密码派生，改密码才会换）。

```json
{"ok": true}
```

## GET /api/auth/token

返回当前生效的 token（**需要**带 token 才能调，用来在页面里复制给扩展/工具）。

```json
{"ok": true, "data": {"token": "f669adb0…"}}
```

## GET /api/agent（WebSocket）

扩展连进来用的指令通道，**不是给脚本调的**。

```
ws://127.0.0.1:50050/api/agent?client=local&token=<token>
```

| 查询参数 | 说明 |
|---|---|
| `client` | 客户端名，只允许字母数字下划线短横、最长 32；不合法/不传 → `local` |
| `token` | 鉴权开启时必须带（WebSocket 加不了自定义头，只能走查询参数） |
| `server` | 扩展上报自己连的服务地址，后端记录备用（多机时用） |

协议：

- 后端 → 扩展：`{"id":"<自增>","type":"<指令>","payload":{…}}`
- 扩展 → 后端：`{"type":"result","id":"<同一个>","ok":true,"data":…,"error":""}`
- 扩展每 5 秒发 `{"type":"ping"}`，后端回 `pong`
- 同一 `client` 重连会替掉旧连接，并让旧连接上挂起的请求**立即失败**（报 `extension reconnected`）

---

[← 接口索引](README.md)
