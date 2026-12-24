/**
 * 弹窗逻辑：展示状态 + Eruda 调试面板开关（唯一可操作项）
 * 本机服务：请求 /healthz 判断后端是否启动
 * 当前页面：向页面代理脚本发探活消息，确认脚本已注入
 * 调试面板 / 网络记录：开关状态存 chrome.storage.local，只保存设置，
 * 不改变当前页面，下次刷新页面才生效（调试面板默认关闭，网络记录默认开启）
 */
const SERVER_URL_KEY = 'zxm_server_url';
// 旧版只存端口，读不到新配置时兜底
const SERVER_PORT_KEY = 'zxm_server_port';
const SERVER_TOKEN_KEY = 'zxm_server_token';
const CLIENT_KEY = 'zxm_client_name';
const DEFAULT_CLIENT = 'local';
const WEB_PAGE = /^https?:\/\//i;
const ERUDA_KEY = 'zxm_eruda_enabled';
const NET_KEY = 'zxm_net_enabled';

const serviceEl = document.getElementById('service');
const pageEl = document.getElementById('page');
const metaEl = document.getElementById('meta');
const urlEl = document.getElementById('server-url');
const saveUrlEl = document.getElementById('save-url');
const clientEl = document.getElementById('client-name');
const saveClientEl = document.getElementById('save-client');
const tokenEl = document.getElementById('token');
const saveTokenEl = document.getElementById('save-token');
const erudaEl = document.getElementById('eruda');
const netEl = document.getElementById('net');

function setRow(el, text, tone) {
  el.textContent = text;
  el.className = tone ? `value ${tone}` : 'value';
}

/** 探活页面代理脚本：只有 http/https 页面才可能注入 */
function checkPage(tab) {
  const url = (tab && tab.url) || '';
  if (!WEB_PAGE.test(url)) {
    setRow(pageEl, '受限页面不注入', 'warn');
    return;
  }

  chrome.tabs.sendMessage(tab.id, { type: 'zxm-agent-ping' }, (res) => {
    if (chrome.runtime.lastError || !res || !res.ok) {
      // 装扩展之前打开的页面不会注入，需要刷新
      setRow(pageEl, '未注入，刷新页面', 'warn');
      return;
    }
    setRow(pageEl, `已注入 v${res.version}`, 'on');
    try {
      metaEl.textContent = new URL(url).host;
    } catch (err) {
      metaEl.textContent = url;
    }
  });
}

/**
 * 规范化服务地址：纯数字按端口补成 http://127.0.0.1:<端口>（兼容旧配置），
 * 完整地址只保留协议 + host + 端口。规则与 background/config.js 保持一致。
 */
