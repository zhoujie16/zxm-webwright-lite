# GET /api/browser/network

查询页面上报的网络请求记录。页面里的 `fetch` 与 XHR 由扩展在主世界 hook 捕获，每条完成后**异步上报后端落库**（接口见 [network-records.md](network-records.md)），本接口只查 SQLite，不再经 WebSocket 向扩展实时读取。

注入由工具栏弹窗的「网络记录」开关控制，**默认开启**；关闭后不再注入，也不会上报新记录。开关改动只对之后加载的页面生效，需刷新页面。历史记录保留在库里。

```
GET /api/browser/network?tabId=2010668005
GET /api/browser/network?tabId=2010668005&filter=api/list&limit=20
GET /api/browser/network?tabId=2010668005&since=1763012345000
GET /api/browser/network?page=1&pageSize=50&filter=api/list&method=POST&status=200&withBody=0
GET /api/browser/network?uuid=b2b2c0f4-6d4e-4d1e-9e6a-0b1c2d3e4f5a
```

| 参数 | 说明 |
|---|---|
| `tabId` | 省略时按旧语义取当前活动标签页；**传了 `page`、`uuid` 或 `pick` 时 `tabId=0` 表示不限标签页**（后台查询/投影用） |
| `filter` | 按 URL 子串过滤，空则不过滤 |
| `limit` | 只取最后 N 条，`0` 或省略为全部；投影模式下是输出条目上限（默认 5000） |
| `since` | 只查前端记录时间（13 位毫秒）`>= since` 的记录，用于排除操作前的旧记录 |
| `pageId` | 只查某个页面实例的记录（刷新页面后会变化） |
| `client` | 按执行客户端名过滤 |
| `method` | 按请求方法过滤（自动转大写） |
| `status` | 按状态码过滤（`0` 表示无响应/失败） |
| `from` / `to` | 按前端记录时间 `startAt` 范围过滤，13 位毫秒 |
| `page` / `pageSize` | 后台分页模式：按 `start_at DESC, seq DESC, id DESC` 倒序分页，`pageSize` 默认 50、上限 200；返回 `data` 额外含 `page`、`pageSize`，`total` 为匹配总数 |
| `withBody` | `0`/`false` 时列表不返回 `reqBody`/`resBody` 大字段，但仍返回 `reqBodySize`/`resBodySize` |
| `uuid` | 查单条完整记录详情（带完整请求/响应体），返回 `records` 数组（通常 1 条） |
| `path` / `pick` | 投影模式，见下 |
| `bodyOnly` / `recordStart` / `recordCount` | 原始报文分页模式，见下 |

> 原 `clear=1` 参数已移除：刷新/页面切换后记录都保留在库里，需要「只看某次操作之后的请求」请用 `since`（操作前取一次 `Date.now()` 毫秒值）。

```json
{
  "ok": true,
  "data": {
    "total": 37,
    "records": [
      {
        "id": 35,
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
        "receivedAt": 1763012345890,
        "durationMs": 213,
        "status": 200,
        "statusText": "",
        "reqHeaders": {"content-type": "application/x-www-form-urlencoded"},
        "reqBody": "city=101020100&page=1",
        "reqBodySize": 24,
        "resHeaders": {"content-type": "application/json;charset=UTF-8"},
        "resBody": "{\"code\":0,\"zpData\":{...}}",
        "resBodySize": 1234,
        "error": ""
      }
    ]
  }
}
```

