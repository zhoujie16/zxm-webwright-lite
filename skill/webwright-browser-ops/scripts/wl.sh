#!/bin/bash
# webwright-lite 命令包装：把常用接口包成一条命令，不用现拼 curl。
# 依赖：curl（macOS 自带）。有 python3 时会把响应 JSON 格式化输出。
#
# token 三种给法（任选）：
#   export WL_TOKEN=xxxx
#   echo xxxx > ~/.webwright-lite-token
#   ./wl.sh --token xxxx status
# 后端地址默认 http://127.0.0.1:50050，可用 --base 或 export WL_BASE 覆盖。
#
# 常用：
#   wl.sh status                       # 扩展在线没有
#   wl.sh tabs                         # 标签页列表（拿 tabId）
#   wl.sh text --selector .detail      # 读区块文本；--format html 拿 innerHTML
#   wl.sh snapshot                     # 元素快照（拿 ref）
#   wl.sh click --ref e12              # 按 ref 点；或 --selector ".btn"
#   wl.sh input --ref e5 --text hello --submit
#   wl.sh wait --selector .detail --timeout 5000
#   wl.sh scroll --times 3 --dy 800
#   wl.sh js --code 'return document.title'
#   wl.sh js --file /tmp/x.js
#   wl.sh image --selector 'img.cover'
#   wl.sh open https://example.com
#   wl.sh close 12345
#   wl.sh network --filter api/list --page 1 --pageSize 20
#   wl.sh network --uuid <uuid>        # 单条详情（带请求/响应体）
#   wl.sh ui                           # 打印页面地址（浏览器看网络记录）

set -u
BASE="${WL_BASE:-http://127.0.0.1:50050}"
TOKEN="${WL_TOKEN:-}"
if [ -z "$TOKEN" ] && [ -f "$HOME/.webwright-lite-token" ]; then
  TOKEN=$(head -1 "$HOME/.webwright-lite-token")
fi

while [ $# -gt 0 ]; do
  case "$1" in
    --base)  BASE="$2"; shift 2 ;;
    --token) TOKEN="$2"; shift 2 ;;
    *) break ;;
  esac
done

