/**
 * Eruda 调试面板：页面加载完成后按开关状态注入到主世界
 * 开关默认关闭，只有显式打开才注入；开关只决定「下次页面加载」是否注入，
 * 切换开关不改变当前页面（已注入的不卸载，未注入的也不补注入），需刷新页面后生效
 * 用 chrome.scripting.executeScript 由浏览器注入，不往 DOM 插 <script>，不受页面 CSP 的 script-src 拦截
 */
const ERUDA_FILE = 'vendor/eruda.js';
// 存储键：缺省视为关闭，只有显式写入 true 才注入
const ERUDA_ENABLED_KEY = 'zxm_eruda_enabled';

/** 只处理普通 web 页面，chrome:// 等受限页注入会被浏览器拒绝 */
function isWebPage(url) {
  return typeof url === 'string' && (url.startsWith('http://') || url.startsWith('https://'));
}

/** 读开关状态，未设置过时返回 false（默认关） */
function isErudaEnabled() {
  return new Promise((resolve) => {
    chrome.storage.local.get({ [ERUDA_ENABLED_KEY]: false }, (res) => {
      resolve(res[ERUDA_ENABLED_KEY] === true);
    });
  });
}

/** 在主世界执行一段函数并返回结果；func 会被序列化，不能引用本文件作用域里的变量 */
function runInMain(tabId, func) {
  return chrome.scripting
    .executeScript({ target: { tabId }, world: 'MAIN', func })
    .then(([injection]) => (injection ? injection.result : undefined));
}

/**
 * 注入并初始化 eruda：页面里已有实例时跳过
 * init 后面板默认收起（eruda 的 _isShow 初始为 false），页面上只留它自带的入口按钮
 */
function injectEruda(tabId) {
  return runInMain(tabId, () => Boolean(window.eruda)).then((loaded) => {
    if (loaded) return undefined;
    return chrome.scripting
      .executeScript({ target: { tabId }, world: 'MAIN', files: [ERUDA_FILE] })
      .then(() =>
        runInMain(tabId, () => {
          window.eruda.init();
          return true;
        })
      );
  });
}

/** 监听页面加载完成事件；SPA 站内跳转不重新加载，eruda 仍按上次加载时的情况保留 */
export function watchPageLoad() {
  chrome.tabs.onUpdated.addListener((tabId, changeInfo, tab) => {
    if (changeInfo.status !== 'complete') return;
    if (!tab || !isWebPage(tab.url)) return;
    isErudaEnabled()
      .then((enabled) => (enabled ? injectEruda(tabId) : undefined))
      .catch(() => {
        // 受限页面、标签已关闭或页面拒绝注入，忽略即可
      });
  });
}
