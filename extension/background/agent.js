/**
 * 指令通道：连接后端 WebSocket，接收指令、回传结果、断线重连
 * 后端端口来自 chrome.storage.local；未配置端口时不建立连接，也不重连
 */
import {
  PING_INTERVAL,
  RECONNECT_DELAY,
  KEEPALIVE_ALARM,
  SERVER_URL_KEY,
  SERVER_TOKEN_KEY,
  CLIENT_KEY,
  normalizeServerURL,
  readServerURL,
  readServerToken,
  readClientName,
  serverWS,
} from './config.js';
import { handleByType } from './actions.js';

let socket = null;
let pingTimer = null;
let reconnectTimer = null;
// 当前连接的服务地址，切地址时用来判断是否需要重连
let currentBase = '';

/** 建立连接；未配置服务地址、已连接或连接中则跳过 */
export async function connectAgent() {
  if (socket && (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING)) {
    return;
  }

  const base = await readServerURL();
  if (!base) {
    // 没配地址：明确不连，避免无意义的失败重连
    clearTimeout(reconnectTimer);
    reconnectTimer = null;
    return;
  }
  currentBase = base;
  // 服务端开了鉴权时 WebSocket 也要带 token（只能走查询参数）
  const token = await readServerToken();
  // 客户端名：多台设备共用一个后端时区分指令通道，本机默认 local
  const client = await readClientName();

  let next;
  try {
    next = new WebSocket(serverWS(base, token, client));
  } catch (err) {
    scheduleReconnect();
    return;
  }

  socket = next;

  next.onopen = () => {
    clearTimeout(reconnectTimer);
    reconnectTimer = null;
    startPing();
    console.info(`[ZXM bg] 指令通道已连接 ${base}（client=${client}）`);
  };

  next.onclose = () => {
    if (socket === next) socket = null;
    stopPing();
    scheduleReconnect();
  };

  next.onerror = () => {
    // 统一走 onclose 重连
    try {
      next.close();
    } catch (err) {
      // 忽略
    }
  };

  next.onmessage = (event) => {
    handleCommand(event.data);
  };
}

/** 断开当前连接（切端口时用），不再触发重连 */
function dropConnection() {
  clearTimeout(reconnectTimer);
  reconnectTimer = null;
  stopPing();
  if (socket) {
    const closing = socket;
    socket = null;
    try {
      closing.close();
    } catch (err) {
      // 忽略
    }
  }
}

function scheduleReconnect() {
  if (reconnectTimer) return;
  reconnectTimer = setTimeout(() => {
    reconnectTimer = null;
    connectAgent();
  }, RECONNECT_DELAY);
}

/** 保活：服务端 90s 收不到消息会判定掉线 */
function startPing() {
  stopPing();
  pingTimer = setInterval(() => {
    if (socket && socket.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({ type: 'ping' }));
    }
  }, PING_INTERVAL);
}

function stopPing() {
  if (pingTimer) {
    clearInterval(pingTimer);
    pingTimer = null;
  }
}

/** 扩展唤醒时保持后台存活 */
export function startKeepAlive() {
  chrome.alarms.create(KEEPALIVE_ALARM, { periodInMinutes: 0.5 });
  chrome.alarms.onAlarm.addListener((alarm) => {
    if (alarm.name === KEEPALIVE_ALARM) {
      connectAgent();
    }
  });
}

/**
 * 处理服务端下发的指令
 * 约定：指令格式 {id, type, payload}，回传 {type:"result", id, ok, data, error}
 * handleByType 的签名是 (type, payload)，两处任何一处改动都会让指令全部失效
 */
async function handleCommand(raw) {
  let message;
  try {
    message = JSON.parse(raw);
  } catch (err) {
    return;
  }
  if (!message || !message.type || message.type === 'pong') return;

  let result;
  try {
    result = await handleByType(message.type, message.payload || {});
  } catch (err) {
    result = { ok: false, error: String(err) };
  }

  send({
    type: 'result',
    id: message.id,
    ok: !!result.ok,
    data: result.data,
    error: result.error || '',
  });
}

/** 回传结果；连接断掉时静默丢弃 */
function send(payload) {
  if (socket && socket.readyState === WebSocket.OPEN) {
    socket.send(JSON.stringify(payload));
  }
}

/** 监听服务地址 / token / 客户端名变化：改了就断开按新配置重连 */
export function watchServerPort() {
  chrome.storage.onChanged.addListener((changes, area) => {
    if (area !== 'local') return;
    const urlChanged = Boolean(changes[SERVER_URL_KEY]);
    const tokenChanged = Boolean(changes[SERVER_TOKEN_KEY]);
    const clientChanged = Boolean(changes[CLIENT_KEY]);
    if (!urlChanged && !tokenChanged && !clientChanged) return;
    if (urlChanged) {
      const next = normalizeServerURL(changes[SERVER_URL_KEY].newValue);
      // 地址实际没变、又只动了地址这一项，就不必重连
      if (next === currentBase && !tokenChanged && !clientChanged) return;
    }
    dropConnection();
    currentBase = '';
    connectAgent();
  });
}
