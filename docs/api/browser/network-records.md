# `/api/browser/network/records`（上报 / 删除）

扩展内部使用的上报接口：页面 hook 捕获到一条 `fetch` / XHR 请求并拿到响应后，经 content script 桥接转给 background，由 background 异步 POST 本接口落库。一般不手工调用，查询请用 [GET /api/browser/network](network.md)。

上报失败（网络异常或非 2xx）时，扩展等 10 秒重试，最多重试 3 次（共最多 4 次请求）。同一 `uuid` 重复上报按幂等处理，直接返回成功。

## 请求

需要扩展 token（`Authorization: Bearer <token>`，未启用鉴权时可省略）。

```json
{
  "uuid": "b2b2c0f4-6d4e-4d1e-9e6a-0b1c2d3e4f5a",
  "client": "local",
  "tabId": 2010668005,
  "pageId": "0e9f1c2b-3a4d-4c5e-8f6a-7b8c9d0e1f2a",
  "seq": 35,
  "kind": "fetch",
  "method": "POST",
  "url": "https://example.com/api/list.json",
  "pageUrl": "https://example.com/list",
  "startAt": 1763012345678,
  "durationMs": 213,
  "status": 200,
  "statusText": "",
  "reqHeaders": {"content-type": "application/x-www-form-urlencoded"},
  "reqBody": "page=1&size=20",
  "resHeaders": {"content-type": "application/json;charset=UTF-8"},
  "resBody": "{\"code\":0,\"zpData\":{...}}",
  "error": ""
}
```

| 字段 | 必填 | 说明 |
|---|---|---|
| `uuid` | 是 | 前端生成的随机 UUID，唯一键，用于幂等去重 |
| `tabId` | 否 | 标签页 ID，background 从消息发送方取得后补上 |
| `client` | 否 | 客户端名，多台扩展共用一个后端时区分来源 |
| `pageId` | 否 | 页面实例 ID，每次页面加载（hook 注入）生成一次 |
| `seq` | 否 | 页面内自增序号，用于同页面请求排序 |
| `startAt` | 否 | 前端记录时间，13 位毫秒时间戳 |
| 其余 | 否 | `kind` / `method` / `url` / `pageUrl` / `durationMs` / `status` / `statusText` / `reqHeaders` / `reqBody` / `resHeaders` / `resBody` / `error` |

## POST 响应

```json
{"ok": true}
```

- 缺 `uuid` 返回 HTTP `400`
- 写库失败返回 HTTP `500`

## DELETE `/api/browser/network/records` — 删除全部记录

清理数据用，删除 `browser_network_records` 表全部记录，无法恢复。需要鉴权凭证（与普通接口一致）。

```json
{"ok": true, "data": {"removed": 128}, "error": ""}
```

## DELETE `/api/browser/network/records/{id}` — 删除单条记录

按主键 `id` 删除一条记录，返回删除条数（记录不存在时为 0）。

```json
{"ok": true, "data": {"removed": 1}, "error": ""}
```

| HTTP | error | 说明 |
|---|---|---|
| 400 | `invalid id` | `id` 不是正整数 |
| 405 | `method not allowed` | 非 DELETE |
| 500 | `delete failed` | 删除失败 |

## 行为与坑

- `receivedAt` 由服务端写入，前端无需传
- 响应体不截断，按原样入库
- 删除全部/单条均不可恢复；调用前自己确认一下

---

[← 接口索引](../README.md)
