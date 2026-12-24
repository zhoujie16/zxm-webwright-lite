# POST /api/browser/click

按 `ref` 点击；也可以传 `selector` 直接按 CSS 选择器点击。`selector` 能命中隐藏元素（如 hover 才展开的菜单项），派发事件不要求元素可见。

```json
{"tabId": 2010668005, "ref": "e21"}
```

```json
{"tabId": 2010668005, "selector": ".menu .delete"}
```

```json
{"ok": true, "data": {"ref": "e21", "selector": "", "tag": "a", "text": "示例链接"}}
```

失败：ref 失效或选择器匹配不到 → `{"ok":false,"error":"element not found, take a new snapshot or check selector"}`

> 用 `selector` 时没有快照校验，写错会点到意料之外的元素，涉及删除、发送这类操作要先用 `text` / `html` 确认结构。

---

[← 接口索引](../README.md)
