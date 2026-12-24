# webwright-lite —— 把你自己的 Chrome 变成一组 HTTP 接口

在你电脑上跑一个小后端（只监听 127.0.0.1），加一个 Chrome 扩展连上去。
之后你的脚本或 AI 发 HTTP 请求，就能：读当前页面、点按钮、填表单、滚动、执行页面 JS、取图片，
以及**抓页面发出的所有 XHR / fetch 请求**（请求头/体 + 响应头/体，落进本地 SQLite，随时查）。

好处是不用开 remote debugging、不用重新登录：用的就是你日常那个 Chrome，带所有登录态。

---

## 包里有什么

```
config.json                      配置文件：端口、数据库、登录账号
webwright-lite-darwin-arm64      苹果芯片 Mac（M1/M2/M3/M4）用
webwright-lite-darwin-amd64      Intel 芯片 Mac 用
start.command                      双击启动（等价于下面第 1 步，会自动挑对架构）
extension/                       Chrome 扩展（既是装的那个，也是它的源码）
skill/webwright-browser-ops/     给 AI 助手用的操作手册 + **全部文档**（文档只在这儿，没有第二份）
    SKILL.md                     操作手册：流程 / ref / 边界 / 排障
    scripts/wl.py                现成命令（python3 标准库）
    references/api/              接口文档：参数表 / 默认值 / 返回结构 / 报错 + 5 篇典型流程
    references/how-it-works.md   原理：指令通道、三档注入、网络 hook 链路、数据库表、已知限制
    references/devel.md          改代码 / 重新编译 / 加一个指令要改哪四处 / 调试
server/                          Go 后端源码（含 go.mod / go.sum）
scripts/build.sh                 一键重编译 + 重新打包
README.md                        本文件
```

**源码都带着**：`server/`（Go）+ `extension/`（JS）+ `scripts/build.sh`，装个 Go 就能自己改、自己编：

```bash
bash scripts/build.sh     # 编出三个平台二进制并重打这个 zip
```

不确定自己是哪种芯片：终端里敲 `uname -m`，出 `arm64` 用 arm64，`x86_64` 用 amd64。

---

## 三步装好（macOS）

### 0. 解压，并去掉系统隔离标记（不做 mac 会拦）

在「终端」里：

```bash
cd ~/Downloads/webwright-lite-macos      # 换成你实际解压出来的目录
xattr -dr com.apple.quarantine .
chmod +x webwright-lite-darwin-arm64 start.command
```

### 1. 启动后端

```bash
./webwright-lite-darwin-arm64 -config config.json
```

看到这行就是好了（**这个终端窗口别关**，关了服务就停）：

```
webwright-lite 已启动：http://127.0.0.1:50050 （db=data/webwright.db，鉴权=true）
```

自检（另开一个终端）：

```bash
curl http://127.0.0.1:50050/healthz        # 期望输出：ok
```

### 2. 装 Chrome 扩展

1. Chrome 地址栏输入 `chrome://extensions/`
2. 右上角打开「**开发者模式**」
3. 点「**加载已解压的扩展程序**」，选包里的 `extension` 目录
4. 点工具栏上的扩展图标（名字叫「浏览器工具」），填三格，每格填完点旁边的「保存」：

   | 格子 | 填什么 |
   |---|---|
   | 服务地址 | `http://127.0.0.1:50050` |
   | 接口 token | 见下（一长串） |
   | 客户端名 | 留空（默认 `local`） |

5. 弹窗里「本机服务」显示**已连接**、「当前页面 已注入 v0.1.0」就齐了
   （装扩展之前就开着的标签页点「刷新」一下才会注入）

**接口 token**（复制这一整行，不要带空格）：

```
f669adb06ee99ff81ec242369d747abd1ee427b7345df5ec99de63cc3da38a73
```

### 3. 试一下

```bash
T=f669adb06ee99ff81ec242369d747abd1ee427b7345df5ec99de63cc3da38a73

curl -s -H "X-Auth-Token: $T" http://127.0.0.1:50050/api/browser/status
# {"clients":["local"],"connected":true,"ok":true}

curl -s -H "X-Auth-Token: $T" -H 'Content-Type: application/json' \
     -X POST http://127.0.0.1:50050/api/browser/snapshot -d '{}' | head -c 500
```

---

## 看抓到的请求：Web UI

浏览器打开 **http://127.0.0.1:50050/ui** —— 一个只读页面（内嵌在二进制里，不用另装东西）。

- 第一次用让填 **token**（就是上面那串），存在你本机浏览器的 localStorage 里
- 列表：时间 / 方法 / 状态码 / 耗时 / 请求与响应大小 / URL，点一行看详情
- 筛选：URL 关键字、客户端、tabId、方法、状态码、时间范围（起止），可调每页条数
- 详情：请求头/请求体、响应头/响应体（JSON 会自动格式化），可复制响应体
- 右上角实时显示扩展在不在线（每 5 秒查一次 `/api/browser/status`）
- 可以删单条、清空全部（都有确认）

