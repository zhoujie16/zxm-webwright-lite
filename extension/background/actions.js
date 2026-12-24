/**
 * 标签页操作与指令分发
 * 标签页类指令在后台完成，页面级指令（滚动 / 执行 JS / 取图）见 page.js，
 * 其余页面操作转交给目标标签页的 content script
 * 网络记录已改为页面 hook 后经 bridge 上报落库，不再通过指令实时读取
 */
import { resolveTabId } from './tab.js';
import { scrollPage, runJs, saveImage } from './page.js';

const TAB_LOAD_TIMEOUT = 20000;
const TAB_RENDER_DELAY = 500;

export function listTabs() {
  return new Promise((resolve) => {
    chrome.tabs.query({}, (tabs) => {
      resolve({
        ok: true,
        data: (tabs || []).map((tab) => ({
          tabId: tab.id,
          url: tab.url || '',
          title: tab.title || '',
          active: !!tab.active,
          windowId: tab.windowId,
        })),
      });
    });
  });
}

/** 打开新标签页并切到前台，等加载完成并留出渲染时间，避免后续快照抓到空白页 */
export function openTab(payload) {
  const url = String(payload.url || '');
  if (!/^https?:\/\//.test(url)) return Promise.resolve({ ok: false, error: 'url required' });

  return new Promise((resolve) => {
    chrome.tabs.create({ url, active: true }, (tab) => {
      if (chrome.runtime.lastError || !tab) {
        resolve({ ok: false, error: chrome.runtime.lastError ? chrome.runtime.lastError.message : 'create failed' });
        return;
      }

      const tabId = tab.id;
      const deadline = Date.now() + TAB_LOAD_TIMEOUT;
      const timer = setInterval(() => {
        chrome.tabs.get(tabId, (info) => {
          if (chrome.runtime.lastError) {
            clearInterval(timer);
            resolve({ ok: false, error: chrome.runtime.lastError.message });
            return;
          }
          if (info.status !== 'complete' && Date.now() < deadline) return;

          clearInterval(timer);
          setTimeout(() => {
            // 渲染后重新取一次，拿最终标题
            chrome.tabs.get(tabId, (final) => {
              const data = final || info;
              resolve({ ok: true, data: { tabId, url: data.url || url, title: data.title || '' } });
            });
          }, TAB_RENDER_DELAY);
        });
      }, 300);
    });
  });
}

export function closeTab(payload) {
  const tabId = Number(payload.tabId);
  if (!tabId) return Promise.resolve({ ok: false, error: 'tabId required' });

  return new Promise((resolve) => {
    chrome.tabs.remove([tabId], () => {
      if (chrome.runtime.lastError) {
        resolve({ ok: false, error: chrome.runtime.lastError.message });
        return;
      }
      resolve({ ok: true, data: { tabId } });
    });
  });
}

/** 转发到页面执行，页面未注入脚本时返回明确错误 */
export function runInTab(type, payload) {
  return resolveTabId(payload.tabId).then((tabId) => {
    if (!tabId) return { ok: false, error: 'no active tab' };

    return new Promise((resolve) => {
      chrome.tabs.sendMessage(tabId, { type: 'zxm-agent', cmd: { type, payload } }, (res) => {
        if (chrome.runtime.lastError) {
          resolve({ ok: false, error: chrome.runtime.lastError.message });
          return;
        }
        resolve(res || { ok: false, error: 'no response from page' });
      });
    });
  });
}

export function switchTab(payload) {
  const tabId = Number(payload.tabId);
  if (!tabId) return Promise.resolve({ ok: false, error: 'tabId required' });

  return new Promise((resolve) => {
    chrome.tabs.update(tabId, { active: true }, (tab) => {
      if (chrome.runtime.lastError) {
        resolve({ ok: false, error: chrome.runtime.lastError.message });
        return;
      }
      if (tab && tab.windowId) chrome.windows.update(tab.windowId, { focused: true });
      resolve({ ok: true, data: { tabId } });
    });
  });
}

/** 展平书签树，按标题或 URL 关键字过滤；query 为空时返回全部 */
export function listBookmarks(payload) {
  const query = String(payload.query || '')
    .trim()
    .toLowerCase();
  const limit = Math.min(Math.max(Number(payload.limit) || 100, 1), 1000);

  return new Promise((resolve) => {
    chrome.bookmarks.getTree((tree) => {
      if (chrome.runtime.lastError) {
        resolve({ ok: false, error: chrome.runtime.lastError.message });
        return;
      }

      const items = [];
      const walk = (nodes, path) => {
        for (const node of nodes) {
          if (node.url) {
            const hit =
              !query ||
              (node.title || '').toLowerCase().includes(query) ||
              node.url.toLowerCase().includes(query);
            if (hit) {
              items.push({
                id: node.id,
                title: node.title || '',
                url: node.url,
                folder: path.join(' / '),
                dateAdded: node.dateAdded || 0,
              });
            }
            continue;
          }
          // 根节点 id 为 0，其名字不进路径
          const nextPath = node.id === '0' ? path : [...path, node.title || ''];
          if (node.children) walk(node.children, nextPath);
        }
      };
      walk(tree, []);

      resolve({ ok: true, data: { query: payload.query || '', total: items.length, items: items.slice(0, limit) } });
    });
  });
}

/** 指令分发：先处理后端自有动作，其余转交页面 */
export function handleByType(type, payload) {
  if (type === 'tabs') return listTabs();
  if (type === 'open') return openTab(payload);
  if (type === 'close') return closeTab(payload);
  if (type === 'switch') return switchTab(payload);
  if (type === 'bookmarks') return listBookmarks(payload);
  if (type === 'scroll') return scrollPage(payload);
  if (type === 'js') return runJs(payload);
  if (type === 'image') return saveImage(payload);
  return runInTab(type, payload);
}
