# GET /api/browser/bookmarks

查询 Chrome 书签，返回展平后的列表，带上所属文件夹路径。

查询参数：

| 参数 | 说明 |
|---|---|
| `query` | 按标题或 URL 模糊匹配，忽略大小写；省略或为空返回全部 |
| `limit` | 返回条数上限，默认 100，最大 1000 |

```
GET /api/browser/bookmarks?query=example&limit=50
```

```json
{
  "ok": true,
  "data": {
    "query": "example",
    "total": 3,
    "items": [
      {
        "id": "123",
        "title": "示例站点",
        "url": "https://example.com/",
        "folder": "书签栏 / 工具",
        "dateAdded": 1730000000000
      }
    ]
  }
}
```

`total` 是过滤后的总数，`items` 受 `limit` 截断。`folder` 为 `书签栏 / 子文件夹` 形式，直接放在书签栏时只有 `书签栏`。

---

[← 接口索引](../README.md)
