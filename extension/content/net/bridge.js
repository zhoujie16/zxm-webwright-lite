/**
 * 网络记录桥接：隔离世界监听主世界 hook 的 postMessage，转发给 background 上报后端
 * hook.js（主世界）不能直接调用扩展 API，必须经隔离世界转一手
 */
(function () {
  // 防止重复注入导致重复转发
  if (window.__zxmNetBridgeReady) return;
  window.__zxmNetBridgeReady = true;

  window.addEventListener('message', (event) => {
    // 只接收本窗口自己发出的消息，忽略来自 iframe 或其他来源的消息
    if (event.source !== window) return;
    const data = event.data;
    if (!data || data.source !== 'zxm-net-hook' || !data.record) return;
    try {
      chrome.runtime.sendMessage({ type: 'zxm-net-record', record: data.record }, () => {
        // 读一下 lastError 避免控制台报未检查错误的警告，重试由 background 负责
        void chrome.runtime.lastError;
      });
    } catch (err) {
      // 扩展上下文失效等情况下静默丢弃，不影响页面
    }
  });
})();
