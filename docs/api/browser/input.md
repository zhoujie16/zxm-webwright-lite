# POST /api/browser/input

按 ref 写入内容。input/textarea 走原生 setter 并派发 `input`/`change`，contenteditable 改 `textContent` 并派发 `InputEvent`。

```json
{"tabId": 2010668005, "ref": "e17", "text": "hello world", "submit": false}
```

- `submit` 为 `true` 时依次派发 `keydown`/`keypress`/`keyup`（Enter）

```json
{"ok": true, "data": {"ref": "e17", "value": "hello world"}}
```

---

[← 接口索引](../README.md)
