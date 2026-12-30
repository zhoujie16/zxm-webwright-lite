/**
 * 页面代理入口：接收后台转发的指令并分发，另提供 popup 用的探活指令
 */
(function () {
  const NS = window.ZXM_WB;
  const VERSION = '0.1.0';

  const HANDLERS = {
    snapshot: (payload) => NS.agent.snapshot(payload),
    read: (payload) => NS.agent.read(payload),
    click: (payload) => NS.agent.click(payload),
    input: (payload) => NS.agent.input(payload),
    key: (payload) => NS.agent.key(payload),
    mouse: (payload) => NS.agent.mouse(payload),
    frame: (payload) => NS.agent.frame(payload),
    wait: (payload) => NS.agent.wait(payload),
  };

  chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
    if (!message) return undefined;

    // popup 探活：确认页面代理脚本已注入到当前页面
    if (message.type === 'zxm-agent-ping') {
      sendResponse({ ok: true, version: VERSION });
      return undefined;
    }

    if (message.type !== 'zxm-agent') return undefined;

    const cmd = message.cmd || {};
    const handler = HANDLERS[cmd.type];
    if (!handler) {
      sendResponse({ ok: false, error: `unknown command: ${cmd.type}` });
      return undefined;
    }

    try {
      const result = handler(cmd.payload || {});
      // 等待类指令返回 Promise，需要异步回执
      if (result && typeof result.then === 'function') {
        result.then(sendResponse).catch((err) => sendResponse({ ok: false, error: String(err) }));
        return true;
      }
      sendResponse(result);
    } catch (err) {
      sendResponse({ ok: false, error: String(err) });
    }
    return undefined;
  });
})();
