# 打开详情页、读完关闭

```
POST /api/browser/open  {url}                            → 返回 tabId（等页面加载完 + 500ms 渲染停顿）
GET  /api/browser/text?tabId&selector=.detail-panel
POST /api/browser/close {tabId}
```

`open` 只接受 `http://` / `https://`。新标签页会切到前台，方便盯着看它做了什么。

---

[← 接口索引](../README.md)
