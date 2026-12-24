/**
 * 等待页面元素出现：MutationObserver + 轮询兜底，默认 3s 超时
 */
(function () {
  const NS = window.ZXM_WB;
  const { isVisible } = NS.agent;

  const DEFAULT_TIMEOUT = 3000;
  const POLL_INTERVAL = 100;

  /** 元素存在且可见才算出现 */
  function queryVisible(selector) {
    const el = document.querySelector(selector);
    return !!el && isVisible(el);
  }

  function wait(payload) {
    const selector = String((payload && payload.selector) || '');
    if (!selector) return Promise.resolve({ ok: false, error: 'selector required' });

    const timeout = Number(payload.timeout) > 0 ? Number(payload.timeout) : DEFAULT_TIMEOUT;
    const start = Date.now();

    if (queryVisible(selector)) {
      return Promise.resolve({ ok: true, data: { selector, found: true, waited: 0 } });
    }

    return new Promise((resolve) => {
      const deadline = start + timeout;
      let pollTimer = null;

      const finish = (found) => {
        clearInterval(pollTimer);
        observer.disconnect();
        resolve(
          found
            ? { ok: true, data: { selector, found: true, waited: Date.now() - start } }
            : { ok: false, error: 'timeout', data: { selector, found: false, waited: Date.now() - start } }
        );
      };

      const observer = new MutationObserver(() => {
        if (queryVisible(selector)) finish(true);
      });
      observer.observe(document.documentElement, { childList: true, subtree: true, attributes: true });

      // DOM 无变化但元素由样式变化显示出来时，靠轮询兜底
      pollTimer = setInterval(() => {
        if (queryVisible(selector)) {
          finish(true);
        } else if (Date.now() >= deadline) {
          finish(false);
        }
      }, POLL_INTERVAL);
    });
  }

  Object.assign(NS.agent, { wait });
})();
