/**
 * 页面观察：可交互元素快照、区域文本读取
 */
(function () {
  const NS = window.ZXM_WB;
  const { REF_ATTR, INTERACTIVE, CLICKABLE_SELECTOR, isVisible, isClickableContainer, textOf } = NS.agent;

  /** 返回页面可交互元素清单，每次快照重新编号，旧 ref 立即失效 */
  function snapshot() {
    NS.agent.clearRefs();

    const elements = [];
    let seq = 0;

    const collect = (el) => {
      const ref = `e${++seq}`;
      el.setAttribute(REF_ATTR, ref);
      elements.push({
        ref,
        tag: el.tagName.toLowerCase(),
        type: el.getAttribute('type') || '',
        text: textOf(el),
        href: el.getAttribute('href') || '',
        disabled: el.disabled === true,
      });
    };

    // 先收原生可交互元素
    for (const el of document.querySelectorAll(INTERACTIVE)) {
      if (!isVisible(el)) continue;
      collect(el);
    }

    // 再收没有标签语义、靠 cursor:pointer 实现的可点击行
    for (const el of document.querySelectorAll(CLICKABLE_SELECTOR)) {
      if (el.hasAttribute(REF_ATTR)) continue;
      if (!isVisible(el)) continue;
      if (!isClickableContainer(el)) continue;
      collect(el);
    }

    return {
      ok: true,
      data: {
        url: location.href,
        title: document.title,
        text: String(document.body.innerText || '').replace(/\s+/g, ' '),
        elements,
      },
    };
  }

  /** 读取页面内容：默认纯文本，format=html 时返回该区域的 innerHTML */
  function read(payload) {
    const selector = payload && payload.selector ? String(payload.selector) : '';
    const format = payload && payload.format === 'html' ? 'html' : 'text';
    const el = selector ? document.querySelector(selector) : document.body;
    if (!el) return { ok: false, error: `selector not found: ${selector}` };

    const target = selector || 'body';
    if (format === 'html') {
      return { ok: true, data: { selector: target, format, html: el.innerHTML } };
    }

    const text = String(el.innerText || el.textContent || '')
      .replace(/[ \t]+/g, ' ')
      .replace(/\n{3,}/g, '\n\n')
      .trim();

    return { ok: true, data: { selector: target, format, text } };
  }

  Object.assign(NS.agent, { snapshot, read });
})();
