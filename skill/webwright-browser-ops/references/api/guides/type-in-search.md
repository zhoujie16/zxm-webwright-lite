# 在搜索框输入

```
POST /api/browser/snapshot {tabId}                                → 在 data.elements[] 里找 input，记下 ref
POST /api/browser/input    {tabId, ref, text:"关键词", submit:true} → submit:true 会补发 Enter 键
```

`input` 走原生 setter 再派发 `input`/`change`，React/Vue 受控组件能收到。用完这个 ref 就废了（页面重渲染），
下一步要再点东西请重新 `snapshot`。

---

[← 接口索引](../README.md)
