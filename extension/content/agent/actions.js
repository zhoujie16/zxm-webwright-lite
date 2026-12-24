/**
 * 页面操作：按 ref 点击、按 ref 输入
 * 事件都按浏览器真实顺序派发，尽量让页面框架正常响应
 */
(function () {
  const NS = window.ZXM_WB;
  const { findByRef, textOf } = NS.agent;

  /** 按 ref 定位；没有 ref 时按 CSS 选择器定位（可命中隐藏元素，如 hover 菜单里的操作项） */
  function resolveEl(payload) {
    const ref = String((payload && payload.ref) || '');
    if (ref) return findByRef(ref);
    const selector = String((payload && payload.selector) || '');
    if (!selector) return null;
    try {
      return document.querySelector(selector);
    } catch (err) {
      return null;
    }
  }

  /** 按 ref 或 selector 点击，派发完整鼠标事件序列 */
  function click(payload) {
    const el = resolveEl(payload);
    if (!el) return { ok: false, error: 'element not found, take a new snapshot or check selector' };

    el.scrollIntoView({ block: 'center', inline: 'center' });
    const rect = el.getBoundingClientRect();
    const options = {
      bubbles: true,
      cancelable: true,
      view: window,
      clientX: rect.left + rect.width / 2,
      clientY: rect.top + rect.height / 2,
    };

    for (const type of ['pointerdown', 'mousedown', 'pointerup', 'mouseup', 'click']) {
      const Ctor = type.startsWith('pointer') && window.PointerEvent ? PointerEvent : MouseEvent;
      el.dispatchEvent(new Ctor(type, options));
    }

    return {
      ok: true,
      data: {
        ref: (payload && payload.ref) || '',
        selector: (payload && payload.selector) || '',
        tag: el.tagName.toLowerCase(),
        text: textOf(el),
      },
    };
  }

  /** 按 ref 写入内容：受控组件必须走原生 setter 再派发 input，否则框架感知不到 */
  function input(payload) {
    const ref = String((payload && payload.ref) || '');
    const text = payload && payload.text != null ? String(payload.text) : '';
    const el = findByRef(ref);
    if (!el) return { ok: false, error: 'element not found, take a new snapshot' };

    el.focus();
    if (el.isContentEditable) {
      el.textContent = text;
      el.dispatchEvent(new InputEvent('input', { bubbles: true, data: text, inputType: 'insertText' }));
    } else {
      const proto =
        el instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
      const setter = Object.getOwnPropertyDescriptor(proto, 'value').set;
      setter.call(el, text);
      el.dispatchEvent(new Event('input', { bubbles: true }));
      el.dispatchEvent(new Event('change', { bubbles: true }));
    }

    if (payload && payload.submit) {
      const key = { bubbles: true, cancelable: true, key: 'Enter', code: 'Enter', keyCode: 13, which: 13 };
      for (const type of ['keydown', 'keypress', 'keyup']) {
        el.dispatchEvent(new KeyboardEvent(type, key));
      }
    }

    return { ok: true, data: { ref, value: el.value != null ? el.value : el.textContent } };
  }

  Object.assign(NS.agent, { click, input });
})();
