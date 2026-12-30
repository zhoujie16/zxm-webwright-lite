/**
 * 页面操作：按 ref 点击、按 ref 输入、键盘事件、坐标鼠标事件、视频抓帧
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

  /** 由 key/code 推算 keyCode 与事件字段，兼容只传其中一个的情况 */
  const KEY_CODES = {
    Space: 32,
    Enter: 13,
    Escape: 27,
    Tab: 9,
    Backspace: 8,
    ArrowLeft: 37,
    ArrowUp: 38,
    ArrowRight: 39,
    ArrowDown: 40,
    Shift: 16,
    Control: 17,
    Alt: 18,
    Meta: 91,
  };

  function keyFields(payload) {
    let key = payload && payload.key != null ? String(payload.key) : '';
    let code = payload && payload.code != null ? String(payload.code) : '';
    if (!key && !code) return null;

    if (!code) {
      if (key.length === 1 && /[a-z]/i.test(key)) code = 'Key' + key.toUpperCase();
      else if (key.length === 1 && /[0-9]/.test(key)) code = 'Digit' + key;
      else if (key === ' ') code = 'Space';
      else code = key;
    }
    if (!key) {
      if (/^Key[A-Z]$/.test(code)) key = code.slice(3).toLowerCase();
      else if (/^Digit[0-9]$/.test(code)) key = code.slice(5);
      else if (code === 'Space') key = ' ';
      else key = code;
    }

    let keyCode = Number(payload && payload.keyCode) || 0;
    if (!keyCode) {
      if (/^Key[A-Z]$/.test(code)) keyCode = code.charCodeAt(3);
      else if (/^Digit[0-9]$/.test(code)) keyCode = code.charCodeAt(5);
      else keyCode = KEY_CODES[key] || KEY_CODES[code] || 0;
    }
    return { key, code, keyCode };
  }

  /** 派发合成键盘事件：down / up / tap（tap 可带按住时长 holdMs） */
  function key(payload) {
    const fields = keyFields(payload);
    if (!fields) return { ok: false, error: 'key or code required' };

    const type = String((payload && payload.type) || 'tap');
    if (!['tap', 'down', 'up'].includes(type)) {
      return { ok: false, error: 'type must be tap, down or up' };
    }

    const opts = {
      key: fields.key,
      code: fields.code,
      keyCode: fields.keyCode,
      which: fields.keyCode,
      bubbles: true,
      cancelable: true,
      view: window,
    };
    const target = document.body || document.documentElement || document;
    const fire = (t) => target.dispatchEvent(new KeyboardEvent(t, opts));

    if (type === 'down') {
      fire('keydown');
      return { ok: true, data: { type, ...fields } };
    }
    if (type === 'up') {
      fire('keyup');
      return { ok: true, data: { type, ...fields } };
    }

    const rawHold = Number(payload && payload.holdMs);
    const holdMs = Number.isFinite(rawHold) && rawHold >= 0 ? Math.min(rawHold, 120000) : 80;
    fire('keydown');
    fire('keypress');
    return new Promise((resolve) => {
      setTimeout(() => {
        fire('keyup');
        resolve({ ok: true, data: { type, ...fields, holdMs } });
      }, holdMs);
    });
  }

  /** 在页面坐标 (x, y) 派发合成鼠标事件：click / down / up / move */
  function mouse(payload) {
    const x = Number(payload && payload.x);
    const y = Number(payload && payload.y);
    if (!Number.isFinite(x) || !Number.isFinite(y)) {
      return { ok: false, error: 'x and y required' };
    }

    const type = String((payload && payload.type) || 'click');
    if (!['click', 'down', 'up', 'move'].includes(type)) {
      return { ok: false, error: 'type must be click, down, up or move' };
    }

    let button = payload && payload.button != null ? payload.button : 0;
    if (typeof button === 'string') button = { left: 0, middle: 1, right: 2 }[button] || 0;
    button = Number(button) || 0;

    const rawInterval = Number(payload && payload.intervalMs);
    const intervalMs = Number.isFinite(rawInterval) && rawInterval >= 0 ? Math.min(rawInterval, 5000) : 30;

    const el = document.elementFromPoint(x, y) || document.body || document.documentElement;
    const base = {
      bubbles: true,
      cancelable: true,
      view: window,
      clientX: x,
      clientY: y,
      button,
      pointerId: 1,
      pointerType: 'mouse',
      isPrimary: true,
    };
    const fire = (t, buttons) => {
      const opts = { ...base, buttons };
      const Ctor = t.startsWith('pointer') && window.PointerEvent ? PointerEvent : MouseEvent;
      el.dispatchEvent(new Ctor(t, opts));
    };
    const wait = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
    const info = {
      type,
      x,
      y,
      button,
      tag: el.tagName ? el.tagName.toLowerCase() : '',
    };

    if (type === 'move') {
      fire('pointermove', 0);
      fire('mousemove', 0);
      return { ok: true, data: info };
    }
    if (type === 'down') {
      fire('pointerdown', 1);
      fire('mousedown', 1);
      return { ok: true, data: info };
    }
    if (type === 'up') {
      fire('pointerup', 0);
      fire('mouseup', 0);
      return { ok: true, data: info };
    }

    fire('pointerdown', 1);
    fire('mousedown', 1);
    return wait(intervalMs).then(() => {
      fire('pointerup', 0);
      fire('mouseup', 0);
      fire('click', 0);
      return { ok: true, data: info };
    });
  }

  /** 从页面视频元素抓当前帧，返回缩放到 maxWidth 的 JPEG base64 */
  function frame(payload) {
    const selector = String((payload && payload.selector) || 'video');
    let el = null;
    try {
      el = document.querySelector(selector);
    } catch (err) {
      return { ok: false, error: 'invalid selector' };
    }
    if (!el || el.tagName.toLowerCase() !== 'video') {
      return { ok: false, error: 'video element not found' };
    }

    const sourceWidth = el.videoWidth;
    const sourceHeight = el.videoHeight;
    if (!sourceWidth || !sourceHeight) {
      return { ok: false, error: 'video not ready' };
    }

    const maxWidth = Number(payload && payload.maxWidth) || 0;
    const scale = maxWidth > 0 && maxWidth < sourceWidth ? maxWidth / sourceWidth : 1;
    const width = Math.round(sourceWidth * scale);
    const height = Math.round(sourceHeight * scale);

    const rawQuality = Number(payload && payload.quality);
    const quality = Number.isFinite(rawQuality) && rawQuality > 0 ? Math.min(rawQuality, 1) : 0.85;

    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext('2d');
    if (!ctx) return { ok: false, error: 'canvas unavailable' };
    ctx.drawImage(el, 0, 0, width, height);

    const dataUrl = canvas.toDataURL('image/jpeg', quality);
    const base64 = dataUrl.split(',')[1] || '';
    let bytes = 0;
    try {
      bytes = atob(base64).length;
    } catch (err) {
      bytes = 0;
    }
    return {
      ok: true,
      data: {
        width,
        height,
        sourceWidth,
        sourceHeight,
        contentType: 'image/jpeg',
        bytes,
        base64,
      },
    };
  }

  Object.assign(NS.agent, { click, input, key, mouse, frame });
})();
