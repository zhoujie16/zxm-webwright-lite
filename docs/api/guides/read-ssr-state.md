# 读 SSR 内嵌状态（没有 XHR 接口的站点）

有些站点的首屏数据不走接口，直接写在 HTML 里（Next.js 的 `window.__NEXT_DATA__`、Nuxt 的 `__NUXT__`、
或站点自己的 `window.__INITIAL_STATE__`）。

判断办法：先用 `GET /api/browser/network` 看整页请求，如果找不到承载数据的接口，就是 SSR → 改走 `js`：

```
POST /api/browser/js
{"code": "return window.__NEXT_DATA__.props.pageProps"}

POST /api/browser/js
{"code": "const s = window.__INITIAL_STATE__; return {list: s.list.slice(0,5), hasMore: s.hasMore}"}
```

要点：

- `code` 是 **async 函数体**，要拿结果必须自己写 `return`（忘了会静默得到 `{"value":null,"type":"undefined"}`）
- 大对象自己在 `code` 里裁字段（整包可能几 MB；后端不设上限，但越大越慢）
- Vue 系站点里字段可能是 ref 对象（带 `__v_isRef`），先拆：`const un=v=>(v&&v.__v_isRef)?v.value:v;`

---

[← 接口索引](../README.md)