页面自己不带任何数据，接口调用都带 `X-Auth-Token`；不想用页面的话，下面的 curl 等价。

## 接口速查

> 每个接口的**完整参数表、默认值 / 取值范围、返回结构、报错**在 [`references/api/`](skill/webwright-browser-ops/references/api/README.md)（一个接口一页，
> 包里带着，另有 5 篇典型流程）。下面这张表只是概览 —— 写代码前翻对应的那页。

所有接口带请求头 `X-Auth-Token: <token>`（或 `Authorization: Bearer <token>`）。
统一返回 `{"ok":true,"data":...,"error":""}`。
`tabId` 不传 = 当前活动标签页。

| 方法 | 路径 | 干什么 |
|---|---|---|
| GET | `/api/browser/status` | 扩展连上没有：`{"connected":true,"clients":["local"]}` |
| GET | `/api/browser/tabs` | 列出所有标签页（tabId / url / title / active） |
| GET | `/api/browser/bookmarks?query=&limit=` | 查书签 |
| POST | `/api/browser/open` | 开一个新标签页 `{"url":"https://..."}`，返回 tabId |
| POST | `/api/browser/close` | 关标签页 `{"tabId":123}` |
| POST | `/api/browser/snapshot` | 页面元素快照，每个元素带 `ref`（点击/输入要靠它） |
| GET | `/api/browser/text?tabId=&selector=&format=` | 读文本（`format=html` 拿 innerHTML） |
| POST | `/api/browser/click` | `{"ref":"e23"}` 或 `{"selector":"..."}` |
| POST | `/api/browser/input` | `{"ref":"e5","text":"hello","submit":false}` |
| POST | `/api/browser/wait` | 等元素出现 `{"selector":"...","timeout":5000}` |
| POST | `/api/browser/scroll` | 滚动（触发懒加载/分页）`{"dy":800,"times":3}` |
| POST | `/api/browser/js` | 在页面主世界执行 JS（可 `await`、可 `return`）`{"code":"return document.title"}` |
| POST | `/api/browser/image` | 取页面图片，回 base64（不落盘）`{"selector":"img.cover"}` |
| GET | `/api/browser/network` | **查抓到的请求**（见下） |

**容易猜错的参数默认值**（完整参数表见 `skill/.../references/api/`）：

| 接口 | 参数 | 默认 / 范围 |
|---|---|---|
| `js` | `timeoutMs` / `allFrames` | 默认 10000，100~900000（服务端再多等 5s）/ 默认 false |
| `scroll` | `times` / `dy` / `intervalMs` | 1~20 默认 1 / 省略=视口 90% / 0~5000 默认 400 |
| `image` | `maxBytes` / `timeoutMs` | 默认 5MB、上限 8MB / 1000~60000 默认 15000；`url` 与 `selector` 二选一，`url` 优先 |
| `wait` | `timeout` | 默认 3000 |
| `bookmarks` | `limit` | 默认 100，上限 1000 |
| `network` | `pageSize` | 默认 50，上限 200 |
| `snapshot` | — | 返回 `data.url/title/text/elements[]`，元素字段 `ref/tag/type/text/href/disabled` |

## 抓页面请求怎么用

扩展会在所有 http/https 页面注入 hook，页面里的每个 `fetch` / XHR 都会在完成后异步上报（几百毫秒延迟），
落进本地 SQLite 的 `browser_network_records` 表。查询：

```bash
# 最近 20 条（分页列表：只用 page/pageSize，不会去问扩展）
curl -s -H "X-Auth-Token: $T" \
  'http://127.0.0.1:50050/api/browser/network?page=1&pageSize=20'

# 按 URL 关键字过滤
curl -s -H "X-Auth-Token: $T" \
  'http://127.0.0.1:50050/api/browser/network?page=1&pageSize=20&filter=api/list'

# 只看某次操作之后发的请求（先取当前毫秒时间戳）
curl -s -H "X-Auth-Token: $T" \
  "http://127.0.0.1:50050/api/browser/network?page=1&since=$(($(date +%s)*1000))"

# 只取响应体里几个字段（投影模式：pick 必须放 JSON 请求体，POST）
curl -s -H "X-Auth-Token: $T" -H 'Content-Type: application/json' \
  -X POST http://127.0.0.1:50050/api/browser/network \
  -d '{"filter":"api/list","path":"data.items","pick":{"id":"id","name":"user.name"}}'
```

常用参数：`filter`（URL 子串）、`method`、`status`、`client`、`pageId`、`since`/`from`/`to`（毫秒）、
`uuid`（单条详情）、`withBody=1`（带请求体/响应体）。
投影模式：`path`（从响应体哪一层切开）+ `pick`（输出字段 → 路径表达式），**两个都要放 JSON 请求体里用 POST**，
只给 `path` 不起作用（会退回普通列表）。细节见 `skill/webwright-browser-ops/references/api/browser/network.md`。

