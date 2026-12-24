# POST /api/browser/snapshot

返回页面可交互元素清单。会给元素打上 `data-zxm-ref` 标记，供后续操作。

请求：

```json
{"tabId": 2010668005}
```

响应：

```json
{
  "ok": true,
  "data": {
    "url": "https://example.com/list",
    "title": "示例站点",
    "text": "页面可见文本",
    "elements": [
      {"ref": "e17", "tag": "input", "type": "text", "text": "", "href": "", "disabled": false},
      {"ref": "e21", "tag": "a", "type": "", "text": "示例链接", "href": "/job_detail/00e1812de52d9ee70nJ72Nq8EFZQ.html", "disabled": false}
    ]
  }
}
```

- 只包含可见元素（尺寸为 0、`display:none`、`visibility:hidden` 的跳过）
- 不做数量截断，页面有多少输出多少
- 元素 `text` 取 `innerText` → `value` → `aria-label` → `title` 之一，**截断到 60 字符**（长句子要另用 `text` 接口读）
- `ref` 形如 `e1`…`e999`，只接受这种格式（`click` / `input` 里传别的会当找不到）
- 包含 `a[href]`、`button`、`input`、`textarea`、`select`、`[role=button]`、`[contenteditable]`、`[onclick]`
- 另外识别 `cursor: pointer` 且内部没有原生可交互元素的 `div` / `li` / `span` / `td` / `section` / `article`，用于覆盖自定义可点击行（如聊天会话列表）；只取指针链最外层，避免父子重复

---

[← 接口索引](../README.md)
