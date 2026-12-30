---
name: webwright-browser-ops
description: "Use when reading or operating the user's own Chrome through webwright-lite (127.0.0.1:50050)."
version: 1.0.0
license: MIT
metadata:
  tags: [browser, automation, webwright, chrome-extension]
---

# 操作浏览器 → 走 webwright-lite

用户说「看下这个页面」「点一下这个」「帮我填个表」「抓一下这个接口」时，用的是**他自己那个 Chrome**
（带他所有登录态），由本机的 webwright-lite 后端 + Chrome 扩展代理。

**不要去起 Playwright / headless 浏览器 / chrome-devtools MCP / CDP（9222）/ 桌面截图。**
那些连的都不是用户正在用的这个浏览器：读不到他的登录态，页面也是新的空白实例。
已经走错就当场切回 50050 重探一轮，别把别处读到的页面当成用户浏览器的现状。

## 怎么调

后端：`http://127.0.0.1:50050`（本机，别改成外网地址）。

每个请求都要带请求头：

```
X-Auth-Token: f669adb06ee99ff81ec242369d747abd1ee427b7345df5ec99de63cc3da38a73
```

（这串是 `config.json` 里 `authPassword` 经 HMAC-SHA256 派生的；改了密码要去扩展弹窗里一起换。）

统一返回 `{"ok":true,"data":...,"error":""}`。`tabId` 不传 = 当前活动标签页。

### 现成命令：`scripts/wl.py`（主用；python3 标准库，无第三方依赖）

```bash
export WL_TOKEN=<token>        # 或 echo <token> > ~/.webwright-lite-token
python3 scripts/wl.py status
python3 scripts/wl.py text --selector .detail    # --format html 拿 innerHTML
python3 scripts/wl.py snapshot                   # 元素快照 → 拿 ref
python3 scripts/wl.py click --ref e12
python3 scripts/wl.py input --ref e5 --text hello --submit
python3 scripts/wl.py js --code 'return document.title'
python3 scripts/wl.py network --filter api/list --page 1 --pageSize 20
python3 scripts/wl.py network --filter api/list --path data.items --pick 'id=id,title=title'   # 投影
```

`python3 scripts/wl.py -h` 有全部子命令与参数（需要 python3：Mac 上装过 Xcode Command Line Tools 就有，
没有的话 `xcode-select --install`）。下面写的 curl 是原始调用，脚本没覆盖的再手写。

### 第一动作永远是 status

```bash
curl -s -H "X-Auth-Token: $T" http://127.0.0.1:50050/api/browser/status
# {"clients":["local"],"connected":true,"ok":true}
```

- `connected:false` 或后面接口返 `503 extension_offline` → **停下来告诉用户扩展/后端没连上**，让他自己处理，别重启进程、别换工具硬试。
- `504 command timeout` → 页面没响应（或选择器对不上）。
- `401` → token 没带或填错。
- `clients` 有多个名字时（多台机器共用一个后端），执行指令要带 `?client=<名>` 指定由哪台做；不带默认 `local`。

## 读页面：先看再说，别乱点

```bash
curl -s -H "X-Auth-Token: $T" http://127.0.0.1:50050/api/browser/tabs      # 先看有哪些标签页
curl -s -H "X-Auth-Token: $T" 'http://127.0.0.1:50050/api/browser/text'    # 当前页正文
```

- **每次「看下当前页面」都重新 `tabs` + `text`**，别沿用上一轮的 tabId（页面可能已经跳转）。
- 整页 text 可能几万字符：`curl -o /tmp/page.txt` 落盘，再用 python 取字段，别让终端截断。
- 「看一下」「我填的对不对」= **只读**，不要发 click / input / js 去展开面板。想读字段对照，用 `snapshot` 的 `elements[].text`（那就是 value）或一段只读 `js`。
- 读已填表单：`snapshot` 的 `elements[].text` 只有值没有 label → 用 `js` 遍历 `label[for]` 对齐 `{label, value}`。
- checkbox / switch 的开关状态 **`text` 读不出来**（开着关着都是 `on`）→ 用 `js` 读 `.checked`。
- 是非题先给结论再补细节；用户问什么先答什么。

## 接口速查

**调用前先看参数页**：每个接口的完整参数表、默认值 / 取值范围、返回结构都**随本 skill 一起带着**，在
`references/api/browser/<接口>.md`（索引 `references/api/README.md`；通道原理/数据库/限制在 `references/how-it-works.md`）。
最常翻的是 `js.md`、`scroll.md`、`image.md`、`network.md`。

