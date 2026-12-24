# POST /api/browser/scroll

滚动页面，用于触发需要滚动才会发生的加载（列表分页、懒加载）。

**页面的滚动容器往往不是 `window`**：不少站点把列表装在 `overflow-y:auto` 的内部 div 里，滚 window 完全没反应（`scrollHeight == clientHeight` 就是信号）。本接口会先找出页面里内容最高的可滚动元素，再推它的 `scrollTop`。

请求：

```json
{"tabId": 2010670238, "times": 2, "dy": 600, "intervalMs": 300, "selector": ""}
```

| 参数 | 说明 |
|---|---|
| `tabId` | 省略时用当前活动标签页 |
| `times` | 连续滚动次数，1~20，默认 1 |
| `dy` | 每次滚动像素，省略为视口高度的 90% |
| `intervalMs` | 每次之间的等待，0~5000，默认 400 |
| `selector` | 给定时滚到该元素底部（`scrollIntoView`），忽略 `dy` |

响应：

```json
{"ok": true, "data": {"ok": true, "moved": true, "scrollTop": 678, "scrollHeight": 2563, "clientHeight": 753}}
```

- `moved` 表示 `scrollTop` 前后是否变化；连续多次 `moved:false` 且高度不变，说明到底了。
- 滚动出去的内容要**留时间加载**：调用方应在滚动后轮询数据接口确认新内容到达，而不是固定睡一下（一个新分页通常 0.5~2 秒才回来）。

---

[← 接口索引](../README.md)