# ---- 小工具 ----
jstr() { # 字符串 -> JSON 字符串字面量
  local s=$1
  s=${s//\\/\\\\}
  s=${s//\"/\\\"}
  s=${s//$'\n'/\\n}
  s=${s//$'\t'/\\t}
  printf '"%s"' "$s"
}

fmt() { # 能从 stdin 解析成 JSON 就美化，否则原样输出
  local body
  body=$(cat)
  if command -v python3 >/dev/null 2>&1; then
    if printf '%s' "$body" | python3 -c 'import json,sys;print(json.dumps(json.load(sys.stdin),ensure_ascii=False,indent=2))' 2>/dev/null; then
      return 0
    fi
  fi
  printf '%s\n' "$body"
}

call() { # call METHOD PATH [JSON_BODY]
  local method=$1 path=$2 body=${3:-}
  local args=(-sS -X "$method" -H "X-Auth-Token: $TOKEN")
  [ -n "$body" ] && args+=(-H 'Content-Type: application/json' -d "$body")
  local out
  out=$(curl "${args[@]}" "$BASE$path")
  local rc=$?
  if [ $rc -ne 0 ]; then
    printf 'curl failed (exit %s)。后端在跑吗？%s\n' "$rc" "$BASE" >&2
    return $rc
  fi
  printf '%s' "$out" | fmt
  case "$out" in
    *'"ok":false'*|*'"ok": false'*) return 1 ;;
  esac
  return 0
}

need() { # need 变量名 值 提示
  if [ -z "$2" ]; then printf '缺少参数：%s\n' "$3" >&2; exit 2; fi
}

cmd="${1:-help}"
[ $# -gt 0 ] && shift

case "$cmd" in
  status)  call GET /api/browser/status ;;
  tabs)    call GET /api/browser/tabs ;;
  bookmarks)
    q="?limit=100"
    while [ $# -gt 0 ]; do
      case "$1" in
        --query) q="$q&query=$2"; shift 2 ;;
        --limit) q="?limit=$2"; shift 2 ;;
        *) shift ;;
      esac
    done
    call GET "/api/browser/bookmarks$q" ;;
  text)
    tab=0; sel=""; f="text"
    while [ $# -gt 0 ]; do
      case "$1" in
        --tabId) tab=$2; shift 2 ;;
        --selector) sel=$2; shift 2 ;;
        --format) f=$2; shift 2 ;;
        *) shift ;;
      esac
    done
    call POST /api/browser/text "{\"tabId\":$tab,\"selector\":$(jstr "$sel"),\"format\":$(jstr "$f")}" ;;
  snapshot)
    tab=0
    while [ $# -gt 0 ]; do case "$1" in --tabId) tab=$2; shift 2 ;; *) shift ;; esac; done
    call POST /api/browser/snapshot "{\"tabId\":$tab}" ;;
  click)
    tab=0; ref=""; sel=""
    while [ $# -gt 0 ]; do
      case "$1" in
        --tabId) tab=$2; shift 2 ;;
        --ref) ref=$2; shift 2 ;;
        --selector) sel=$2; shift 2 ;;
        *) shift ;;
      esac
    done
    call POST /api/browser/click "{\"tabId\":$tab,\"ref\":$(jstr "$ref"),\"selector\":$(jstr "$sel")}" ;;
  input)
    tab=0; ref=""; txt=""; submit=false
    while [ $# -gt 0 ]; do
      case "$1" in
        --tabId) tab=$2; shift 2 ;;
        --ref) ref=$2; shift 2 ;;
        --text) txt=$2; shift 2 ;;
        --submit) submit=true; shift ;;
        *) shift ;;
      esac
    done
    need ref "$ref" "--ref e12"
    call POST /api/browser/input "{\"tabId\":$tab,\"ref\":$(jstr "$ref"),\"text\":$(jstr "$txt"),\"submit\":$submit}" ;;
  wait)
    tab=0; sel=""; to=3000
    while [ $# -gt 0 ]; do
      case "$1" in
        --tabId) tab=$2; shift 2 ;;
        --selector) sel=$2; shift 2 ;;
        --timeout) to=$2; shift 2 ;;
        *) shift ;;
      esac
    done
    need selector "$sel" "--selector .xxx"
    call POST /api/browser/wait "{\"tabId\":$tab,\"selector\":$(jstr "$sel"),\"timeout\":$to}" ;;
  scroll)
    tab=0; dy=0; times=1; iv=400; sel=""
    while [ $# -gt 0 ]; do
      case "$1" in
        --tabId) tab=$2; shift 2 ;;
        --dy) dy=$2; shift 2 ;;
        --times) times=$2; shift 2 ;;
        --intervalMs) iv=$2; shift 2 ;;
        --selector) sel=$2; shift 2 ;;
        *) shift ;;
      esac
    done
    call POST /api/browser/scroll "{\"tabId\":$tab,\"selector\":$(jstr "$sel"),\"dy\":$dy,\"times\":$times,\"intervalMs\":$iv}" ;;
  js)
    tab=0; code=""; file=""; tmo=10000; frames=false
    while [ $# -gt 0 ]; do
      case "$1" in
        --tabId) tab=$2; shift 2 ;;
        --code) code=$2; shift 2 ;;
        --file) file=$2; shift 2 ;;
        --timeoutMs) tmo=$2; shift 2 ;;
        --allFrames) frames=true; shift ;;
        *) shift ;;
      esac
    done
    if [ -n "$file" ] && [ -f "$file" ]; then code=$(cat "$file"); fi
    need code "$code" "--code 'return ...' 或 --file xxx.js"
    call POST /api/browser/js "{\"tabId\":$tab,\"code\":$(jstr "$code"),\"timeoutMs\":$tmo,\"allFrames\":$frames}" ;;
  image)
    tab=0; sel=""; url=""; maxb=0; tmo=0
    while [ $# -gt 0 ]; do
      case "$1" in
        --tabId) tab=$2; shift 2 ;;
        --selector) sel=$2; shift 2 ;;
        --url) url=$2; shift 2 ;;
        --maxBytes) maxb=$2; shift 2 ;;
        --timeoutMs) tmo=$2; shift 2 ;;
        *) shift ;;
      esac
    done
    call POST /api/browser/image "{\"tabId\":$tab,\"selector\":$(jstr "$sel"),\"url\":$(jstr "$url"),\"maxBytes\":$maxb,\"timeoutMs\":$tmo}" ;;
  open)
    url="${1:-}"; need url "$url" "open <https://...>"
    call POST /api/browser/open "{\"url\":$(jstr "$url")}" ;;
  close)
    id="${1:-}"; need tabId "$id" "close <tabId>"
    call POST /api/browser/close "{\"tabId\":$id}" ;;
  network)
    page=1; size=20; uuid=""; extra=""
    while [ $# -gt 0 ]; do
      case "$1" in
        --page) page=$2; shift 2 ;;
        --pageSize) size=$2; shift 2 ;;
        --uuid) uuid=$2; shift 2 ;;
        --filter) extra="$extra&filter=$2"; shift 2 ;;
        --method) extra="$extra&method=$2"; shift 2 ;;
        --status) extra="$extra&status=$2"; shift 2 ;;
        --tabId) extra="$extra&tabId=$2"; shift 2 ;;
        --client) extra="$extra&client=$2"; shift 2 ;;
        --since) extra="$extra&since=$2"; shift 2 ;;
        --withBody) extra="$extra&withBody=$2"; shift 2 ;;
        *) shift ;;
      esac
    done
    if [ -n "$uuid" ]; then q="uuid=$uuid"; else q="page=$page&pageSize=$size$extra"; fi
    call GET "/api/browser/network?$q" ;;
  ui)
    printf '%s/ui\n' "$BASE" ;;
  help|-h|--help)
    sed -n '2,30p' "$0" | sed 's/^# \{0,1\}//' ;;
  *)
    printf '未知命令：%s（跑 wl.sh help 看用法）\n' "$cmd" >&2; exit 2 ;;
esac