function normalizeServerURL(raw) {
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

/** 读已配置的服务地址；新配置优先，没有则回落到旧版端口 */
function readURL() {
  return new Promise((resolve) => {
    chrome.storage.local.get({ [SERVER_URL_KEY]: '', [SERVER_PORT_KEY]: '' }, (res) => {
      resolve(normalizeServerURL(res[SERVER_URL_KEY] || res[SERVER_PORT_KEY] || ''));
    });
  });
}

/** 探活：未配置地址时直接提示，避免无意义请求 */
async function checkService() {
  const base = await readURL();
  if (!base) {
    setRow(serviceEl, '未配置服务地址', 'warn');
    return;
  }
  fetch(`${base}/healthz`)
    .then((res) => setRow(serviceEl, res.ok ? '已连接' : `异常 ${res.status}`, res.ok ? 'on' : 'warn'))
    .catch(() => setRow(serviceEl, `未启动（${base}）`, 'warn'));
}

/** 保存服务地址：支持 https 域名，保存后立即重连并重新探活 */
function bindServerURL() {
  readURL().then((url) => {
    urlEl.value = url;
  });

  const save = () => {
    const normalized = normalizeServerURL(urlEl.value);
    if (!normalized) {
      metaEl.textContent = '地址要填 http(s)://host[:端口]，例如 http://127.0.0.1:60050';
      return;
    }
    urlEl.value = normalized;
    chrome.storage.local.set({ [SERVER_URL_KEY]: normalized }, () => {
      metaEl.textContent = `已切到 ${normalized}，正在重连`;
      checkService();
    });
  };

  saveUrlEl.addEventListener('click', save);
  urlEl.addEventListener('keydown', (event) => {
    if (event.key === 'Enter') save();
  });
}

/** 客户端名只允许字母、数字、下划线、短横，最长 32；统一转小写，非法回落到 local */
function normalizeClientName(raw) {
  const text = String(raw == null ? '' : raw).trim().toLowerCase();
  if (!/^[A-Za-z0-9_-]{1,32}$/.test(text)) return DEFAULT_CLIENT;
  return text;
}

/** 读客户端名，没配置时显示 local */
function readClientName() {
  return new Promise((resolve) => {
    chrome.storage.local.get({ [CLIENT_KEY]: '' }, (res) => {
      resolve(normalizeClientName(res[CLIENT_KEY]));
    });
  });
}

/** 保存客户端名：多台设备共用一个后端时用来区分指令通道 */
function bindClientName() {
  readClientName().then((name) => {
    clientEl.value = name;
  });

  const save = () => {
    const typed = clientEl.value.trim();
    const name = normalizeClientName(typed);
    // 填了内容却被判非法（回落成 local）时提示，不静默改写
    if (typed && name === DEFAULT_CLIENT && typed.toLowerCase() !== DEFAULT_CLIENT) {
      metaEl.textContent = '客户端名只能用字母、数字、下划线、短横（最长 32 位）';
      return;
    }
    clientEl.value = name;
    chrome.storage.local.set({ [CLIENT_KEY]: name }, () => {
      metaEl.textContent = `客户端名已设为 ${name}，正在重连`;
    });
  };

  saveClientEl.addEventListener('click', save);
  clientEl.addEventListener('keydown', (event) => {
    if (event.key === 'Enter') save();
  });
}

/** 读已配置的接口 token；没配返回空串 */
function readToken() {
  return new Promise((resolve) => {
    chrome.storage.local.get({ [SERVER_TOKEN_KEY]: '' }, (res) => {
      resolve(String(res[SERVER_TOKEN_KEY] || '').trim());
    });
  });
}

/** 保存 token：保存后 background 监听变化会自动重连指令通道 */
function bindToken() {
  readToken().then((token) => {
    tokenEl.value = token;
  });

  const save = () => {
    const token = tokenEl.value.trim();
    chrome.storage.local.set({ [SERVER_TOKEN_KEY]: token }, () => {
      metaEl.textContent = token ? '已保存 token，正在重连' : '已清空 token，正在重连';
    });
  };

  saveTokenEl.addEventListener('click', save);
  tokenEl.addEventListener('keydown', (event) => {
    if (event.key === 'Enter') save();
  });
}

/** 回显开关：默认值需与 background 保持一致（调试面板默认关，网络记录默认开） */
function loadSwitch(el, key, defaultValue) {
  chrome.storage.local.get({ [key]: defaultValue }, (res) => {
    el.checked = Boolean(res[key]);
  });
}

/** 切换开关：只保存设置，不碰当前页面，下次刷新页面才生效 */
function bindSwitch(el, key, label) {
  el.addEventListener('change', () => {
    const enabled = el.checked;
    chrome.storage.local.set({ [key]: enabled }, () => {
      metaEl.textContent = `${label}${enabled ? '已开启' : '已关闭'}，刷新页面后生效`;
    });
  });
}

chrome.tabs.query({ active: true, currentWindow: true }, (tabs) => {
  checkPage(tabs && tabs[0]);
});
checkService();
loadSwitch(erudaEl, ERUDA_KEY, false);
loadSwitch(netEl, NET_KEY, true);
bindServerURL();
bindClientName();
bindToken();
bindSwitch(erudaEl, ERUDA_KEY, '调试面板');
bindSwitch(netEl, NET_KEY, '网络记录');
