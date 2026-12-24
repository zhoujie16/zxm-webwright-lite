# POST /api/browser/open

打开新标签页并切到前台，等页面加载完成（含 500ms 渲染停顿）再返回。

请求：

```json
{"url": "https://example.com/page/1"}
```

- `url` 必填，只接受 `http://` / `https://`
- 新建的标签页会立即成为当前活动标签，方便观察执行过程

响应：

```json
{"ok": true, "data": {"tabId": 2010668065, "url": "https://...", "title": "示例页面"}}
```

失败：URL 非法 → `{"ok":false,"error":"url required"}`；20s 内未加载完 → 返回最后一次已知状态。

---

[← 接口索引](../README.md)
