#!/usr/bin/env python3
"""webwright-lite 命令行（主用版本，只依赖 Python 标准库）。

先给 token（三选一）：
    export WL_TOKEN=xxxx
    echo xxxx > ~/.webwright-lite-token
    python3 wl.py --token xxxx status

后端地址默认 http://127.0.0.1:50050，可用 --base 或 export WL_BASE 覆盖。

常用：
    python3 wl.py status                    # 扩展在线没有
    python3 wl.py tabs                      # 标签页列表（拿 tabId）
    python3 wl.py text --selector .detail   # 读区块文本；--format html 拿 innerHTML
    python3 wl.py snapshot                  # 元素快照（拿 ref）
    python3 wl.py click --ref e12           # 或 --selector ".btn"
    python3 wl.py input --ref e5 --text hello --submit
    python3 wl.py wait --selector .detail --timeout 5000
    python3 wl.py scroll --times 3 --dy 800
    python3 wl.py js --code 'return document.title'
    python3 wl.py js --file /tmp/x.js
    python3 wl.py image --selector 'img.cover'
    python3 wl.py open https://example.com
    python3 wl.py close 12345
    python3 wl.py network --filter api/list --page 1 --pageSize 20
    python3 wl.py network --uuid <uuid>     # 单条详情（带请求/响应体）
    python3 wl.py network --pick 'id=id,title=data.title' --path data.items --filter api/list
    python3 wl.py ui                        # 打印网络记录页面地址
"""
import argparse
import json
import os
import sys
import urllib.error
import urllib.parse
import urllib.request

TOKEN_FILE = os.path.expanduser("~/.webwright-lite-token")


def load_token(arg):
    if arg:
        return arg
    if os.environ.get("WL_TOKEN"):
        return os.environ["WL_TOKEN"]
    if os.path.exists(TOKEN_FILE):
        with open(TOKEN_FILE, encoding="utf-8") as f:
            return f.readline().strip()
    return ""


def call(base, token, method, path, body=None):
    """发一个请求，打印 JSON（美化），ok=false 时返回非 0 退出码"""
    data = json.dumps(body).encode("utf-8") if body is not None else None
    req = urllib.request.Request(base + path, data=data, method=method)
    if token:
        req.add_header("X-Auth-Token", token)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    try:
        with urllib.request.urlopen(req, timeout=120) as res:
            raw = res.read().decode("utf-8", "replace")
    except urllib.error.HTTPError as err:
        raw = err.read().decode("utf-8", "replace")
    except urllib.error.URLError as err:
        print("连不上 %s：%s（后端在跑吗？）" % (base, err.reason), file=sys.stderr)
        return 2
    try:
        out = json.loads(raw)
    except ValueError:
        print(raw)
        return 0
    print(json.dumps(out, ensure_ascii=False, indent=2))
    return 0 if out.get("ok") else 1


