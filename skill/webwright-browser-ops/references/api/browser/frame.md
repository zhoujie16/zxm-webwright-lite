# POST /api/browser/frame

从页面里的 `<video>` 元素抓取**当前帧**，缩放到指定宽度后返回 JPEG base64。不截整个桌面、不受窗口遮挡影响，适合视频流页面（云游戏等）按帧取图。

请求：

```json
{"tabId": 2010682855}
{"tabId": 2010682855, "selector": "video", "maxWidth": 960, "quality": 0.8}
```

| 参数 | 说明 |
|---|---|
| `tabId` | 省略时用当前活动标签页 |
| `selector` | 视频元素选择器，默认 `video`；命中元素必须是 `<video>` |
| `maxWidth` | 缩放后最大宽度（像素）；省略/0 保持原始分辨率，等比缩放 |
| `quality` | JPEG 质量 0.1~1，默认 0.85 |

响应：

```json
{
  "ok": true,
  "data": {
    "width": 1920,
    "height": 1080,
    "sourceWidth": 1920,
    "sourceHeight": 1080,
    "contentType": "image/jpeg",
    "bytes": 302464,
    "base64": "/9j/4AAQ…"
  }
}
```

- 实现：content script 把 `<video>` 当前帧 `drawImage` 到 canvas，再 `toDataURL('image/jpeg')`
- 失败：`video element not found`（没有视频元素或选择器命中非 video）、`video not ready`（视频宽高为 0，尚未加载完成）、`canvas unavailable`
- 返回体可能较大（1920×1080 约 0.3MB base64），高频调用请配合 `maxWidth` 降低体积
- 视频若受跨域/DRM 限制导致 canvas 被污染，`toDataURL` 会报错，此接口不适用

---

[← 接口索引](../README.md)