| 方法 | 路径 | 干什么 |
|---|---|---|
| GET | `/api/browser/status` | 扩展是否在线、有哪些 client |
| GET | `/api/browser/tabs` | 标签页列表（tabId/url/title/active） |
| GET | `/api/browser/bookmarks?query=&limit=` | 查书签 |
| POST | `/api/browser/open` | 新开标签页 `{"url":"https://..."}` → 返回 tabId（等加载完才回） |
| POST | `/api/browser/close` | 关标签页 `{"tabId":123}` |
| POST | `/api/browser/snapshot` | 元素快照，每个元素带 `ref` |
| GET | `/api/browser/text?tabId=&selector=&format=` | 读文本；`format=html` 拿 innerHTML |
| POST | `/api/browser/click` | `{"ref":"e23"}` 或 `{"selector":"..."}` |
| POST | `/api/browser/key` | 合成键盘事件 `{"key":"w","type":"tap"}` / `down` / `up`，`holdMs` 长按 |
| POST | `/api/browser/mouse` | 视口坐标合成鼠标事件 `{"x":600,"y":400,"type":"click"}` |
| POST | `/api/browser/frame` | 抓 `<video>` 当前帧回 JPEG base64 `{"selector":"video","maxWidth":960}` |
| POST | `/api/browser/input` | `{"ref":"e5","text":"hello","submit":false}` |
| POST | `/api/browser/wait` | 等元素出现 `{"selector":"...","timeout":5000}` |
| POST | `/api/browser/scroll` | 滚动（触发懒加载）`{"dy":800,"times":3}` |
| POST | `/api/browser/js` | 主世界执行 JS（async 函数体，**要自己写 `return`**）`{"code":"return document.title"}` |
| POST | `/api/browser/image` | 取图回 base64（不落盘）`{"selector":"img.cover"}` |
| GET | `/api/browser/network` | 查抓到的 XHR/fetch 记录 |

## 点击 / 输入的正确姿势

1. `POST /api/browser/snapshot` → 在 `data.elements[]` 里按 `text` 找目标，记下它的 `ref`
2. `POST /api/browser/click {"ref":"e23"}` → `sleep 2~3` → `GET /api/browser/text` 看结果
3. **`ref` 只在本次快照内有效**。再 snapshot 一次，旧 ref 全部失效；页面重渲染后也要重取。

- 一次快照只会认当前 DOM；列表页有 N 个同名「详情」按钮时，按 DOM 顺序取第 N 个的 ref。
- 依次点开多条：先点页面自己的「返回」按钮（要重新 snapshot 拿 ref），没有再 `js` 里 `history.back()`。
- 点击/输入是**合成事件**：页面若校验 `event.isTrusted`（滑块验证、风控表单）会失败 —— 这是扩展的天生限制，别硬试。
- 画面型页面（canvas / video）：`key` 发页面级键盘事件，`mouse` 按视口坐标点击（x/y 是视口 CSS 像素，先用 `js` 读 `getBoundingClientRect()` 换算），`frame` 抓 `<video>` 当前帧回 base64。`key` 的 `down`/`up` 必须成对。

## 抓页面请求（`/api/browser/network`）

> 人要看记录：`http://127.0.0.1:50050/ui` 有只读页面（筛选/分页/详情/删除）。你（AI）直接用下面的接口查，别去开页面。

扩展在所有 http/https 页面 hook 了 `fetch` 与 XHR，每条完成后异步上报（几百毫秒延迟）落进
`browser_network_records`，接口只查库、不等页面。

```bash
# 最近 20 条
curl -s -H "X-Auth-Token: $T" 'http://127.0.0.1:50050/api/browser/network?page=1&pageSize=20'

# 按 URL 子串过滤 + 只取 json 里的字段
curl -s -H "X-Auth-Token: $T" \
  'http://127.0.0.1:50050/api/browser/network?page=1&pageSize=20&filter=api/list&path=data.items'

# 某次操作之后的请求（操作前先取毫秒时间戳）
curl -s -H "X-Auth-Token: $T" \
  "http://127.0.0.1:50050/api/browser/network?page=1&since=$(($(date +%s)*1000))"

# 单条详情（带请求体/响应体）
curl -s -H "X-Auth-Token: $T" 'http://127.0.0.1:50050/api/browser/network?uuid=<uuid>&withBody=1'
```

