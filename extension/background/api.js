/**
 * 页面发起的 HTTP 转发：网络记录上报
 * content script 直接请求会受页面 CSP 限制，统一走这里
 */
import { readServerURL, readServerToken, readClientName } from './config.js';

// 网络记录上报失败后的重试：首次失败后等 10 秒重试，最多重试 3 次
const NET_UPLOAD_RETRY_DELAY_MS = 10000;
const NET_UPLOAD_MAX_RETRIES = 3;

/** 取当前配置的服务基地址；没配返回空串，调用方直接放弃本次请求 */
async function baseURL() {
  return readServerURL();
}

/** 鉴权头：服务端开了鉴权就必须带，没配 token 时不加（服务端没开鉴权） */
async function authHeaders() {
  const token = await readServerToken();
  return token ? { Authorization: `Bearer ${token}` } : {};
}

/** POST 请求参数：统一 JSON 请求头与序列化 */
function postOptions(body) {
  return {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  };
}

/**
 * 统一请求：成功时返回 { ok, status, body }，body 为解析后的 JSON
 * HTTP 成功但响应体不是 JSON 时 body 为 null，ok 仍按 HTTP 状态，
 * 缺省字段由调用方各自决定，避免把不同接口的返回结构抹平。
 * 鉴权头在这里统一合并，GET / POST 都会带上。
 */
async function requestJSON(url, options = {}) {
  const headers = { ...(options.headers || {}), ...(await authHeaders()) };
  const res = await fetch(url, { ...options, headers });
  let body = null;
  try {
    body = await res.json();
  } catch (err) {
    body = null;
  }
  return { ok: res.ok, status: res.status, body };
}

/** 等待指定毫秒，重试间隔用 */
function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

/** 把 localhost 换成 127.0.0.1 再比，避免服务地址写法不同导致漏判 */
function normalizeHost(text) {
  return String(text || '').replace(/\/\/localhost(?=[:/]|$)/, '//127.0.0.1');
}

/** 请求是不是打给我们自己后端的（/ui 页面自己的轮询与查询）——这种不入库，否则记录表被自己刷爆 */
function isOwnBackendRequest(record, base) {
  const b = normalizeHost(base);
  return normalizeHost(record.url).startsWith(b) || normalizeHost(record.pageUrl).startsWith(b);
}

/**
 * 上报单条网络记录到后端落库
 * 补上 tabId 与 client 后 POST，失败等 10 秒重试，最多 3 次；整条链路不阻塞消息发送方
 */
async function uploadNetworkRecord(record, sender) {
  const base = await baseURL();
  if (!base) return;
  // 看 /ui 页面时的请求（/api/browser/status 每 5 秒一次）不记，免得把自己刷进记录表
  if (isOwnBackendRequest(record, base)) return;
  const client = await readClientName();
  const payload = {
    ...record,
    seq: Number(record.seq != null ? record.seq : record.id) || 0,
    tabId: sender && sender.tab && sender.tab.id ? sender.tab.id : 0,
    client,
  };
  const url = `${base}/api/browser/network/records`;
  for (let attempt = 0; attempt <= NET_UPLOAD_MAX_RETRIES; attempt += 1) {
    if (attempt > 0) await sleep(NET_UPLOAD_RETRY_DELAY_MS);
    try {
      const { ok } = await requestJSON(url, postOptions(payload));
      if (ok) return;
    } catch (err) {
      // 网络异常同样算一次失败，继续下一轮重试
    }
  }
}

export function registerMessageHandlers() {
  chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
    if (!message) return undefined;

    switch (message.type) {
      case 'zxm-net-record':
        uploadNetworkRecord(message.record || {}, sender);
        return undefined;
      default:
        return undefined;
    }
  });
}