def main():
    p = argparse.ArgumentParser(
        prog="wl.py", description="webwright-lite 命令行", epilog=__doc__,
        formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--base", default=os.environ.get("WL_BASE", "http://127.0.0.1:50050"))
    p.add_argument("--token", default="", help="接口 token（或 export WL_TOKEN / ~/.webwright-lite-token）")
    sub = p.add_subparsers(dest="cmd")

    sub.add_parser("status")
    sub.add_parser("tabs")
    sb = sub.add_parser("bookmarks"); sb.add_argument("--query", default=""); sb.add_argument("--limit", type=int, default=100)

    st = sub.add_parser("text"); st.add_argument("--selector", default=""); st.add_argument("--format", default="text"); st.add_argument("--tabId", type=int, default=0)
    ss = sub.add_parser("snapshot"); ss.add_argument("--tabId", type=int, default=0)

    sc = sub.add_parser("click"); sc.add_argument("--ref", default=""); sc.add_argument("--selector", default=""); sc.add_argument("--tabId", type=int, default=0)
    si = sub.add_parser("input"); si.add_argument("--ref", required=True); si.add_argument("--text", default=""); si.add_argument("--submit", action="store_true"); si.add_argument("--tabId", type=int, default=0)
    sw = sub.add_parser("wait"); sw.add_argument("--selector", required=True); sw.add_argument("--timeout", type=int, default=3000); sw.add_argument("--tabId", type=int, default=0)
    sl = sub.add_parser("scroll"); sl.add_argument("--dy", type=int, default=0); sl.add_argument("--times", type=int, default=1); sl.add_argument("--intervalMs", type=int, default=400); sl.add_argument("--selector", default=""); sl.add_argument("--tabId", type=int, default=0)

    sj = sub.add_parser("js"); sj.add_argument("--code", default=""); sj.add_argument("--file", default=""); sj.add_argument("--timeoutMs", type=int, default=10000); sj.add_argument("--allFrames", action="store_true"); sj.add_argument("--tabId", type=int, default=0)

    sg = sub.add_parser("image"); sg.add_argument("--selector", default=""); sg.add_argument("--url", default=""); sg.add_argument("--maxBytes", type=int, default=0); sg.add_argument("--timeoutMs", type=int, default=0); sg.add_argument("--tabId", type=int, default=0)

    so = sub.add_parser("open"); so.add_argument("url")
    sx = sub.add_parser("close"); sx.add_argument("tabId", type=int)

    sn = sub.add_parser("network")
    sn.add_argument("--page", type=int, default=1)
    sn.add_argument("--pageSize", type=int, default=20)
    sn.add_argument("--filter", default="")
    sn.add_argument("--method", default="")
    sn.add_argument("--status", default="")
    sn.add_argument("--tabId", type=int, default=0)
    sn.add_argument("--client", default="")
    sn.add_argument("--since", default="")
    sn.add_argument("--from", dest="from_", default="")
    sn.add_argument("--to", default="")
    sn.add_argument("--uuid", default="")
    sn.add_argument("--withBody", default="")
    sn.add_argument("--path", default="", help="投影：从响应体哪一层切开（要配 --pick，走 POST）")
    sn.add_argument("--pick", default="", help="投影：'输出字段=路径,字段=路径'，如 'id=id,name=user.name'")
    sn.add_argument("--limit", type=int, default=0)

    sub.add_parser("ui")

    a = p.parse_args()
    token = load_token(a.token)
    base = a.base.rstrip("/")
    cmd = a.cmd or "help"

    if cmd == "status":
        return call(base, token, "GET", "/api/browser/status")
    if cmd == "tabs":
        return call(base, token, "GET", "/api/browser/tabs")
    if cmd == "bookmarks":
        q = {"limit": a.limit}
        if a.query:
            q["query"] = a.query
        return call(base, token, "GET", "/api/browser/bookmarks?" + urllib.parse.urlencode(q))
    if cmd == "text":
        return call(base, token, "POST", "/api/browser/text",
                    {"tabId": a.tabId, "selector": a.selector, "format": a.format})
    if cmd == "snapshot":
        return call(base, token, "POST", "/api/browser/snapshot", {"tabId": a.tabId})
    if cmd == "click":
        return call(base, token, "POST", "/api/browser/click",
                    {"tabId": a.tabId, "ref": a.ref, "selector": a.selector})
    if cmd == "input":
        return call(base, token, "POST", "/api/browser/input",
                    {"tabId": a.tabId, "ref": a.ref, "text": a.text, "submit": a.submit})
    if cmd == "wait":
        return call(base, token, "POST", "/api/browser/wait",
                    {"tabId": a.tabId, "selector": a.selector, "timeout": a.timeout})
    if cmd == "scroll":
        return call(base, token, "POST", "/api/browser/scroll",
                    {"tabId": a.tabId, "selector": a.selector, "dy": a.dy, "times": a.times, "intervalMs": a.intervalMs})
    if cmd == "js":
        code = a.code
        if a.file:
            with open(a.file, encoding="utf-8") as f:
                code = f.read()
        if not code.strip():
            print("js: 需要 --code 或 --file", file=sys.stderr)
            return 2
        return call(base, token, "POST", "/api/browser/js",
                    {"tabId": a.tabId, "code": code, "timeoutMs": a.timeoutMs, "allFrames": a.allFrames})
    if cmd == "image":
        body = {"tabId": a.tabId, "selector": a.selector, "url": a.url}
        if a.maxBytes:
            body["maxBytes"] = a.maxBytes
        if a.timeoutMs:
            body["timeoutMs"] = a.timeoutMs
        return call(base, token, "POST", "/api/browser/image", body)
    if cmd == "open":
        return call(base, token, "POST", "/api/browser/open", {"url": a.url})
    if cmd == "close":
        return call(base, token, "POST", "/api/browser/close", {"tabId": a.tabId})
    if cmd == "network":
        if a.pick:  # 投影模式：必须 POST + JSON body
            pick = {}
            for item in a.pick.split(","):
                if "=" not in item:
                    print("network --pick 格式要 '输出字段=路径'，用逗号分隔", file=sys.stderr)
                    return 2
                k, v = item.split("=", 1)
                pick[k.strip()] = v.strip()
            body = {"pick": pick}
            if a.path:
                body["path"] = a.path
            for k in ("filter", "method", "status", "client", "since", "from_", "to"):
                v = getattr(a, k)
                if v:
                    body["from" if k == "from_" else k] = v
            if a.tabId:
                body["tabId"] = a.tabId
            if a.limit:
                body["limit"] = a.limit
            return call(base, token, "POST", "/api/browser/network", body)
        q = {}
        if a.uuid:
            q["uuid"] = a.uuid
        else:
            q.update({"page": a.page, "pageSize": a.pageSize})
        for k in ("filter", "method", "status", "client", "since", "withBody"):
            v = getattr(a, k)
            if v:
                q[k] = v
        if a.from_:
            q["from"] = a.from_
        if a.to:
            q["to"] = a.to
        if a.tabId:
            q["tabId"] = a.tabId
        return call(base, token, "GET", "/api/browser/network?" + urllib.parse.urlencode(q))
    if cmd == "ui":
        print(base + "/ui")
        return 0

    p.print_help()
    return 0


if __name__ == "__main__":
    sys.exit(main())