⚠️ 一个坑：**不带 `tabId` 又不带 `page`/`uuid`/`pick` 时**，服务端会去问扩展「当前活动标签页是哪个」——
扩展没连就会返回 503 `extension_offline`。查库时带上 `page=1`、`uuid=...` 或投影的 `pick` 就绕开了。

用 js 接口读页面自带的 SSR 状态（比抓接口更稳）：

```bash
curl -s -H "X-Auth-Token: $T" -H 'Content-Type: application/json' \
  -X POST http://127.0.0.1:50050/api/browser/js \
  -d '{"code":"return JSON.stringify(window.__INITIAL_STATE__).slice(0,2000)"}'
```

典型流程：`open` 打开页面 → 等 1~1.5s → `snapshot` 拿 ref → `click` / `input` → `text` 或 `network` 取结果。

---

## 给 AI 助手用（skill）

`skill/webwright-browser-ops/` 是一份**自带文档和脚本**的 skill：

```
SKILL.md              操作手册：什么时候走这套接口、先调什么后调什么、ref 怎么用、边界、排障
scripts/wl.py         现成命令（python3 标准库）：status / text / snapshot / click / input / js / network …
references/api/       接口文档全量带在路上（一个接口一页 + 5 篇流程），复制 skill 目录也不会断
references/how-it-works.md  原理/数据库/限制     references/devel.md  改代码/重编译
```

用法（任选一条）：

- **Claude Code**：`cp -r skill/webwright-browser-ops ~/.claude/skills/`
- **其它 agent**：把 `SKILL.md` 的内容贴进它的系统提示，或项目里的 `AGENTS.md` / `CLAUDE.md`
- **最省事**：直接把 `SKILL.md` 丢进对话框，说一句「照这个来」

里面已经带好了端口（50050）和 token，跟 `config.json` 对上。

## 安全提醒

- 后端只监听 `127.0.0.1`（`config.json` 的 `addr`）—— **别改成 `0.0.0.0`**，那等于把「操作你浏览器」的开关开到局域网。
- 这个接口带着你浏览器里所有登录态，**token 就是钥匙**，别外传、别贴到公开的地方。
- 不用时把运行后端的终端窗口 Ctrl+C 停掉。
- 上面那个 token 是跟着 `config.json` 里的 `authPassword` 算出来的（HMAC-SHA256）。想换密码改 `config.json`，
  然后这样拿新 token：
  ```bash
  curl -s -X POST http://127.0.0.1:50050/api/auth/login \
    -H 'Content-Type: application/json' \
    -d '{"username":"friend","password":"你的新密码"}'
  # 返回里的 data.token 就是，填回扩展弹窗
  ```

## 常见问题

| 现象 | 原因 / 处理 |
|---|---|
| 503 `extension_offline` | 扩展没连上。看弹窗「本机服务 / 当前页面」两行；服务地址填对没；后端窗口还活着吗 |
| 504 `command timeout` | 页面卡住或没响应（比如选择器对不上） |
| 401 | token 没带或填错（扩展弹窗里那格、curl 的 `X-Auth-Token`） |
| 弹窗「当前页面 未注入，刷新页面」 | 刷新该标签页；扩展装好之前开的页面不会自动注入 |
| `ref` 点了没反应 | `ref` 只在**本次快照**内有效，再次 snapshot 后旧 ref 全失效；页面重渲染后要重新 snapshot |
| 点击/输入没生效 | 页面若校验 `event.isTrusted`（滑块、验证码）会失败——这是 Chrome 扩展的天然限制 |
| 网络记录查不到 | 开关在扩展弹窗里（「网络记录」默认开）；开关改动要**刷新页面**才生效；上报有几百毫秒延迟 |
| 双击二进制说「无法打开，因为来自身份不明的开发者」 | 没执行第 0 步。`xattr -dr com.apple.quarantine .`，或右键 → 打开 |
| 端口 50050 被占 | 改 `config.json` 的 `addr`（比如 `127.0.0.1:50060`），扩展弹窗里的服务地址同步改 |

## 想改配置

`config.json`：

```json
{
  "addr": "127.0.0.1:50050",
  "dbPath": "data/webwright.db",
  "authUser": "friend",
  "authPassword": "wl-**********"
}
```

命令行参数会覆盖配置文件：`./webwright-lite-darwin-arm64 -config config.json -addr 127.0.0.1:50060`。
数据（SQLite）存在 `dbPath`，删掉那个文件 = 清空所有抓到的请求记录。

## 它没有带什么

从原项目（webwright）里把站点相关的东西全剪了：BOSS 直聘采集适配器、抖音/小红书/TikTok/91 视频下载、
媒体库、岗位库、订阅任务，以及那套 React 管理后台（岗位/黑名单/作品页都没有了）。
这里只有：**浏览器操作 + 网络请求抓取**，跟站点无关，任何网站都能用；
另加一个内嵌的只读页面 `/ui`（就是原管理后台「网络记录」那一页的能力）。
