/**
 * 网络记录开关：控制 hook 与桥接脚本是否注入页面
 * hook 必须用 chrome.scripting 动态注册才能在运行时撤销（manifest 里的静态条目撤不掉）
 * 注册两条：hook.js 在主世界记请求，bridge.js 在隔离世界把记录转给 background 上报后端
 * 注册只影响之后加载的页面：切换开关不改变当前页面，刷新页面后生效
 */
const NET_HOOK_ID = 'zxm-net-hook';
const NET_BRIDGE_ID = 'zxm-net-bridge';
const NET_SCRIPT_IDS = [NET_HOOK_ID, NET_BRIDGE_ID];
const NET_ENABLED_KEY = 'zxm_net_enabled';

/** 读开关状态，未设置过时返回 true（默认开） */
function isNetEnabled() {
  return new Promise((resolve) => {
    chrome.storage.local.get({ [NET_ENABLED_KEY]: true }, (res) => {
      resolve(res[NET_ENABLED_KEY] !== false);
    });
  });
}

/** 当前是否已注册全部注入脚本 */
function isHookRegistered() {
  return chrome.scripting
    .getRegisteredContentScripts({ ids: NET_SCRIPT_IDS })
    .then((list) => {
      const ids = new Set((list || []).map((item) => item.id));
      return NET_SCRIPT_IDS.every((id) => ids.has(id));
    })
    .catch(() => false);
}

/** 按开关状态注册或撤销注入；状态已一致时不做任何动作 */
export function syncNetHook() {
  return Promise.all([isNetEnabled(), isHookRegistered()])
    .then(([enabled, registered]) => {
      if (enabled && !registered) {
        // 先清掉可能只注册了一半的残留，避免 id 冲突
        return chrome.scripting
          .unregisterContentScripts({ ids: NET_SCRIPT_IDS })
          .catch(() => undefined)
          .then(() =>
            chrome.scripting.registerContentScripts([
              {
                id: NET_HOOK_ID,
                matches: ['http://*/*', 'https://*/*'],
                js: ['content/net/hook.js'],
                runAt: 'document_start',
                world: 'MAIN',
                allFrames: false,
                // 不落盘：每次 Service Worker 启动都按存储状态重新同步，避免注册表与开关状态打架
                persistAcrossSessions: false,
              },
              {
                id: NET_BRIDGE_ID,
                matches: ['http://*/*', 'https://*/*'],
                js: ['content/net/bridge.js'],
                runAt: 'document_start',
                world: 'ISOLATED',
                allFrames: false,
                persistAcrossSessions: false,
              },
            ])
          );
      }
      if (!enabled && registered) {
        return chrome.scripting.unregisterContentScripts({ ids: NET_SCRIPT_IDS });
      }
      return undefined;
    })
    .catch((err) => {
      // 扩展更新导致 id 冲突等情况，记录后不阻塞其它启动流程
      console.warn('[ZXM bg] 同步网络记录开关失败', err && err.message);
    });
}

/** 监听开关变化：popup 只写存储，注册表由这里跟着改 */
export function watchNetSwitch() {
  chrome.storage.onChanged.addListener((changes, area) => {
    if (area !== 'local' || !changes[NET_ENABLED_KEY]) return;
    syncNetHook();
  });
}
