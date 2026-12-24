# POST /api/browser/image

从页面上取一张图片，**返回 base64，不落盘**。存不存、存到哪、叫什么名字由调用方决定。

请求（`url` 与 `selector` 二选一，都给时 `url` 优先）：

```json
{"tabId": 2010670345, "selector": ".user-info .avatar img"}
```

```json
{"tabId": 2010670345, "url": "https://cdn.example.com/avatar.webp"}
```

| 参数 | 说明 |
|---|---|
| `tabId` | 省略时用当前活动标签页 |
| `selector` | 页面元素。选中的是 `<img>` 就用它，否则取它内部第一个 `<img>`；地址取 `currentSrc`（浏览器实际渲染的那张），取不到才用 `src` |
| `url` | 直接给图片地址 |
| `maxBytes` | 图片字节上限，默认 5 MB，最大 8 MB。超过直接报错，不截断 |
| `timeoutMs` | 页面内读取超时，1000~60000，默认 15000 |

响应：

```json
{
  "ok": true,
  "data": {
    "url": "https://cdn.example.com/avatar.webp",
    "contentType": "image/webp",
    "bytes": 51528,
    "fromCache": true,
    "base64": "UklGRiQAAABXRUJQVlA4…"
  }
}
```

- `fromCache` 为 `true` 表示这次直接吃了浏览器缓存（`performance` 里该资源的 `transferSize` 为 0），没走网络
- **实现方式**：扩展在页面主世界 `fetch(src, {credentials:'omit', cache:'force-cache'})` 读字节再转 base64。`currentSrc` 保证取的是屏幕上那张；`omit` 是因为跨域图片多是 `ACAO: *`，带凭证会被拦；`force-cache` 优先复用页面已经加载过的缓存
- **不落盘**：接口只负责把字节交出来，落盘由调用方按自己的目录规范处理
- 图片域不给 `Access-Control-Allow-Origin` 时取不到响应体，报 `TypeError: Failed to fetch`。这种情况只能用 `GET /api/browser/network` 拿地址、由后端另行下载
- 懒加载图片在元素进入视口前 `src` 可能是占位图，先用 `/api/browser/scroll` 滚到位再取

---

[← 接口索引](../README.md)