- 每条记录含：`kind`（fetch / xhr）、方法、URL、发起页面、前端记录时间戳 `startAt`、入库时间 `receivedAt`、耗时、状态码、请求头、请求体、响应头、响应体、`uuid`、`pageId`、`seq`、`client`、`tabId`、请求体/响应体字符长度 `reqBodySize`/`resBodySize`
- **响应体不截断**；单字段可能很大（列表接口常见几百 KB）
- 记录顺序按 `startAt` 升序、同时间按页面内 `seq`、再按入库 `id` 排序，即页面发起请求的顺序
- 只记录 `fetch` 与 XHR，**不含** `img`、`script`、`css` 等资源加载
- 打给**本后端自己**的请求不记：扩展上报前会丢掉「url 或 pageUrl 以配置的服务地址开头」的记录（否则开着 `/ui` 页面时它每 5 秒一次的 `/api/browser/status`、以及它自己的 `network` 查询会把自己刷进记录表）
- 请求头只包含页面 JS 显式设置的那些，浏览器自动附加的 `Cookie`、`User-Agent` 等拿不到；`reqHeaders` 与 `resHeaders` 的**键统一小写**
- 跨域的不透明响应（`opaque`）读不到响应体：`status` 为 0、`resHeaders` 空、`resBody` 写成 `[skipped: unknown content-type]`（拿不到 content-type 就走跳过分支）
- 记录是**异步上报**的：请求完成后还要经过页面到扩展、扩展到后端两跳，查询时可能比请求完成晚几十到几百毫秒；需要立刻拿结果的话隔 300~500ms 重查一次即可
- 上传失败会在扩展侧等 10 秒重试，最多 3 次；只有重试仍失败才会缺记录
- 页面刷新前的旧记录仍保留在库中；扩展重载后**必须刷新页面**才会重新安装 hook

### 投影模式（只回需要的字段）

默认返回整条 HTTP 响应体（`resBody`）。请求体里带上 `pick` 就切到投影模式：后端解析库里的响应体、只返回指定字段，避免大报文再传到调用方。

⚠️ `pick` 是「字段 → 路径」的映射，**只能放 JSON 请求体（POST）**，查询串表达不了；只给 `path` 不给 `pick` 不会进投影模式（退回普通列表）。投影模式下 `page` / `pageSize` 无效（扫全部匹配记录，输出条数由 `limit` 限）。

```json
{
  "filter": "api/list",
  "path":   "data.items",
  "pick": {
    "id": "id",
    "name": "user.name",
    "firstTag": "tags[0]"
  },
  "limit": 200
}
```

| 参数 | 说明 |
|---|---|
| `path` | 从响应体哪一层切开取元素，省略则整个响应体当作一个元素 |
| `pick` | 「输出字段 → 路径表达式」的映射，由调用方给出 |
| `limit` | 投影模式下是**输出条目上限**，0 或省略按 5000 处理 |

路径表达式只有三种写法，不做通配和条件过滤：

| 写法 | 含义 |
|---|---|
| `a.b.c` | 逐层取对象字段 |
| `arr[]` | 展开数组，对每个元素取值；此时该字段返回数组 |
| `arr[0]` | 取数组下标 |
| `.` | 元素自身，用于整块保留（把整块原始对象原样带出） |

响应：

```json
{
  "ok": true,
  "data": {
    "total": 198,
    "items": [{"id": 1, "name": "alice", "firstTag": "hot"}],
    "records": 12,
    "skipped": 0,
    "pageUrl": "https://example.com/list"
  }
}
```

- `records` 是参与投影的记录条数，`skipped` 是响应体不是 JSON 而被跳过的条数。
- 带 `[]` 的路径返回数组，不带则返回第一个值；沿途缺失的节点直接跳过，不会报错。
- 只对 JSON 响应体有效；非 JSON 或二进制响应体投影不了，会记入 `skipped`。

### 原始报文分页模式

`bodyOnly=true`（GET 用 `bodyOnly=1`）只回每条记录的原始响应体，配合 `recordStart` / `recordCount` 按匹配到的记录序号切片，避免一次拉太多大报文；`recordCount=0` 时只返回匹配总数。

```json
{"tabId": 2010668005, "filter": "api/list", "bodyOnly": true, "recordStart": 0, "recordCount": 2}
```

```json
{
  "ok": true,
  "data": {
    "total": 12,
    "records": [
      {"index": 0, "url": "https://...", "pageUrl": "https://...", "body": "{...}"}
    ]
  }
}
```

---

[← 接口索引](../README.md)
