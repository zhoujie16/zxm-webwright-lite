/**
 * 与服务端通信的配置
 * 服务地址支持两种填法：完整 URL（https://webwright.abczzz.cn）或只填端口（旧配置，按 127.0.0.1 处理）
 * 不设默认值：必须在扩展弹窗里填写，未填写时指令通道不建立连接
 */
export const SERVER_URL_KEY = 'zxm_server_url';
// 旧版只存端口，读取时作为没有新配置的兜底
export const SERVER_PORT_KEY = 'zxm_server_port';
// 接口 token：与登录密码派生，密码不变就一直有效
export const SERVER_TOKEN_KEY = 'zxm_server_token';
// 客户端名：多台设备共用一个后端时区分指令通道，本机默认 local
export const CLIENT_KEY = 'zxm_client_name';
export const DEFAULT_CLIENT = 'local';
export const PING_INTERVAL = 5000;
export const RECONNECT_DELAY = 3000;
export const KEEPALIVE_ALARM = 'zxm-agent-keepalive';

/** 客户端名只允许字母、数字、下划线、短横，最长 32；统一转小写，非法一律回落到 local */
export function normalizeClientName(raw) {
  const text = String(raw == null ? '' : raw).trim().toLowerCase();
  if (!/^[A-Za-z0-9_-]{1,32}$/.test(text)) return DEFAULT_CLIENT;
  return text;
}

/** 读取客户端名，没配置时返回 local */
export function readClientName() {
  return new Promise((resolve) => {
    chrome.storage.local.get({ [CLIENT_KEY]: '' }, (res) => {
      resolve(normalizeClientName(res[CLIENT_KEY]));
    });
  });
}

/**
 * 规范化服务地址：
 * - 纯数字按端口处理，补成 http://127.0.0.1:<端口>（兼容旧配置）
 * - 完整地址只保留协议 + host + 端口，忽略路径，避免拼出奇怪地址
 * 非法（协议不对、格式不对、端口超范围）返回空串。
 */
export function normalizeServerURL(raw) {
  const text = String(raw == null ? '' : raw).trim();
  if (!text) return '';
  if (/^\d+$/.test(text)) {
    const port = Number(text);
    if (!Number.isInteger(port) || port < 1 || port > 65535) return '';
    return `http://127.0.0.1:${port}`;
  }
  let parsed;
  try {
    parsed = new URL(text);
  } catch (err) {
    return '';
  }
  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return '';
  return `${parsed.protocol}//${parsed.host}`;
}

/** 读取服务地址：新配置优先，没有则回落到旧版端口；都读不到返回空串 */
export function readServerURL() {
  return new Promise((resolve) => {
    chrome.storage.local.get({ [SERVER_URL_KEY]: '', [SERVER_PORT_KEY]: '' }, (res) => {
      const stored = res[SERVER_URL_KEY] || res[SERVER_PORT_KEY] || '';
      resolve(normalizeServerURL(stored));
    });
  });
}

/** 读取已配置的接口 token；没配置返回空串（服务端未开鉴权时可以留空） */
export function readServerToken() {
  return new Promise((resolve) => {
    chrome.storage.local.get({ [SERVER_TOKEN_KEY]: '' }, (res) => {
      resolve(String(res[SERVER_TOKEN_KEY] || '').trim());
    });
  });
}

/** 指令通道地址：https 走 wss；WebSocket 加不了自定义头，token 只能走查询参数；
 *  server 参数把当前配置的服务地址上报给后端，供 TikTok 文件回传等场景复用 */
export function serverWS(base, token, client) {
  const wsBase = base.replace(/^http:/, 'ws:').replace(/^https:/, 'wss:');
  const params = new URLSearchParams();
  const name = normalizeClientName(client);
  // local 是服务端默认值，不带进地址，保持本地连接的 URL 干净
  if (name !== DEFAULT_CLIENT) params.set('client', name);
  if (token) params.set('token', token);
  if (base) params.set('server', base);
  const query = params.toString();
  return query ? `${wsBase}/api/agent?${query}` : `${wsBase}/api/agent`;
}
