/**
 * 页面代理公共部分：引用标记、可见性判断、文本提取
 * 供 snapshot / click / input / read 共用
 */
(function () {
  const NS = window.ZXM_WB;
  const REF_ATTR = 'data-zxm-ref';

  const INTERACTIVE =
    'a[href], button, input, textarea, select, [role="button"], ' +
    '[contenteditable="true"], [contenteditable=""], [onclick]';

  // 多数站点用 div/li 做可点击行，靠 cursor:pointer 识别
  const CLICKABLE_SELECTOR = 'div, li, span, td, section, article';
  const CLICKABLE_TAGS = new Set(['DIV', 'LI', 'SPAN', 'TD', 'SECTION', 'ARTICLE']);

  function isVisible(el) {
    if (!el.isConnected) return false;
    const rect = el.getBoundingClientRect();
    if (rect.width === 0 || rect.height === 0) return false;
    const style = getComputedStyle(el);
    if (style.display === 'none' || style.visibility === 'hidden') return false;
    return true;
  }

  function textOf(el) {
    const raw =
      el.innerText ||
      el.value ||
      el.getAttribute('aria-label') ||
      el.getAttribute('title') ||
      '';
    return String(raw).replace(/\s+/g, ' ').trim().slice(0, 60);
  }

  /** 清掉上一轮标记，保证旧 ref 立即失效 */
  function clearRefs() {
    document.querySelectorAll(`[${REF_ATTR}]`).forEach((el) => el.removeAttribute(REF_ATTR));
  }

  /** ref 由快照生成，格式固定为 e+数字，不接受外部任意选择器 */
  function findByRef(ref) {
    if (!/^e\d+$/.test(String(ref || ''))) return null;
    return document.querySelector(`[${REF_ATTR}="${ref}"]`);
  }

  /**
   * 判断是否为「可点击容器」：
   * cursor 为 pointer，且父元素不是 pointer（只取指针链的根，即样式实际生效的那一层），
   * 内部不含原生可交互元素（那种情况直接点内部元素更准）
   */
  function isClickableContainer(el) {
    if (!CLICKABLE_TAGS.has(el.tagName)) return false;
    if (el.querySelector(INTERACTIVE)) return false;
    if (getComputedStyle(el).cursor !== 'pointer') return false;

    const parent = el.parentElement;
    if (parent && getComputedStyle(parent).cursor === 'pointer') return false;
    return true;
  }

  NS.agent = Object.assign(NS.agent || {}, {
    REF_ATTR,
    INTERACTIVE,
    CLICKABLE_SELECTOR,
    isVisible,
    isClickableContainer,
    textOf,
    clearRefs,
    findByRef,
  });
})();
