# GET /api/browser/text

读取页面内容。`selector` 为空读整个 body。也支持 `POST`，body 为 `{"tabId": 1, "selector": ".detail-panel"}`。

`format` 默认 `text`（纯文本）；传 `html` 时返回该区域的 `innerHTML`，用于需要区分节点结构的场景（如聊天气泡左右、已读标记）。

```
GET /api/browser/text?tabId=2010668005&selector=.detail-panel
GET /api/browser/text?tabId=2010668005&selector=.message-list&format=html
```

```json
{"ok": true, "data": {"selector": ".detail-panel", "format": "text", "text": "页面正文……"}}
```

```json
{"ok": true, "data": {"selector": ".message-list", "format": "html", "html": "<div class=\"...\">…</div>"}}
```

- `format` 传其他值按 `text` 处理
- 选择器不存在 → `{"ok":false,"error":"selector not found: .xxx"}`
- `format=text` 会做归一化：`[ \t]+` 收成单个空格、3 个以上连续换行压成 2 个、首尾 trim；`format=html` 是原样 `innerHTML`，不做归一化

---

[← 接口索引](../README.md)
