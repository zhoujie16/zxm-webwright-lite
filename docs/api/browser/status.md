# GET /api/browser/status

扩展是否在线。调用其他接口前可先检查。

`clients` 列出当前在线的客户端名：扩展连接时用 `?client=` 指定，不填就是 `local`（本机扩展）。多台设备共用一个后端时，各报各的名字。

```json
{"ok": true, "connected": true, "clients": ["local", "overseas"]}
```

- `connected`：是否有任意客户端在线
- 没指定客户端名的接口（如 `/api/browser/*`）默认发往 `local`，本地没连就返回 `503 extension_offline`

---

[← 接口索引](../README.md)