参数：`filter`（URL 子串）/ `method` / `status` / `client` / `tabId` / `pageId` / `since` `from` `to`（13 位毫秒）/
`page`+`pageSize`（上限 200）/ `uuid` / `withBody=0`（列表只要大小不要 body）/ `path`（对 JSON 响应体取字段）/ `pick`（字段投影）。

**一个坑**：不带 `tabId` 又没带 `page` / `uuid` / `pick` 时，服务端会去问扩展「当前活动标签页是哪个」→ 扩展离线就 503。
查库时带上 `page=1`（或 `uuid=`）就绕开。

记录里有：`url` `method` `status` `durationMs` `startAt` `pageUrl` `tabId` `pageId` `seq`
`reqHeaders` `reqBody` `resHeaders` `resBody` `error`。

- `reqHeaders` **只有页面 JS 显式 set 的那些**（Cookie / UA 这类浏览器自动加的一律拿不到）
- `resHeaders` 的键全部小写
- `resBody` 只对文本类 content-type 读（json/text/javascript/xml/form）→ 其它写 `[skipped: <type>]`
- 刚拿到响应的一瞬间可能还是空串（fetch 的 body 是异步 clone 读的）
- 想在页面里重放某个请求：记下它的 `reqHeaders`，用 `/api/browser/js` 发同源 `fetch`（同源自带 cookie）
- `text` / `snapshot` 读不到、`network` 却有 → 说明这块内容是接口拉的，直接用记录里的结构化数据，比解析 DOM 全

### 读页面自带的 SSR 状态

比抓接口更稳，尤其首屏就是服务端渲染的站：

```bash
curl -s -H "X-Auth-Token: $T" -H 'Content-Type: application/json' \
  -X POST http://127.0.0.1:50050/api/browser/js \
  -d '{"code":"return JSON.stringify(window.__INITIAL_STATE__).slice(0,2000)"}'
```

`code` 按 **async 函数体**执行：可以 `await`、必须自己 `return`。忘了 `return` 会静默得到
`{"value":null,"type":"undefined"}`（不报错），容易误判成「页面没数据」。
`.slice(0,2000)` 这类截断很必要，整页状态可能几 MB。

## 能力边界（说「做不到」之前先看这里）

| 想做的事 | 行不行 | 说明 |
|---|---|---|
| 读顶层页面 DOM / 文本 / 表单值 | ✅ | `text` / `snapshot` |
| 点 DOM 元素、填 input | ✅ | `click` / `input`（`ref`）；合成事件，`isTrusted` 校验的会失败 |
| 抓 fetch / XHR | ✅ | 只这两类；img/script/css 资源不记 |
| 读**同源** iframe 正文 | ✅ | `js` 里 `iframe.contentDocument.body.innerText` |
| 读**跨域** iframe | ❌ | content script 只注入顶层框架；`snapshot` 0 元素、`network` 0 条常是这个指纹 |
| canvas / video / 地图上按坐标操作 | ✅ | `mouse`（视口坐标合成事件）+ `frame` 抓视频帧；合成事件，`isTrusted` 校验的会失败 |
| 滑块验证、验证码 | ❌ | 合成事件过不了风控，直接交给用户手动做 |
| 页面 JS 里的变量 | ⚠️ | 要从页面内取（`js`），外部进程读不到 |
| 用户浏览器里已登录的站点 | ✅ | 这就是本方案的核心价值 |

另外：**只读探测**（status/tabs/text/snapshot/network）可以直接跑；
**写操作**（click / input / 提交 / 发消息）属于不可逆动作 —— 先说清楚要做什么再点；
用户喊停就立刻停，一句话交代停在哪、做完哪些没做完。

## 排障

| 现象 | 原因 / 处理 |
|---|---|
| `503 extension_offline` | 扩展没连上：看扩展弹窗三格（地址 `http://127.0.0.1:50050`、token、客户端名）；后端窗口还活着吗 |
| `504 command timeout` | 页面卡住或没响应 |
| `401` | token 没带或填错 |
| 弹窗「当前页面 未注入，刷新页面」 | 刷新该标签页（装扩展之前开的老页面不会自动注入） |
| `ref` 点了没反应 | ref 过期了，重新 `snapshot` |
| 网络记录查不到 | 扩展弹窗「网络记录」开关要开着（默认开），改完开关要**刷新页面**；上报有几百毫秒延迟；也可能是跨域 iframe |
| 多标签页 / 多台机器混淆 | `tabs` 里的 `tabId`；`?client=<名>` 指定执行机器 |
