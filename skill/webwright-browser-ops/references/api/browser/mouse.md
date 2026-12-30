# POST /api/browser/mouse

在**页面视口坐标** (x, y) 派发合成鼠标事件，不依赖页面 DOM 元素，适合点击 `<video>` 画面或画面上的坐标区域。事件在 `document.elementFromPoint(x, y)` 命中的元素上派发。

请求：

```json
{"tabId": 2010682855, "x": 1360, "y": 673}
{"tabId": 2010682855, "x": 600, "y": 400, "type": "down"}
```

| 参数 | 说明 |
|---|---|
| `tabId` | 省略时用当前活动标签页 |
| `x` / `y` | 必填，页面视口坐标（CSS 像素，相对浏览器内容区左上角，不是视频内部分辨率） |
| `type` | `click`（默认，完整按下→抬起→点击）/ `down` / `up` / `move` |
| `button` | 默认 0（左键），1 中键，2 右键 |
| `intervalMs` | `click` 按下到抬起的间隔，默认 30，最大 5000 |

响应（`type: "click"`）：

```json
{"ok": true, "data": {"type": "click", "x": 1360, "y": 673, "button": 0, "tag": "video"}}
```

- `click` 依次派发 `pointerdown` → `mousedown` →（间隔 `intervalMs`）→ `pointerup` → `mouseup` → `click`
- 失败：`x and y required`、`type must be click, down, up or move`
- 坐标是页面视口坐标；视频元素的位置/尺寸先从 `/js` 或 `/snapshot` 取 `getBoundingClientRect()` 再换算

---

[← 接口索引](../README.md)
