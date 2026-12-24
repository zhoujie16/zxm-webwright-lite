# 抓某个操作触发的接口

```
t = Date.now() 毫秒                                    → 先取一次时间戳
POST /api/browser/click {tabId, ref}                   → 触发操作（翻页、展开、搜索都行）
GET  /api/browser/network?tabId=…&since=t&filter=api/list
```

`since` 是前端记录时间（13 位毫秒），只查 `>= since` 的记录 —— 用它把操作之前的旧请求排掉。

- 记录是**异步上报**的，请求完成后还要几十~几百毫秒才在库里；马上查不到就隔 300~500ms 再查一次
- 旧写法 `clear=1` 已移除，别再用它清缓冲
- `filter` 是 URL 子串；拿到 `uuid` 后可以用 `?uuid=…&withBody=1` 看单条的完整请求体/响应体

---

[← 接口索引](../README.md)
