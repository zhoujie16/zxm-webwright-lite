# POST /api/browser/wait

等元素出现且可见，用于点击后等待页面渲染。

```json
{"tabId": 2010668005, "selector": ".detail-panel", "timeout": 3000}
```

- `timeout` 单位毫秒，默认 3000
- 元素已存在则立即返回，`waited` 为 0

成功：

```json
{"ok": true, "data": {"selector": ".detail-panel", "found": true, "waited": 420}}
```

超时：

```json
{"ok": false, "error": "timeout", "data": {"selector": ".detail-panel", "found": false, "waited": 3000}}
```

---

---

[← 接口索引](../README.md)
