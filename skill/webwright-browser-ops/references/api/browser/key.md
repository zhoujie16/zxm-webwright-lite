# POST /api/browser/key

在页面派发**合成键盘事件**（`KeyboardEvent`，`isTrusted=false`，由 content script 在页面里对 `document.body` 派发）。适合 canvas / 视频画面这类页面级键盘监听；需要被页面接受合成事件才有效。

请求：

```json
{"tabId": 2010682855, "key": "w", "type": "down"}
{"tabId": 2010682855, "key": "w", "holdMs": 2000}
```

| 参数 | 说明 |
|---|---|
| `tabId` | 省略时用当前活动标签页 |
| `key` / `code` | 二选一或都给；如 `"key":"w"` 或 `"code":"KeyW"`，会互相推算；数字键 `key:"7"` 未传 `code` 时自动补 `code:"Digit7"`、`keyCode:55` |
| `type` | `tap`（默认，按下再抬起）/ `down`（只按下）/ `up`（只抬起）；组合键用多次 `down`/`up` 实现 |
| `holdMs` | 仅 `tap`，按住时长（毫秒），默认 80，最大 120000 |
| `keyCode` | 可选，不传时按 `key`/`code` 推算 |

响应：

```json
{"ok": true, "data": {"type": "tap", "key": "w", "code": "KeyW", "keyCode": 87, "holdMs": 2000}}
```

- 失败：`key or code required`、`type must be tap, down or up`
- 合成事件不会被页面当作受信任输入；若页面校验 `event.isTrusted` 会忽略，需改用系统级输入模拟
- 按下与抬起要成对，`down` 后记得补 `up`，否则按键会一直处于按下状态

---

[← 接口索引](../README.md)
