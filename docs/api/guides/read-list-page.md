# 读列表页，逐条点开详情

```
GET  /api/browser/tabs                                   → 找到目标页的 tabId（url / title / active）
POST /api/browser/snapshot {tabId}                       → data.elements[] 里拿条目链接的 ref
POST /api/browser/click    {tabId, ref}                  → 点开第 N 条
POST /api/browser/wait     {tabId, selector:".detail-panel", timeout:5000}   → 等详情渲染
GET  /api/browser/text?tabId&selector=.detail-panel      → 读详情正文
POST /api/browser/click    {tabId, ref:<返回按钮>}        → 返回列表（或者 js history.back()）
```

要点：

- **每次返回列表后重新 `snapshot`**：ref 在下一次快照后全部失效，沿用上一轮的会点错
- 同名条目按 DOM 顺序对应列表顺序：取第 N 个同名元素的 ref 就是第 N 条
- 等渲染别用固定 sleep，用 `wait`；`wait` 超时返回 `ok:false` + `data.waited`
- 需要滚动才加载的列表：`scroll` 之后用 `network` 轮询确认新数据到了再继续

---

[← 接口索引](../README.md)
