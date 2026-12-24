# POST /api/browser/js

在**页面主世界**执行一段 JS。用于两类场景：

1. **读页面内嵌的状态数据**：不少站点把首屏数据写进 `window` 全局变量（Next.js 的 `window.__NEXT_DATA__`、Nuxt 的 `window.__NUXT__`、或站点自己的 `window.__INITIAL_STATE__`），这类数据没有对应的 XHR 接口，`network` 抓不到
2. **借页面自己的能力发请求**：例如调用页面里的签名函数拿 `X-s` / `X-t` 头，再以登录身份请求需要签名的接口，省去自行实现签名算法

`code` 作为 **async 函数体**执行，可以写 `return`，也可以写 `await`。

请求：

```json
{
  "tabId": 2010670337,
  "code": "return window.__INITIAL_STATE__.user",
  "timeoutMs": 10000,
  "allFrames": false
}
```

| 参数 | 说明 |
|---|---|
| `tabId` | 省略时用当前活动标签页 |
| `code` | 必填，async 函数体，结果用 `return` 返回 |
| `timeoutMs` | 页面内执行上限，100~900000，默认 10000；服务端等待在此基础上多留 5 秒 |
| `allFrames` | 默认只注入主 frame；为 `true` 时注入所有 frame，返回 `results` 数组 |

响应（主 frame）：

```json
{"ok": true, "data": {"value": {"name": "alice", "level": 3}, "type": "object"}}
```

响应（`allFrames: true`）：

```json
{"ok": true, "data": {"allFrames": true, "results": [{"ok": true, "value": 1, "type": "number"}]}}
```

带 `await` 的例子（借用页面签名函数请求分页接口）：

```json
{
  "tabId": 2010670337,
  "code": "const r = await fetch('/api/list?page=1&size=30'); return await r.json();"
}
```

- 返回值会做 JSON 安全化：`undefined` 回成 `{"value": null, "type": "undefined"}`；函数、DOM 节点、循环引用等不可序列化的值退化成字符串
- **Vue 系站点要拆 ref**：拿到的可能是水合后的响应式 store，里面的数组字段是 ref 对象（带 `__v_isRef` / `_rawValue`），直接 `JSON.stringify` 只会序列化出 ref 壳子。取值前先拆：`const un=v=>(v&&v.__v_isRef)?v.value:v;`
- 页面 CSP 不允许 `unsafe-eval` 时 `new Function` 会失败，返回 `{"ok": false, "error": "eval failed: ..."}`
- 返回值没有硬性上限（后端 WebSocket 不设限），但一次回几十 MB 会很慢、也吃内存 —— 大对象自己在 `code` 里裁（`.slice(0, 2000)` 之类）
- 这个接口等价于**以当前登录身份在该页面执行任意 JS**（能读 `localStorage`、能带 Cookie 发请求），只在本机 `127.0.0.1` 暴露，不要对外网开放

---

[← 接口索引](../README.md)
