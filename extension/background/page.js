/**
 * 页面级指令：在标签页里执行的动作，统一走 chrome.scripting 注入主世界
 * 这些注入函数会被序列化到页面执行，不能引用模块作用域的变量，参数只能走 args
 * 滚动用于触发无限加载，runJs 用于读页面状态或调页面函数，saveImage 取图片字节回传后端
 */
import { resolveTabId } from './tab.js';

/**
 * 滚动页面：用于触发无限加载（页面要滚动才会请求下一页数据）
 * dy 省略时按视口高度的 90% 滚动；selector 给定时滚到该元素底部
 * times 重复次数，intervalMs 为每次之间的等待（给页面留出请求时间）
 */
export function scrollPage(payload) {
  const times = Math.min(Math.max(Number(payload.times) || 1, 1), 20);
  const dy = Number(payload.dy) || 0;
  const selector = String(payload.selector || '');
  const intervalMs = Math.min(Math.max(Number(payload.intervalMs) || 400, 0), 5000);

  return resolveTabId(payload.tabId).then((tabId) => {
    if (!tabId) return { ok: false, error: 'no active tab' };

    return chrome.scripting
      .executeScript({
        target: { tabId },
        world: 'MAIN',
        // 注入函数会被序列化执行，不能引用模块作用域的变量，参数只能走 args
        func: async (dy, selector, times, intervalMs) => {
          // 找出页面里真正能滚动的容器：window 往往不可滚（有的站点是内部容器滚动）
          const findScroller = () => {
            const candidates = [];
            const consider = (el) => {
              if (!el) return;
              const style = getComputedStyle(el);
              const scrollable = style.overflowY === 'auto' || style.overflowY === 'scroll';
              if (scrollable && el.scrollHeight > el.clientHeight + 20) candidates.push(el);
            };
            consider(document.scrollingElement);
            consider(document.documentElement);
            consider(document.body);
            const all = document.querySelectorAll('div, main, section, ul, article');
            for (let index = 0; index < all.length; index += 1) consider(all[index]);
            let best = null;
            candidates.forEach((el) => {
              if (!best || el.scrollHeight > best.scrollHeight) best = el;
            });
            return best;
          };

          const target = selector ? document.querySelector(selector) : null;
          if (selector && !target) return { ok: false, error: 'selector not found: ' + selector };

          const step = dy > 0 ? dy : Math.round(window.innerHeight * 0.9);
          let scroller = findScroller();
          const before = scroller ? scroller.scrollTop : Math.round(window.scrollY);

          for (let index = 0; index < times; index += 1) {
            if (target) {
              target.scrollIntoView({ block: 'end' });
            } else if (scroller && scroller !== document.body && scroller !== document.documentElement) {
              // 内部容器：直接推到底，触发它的无限加载
              scroller.scrollTop = Math.min(scroller.scrollTop + step, scroller.scrollHeight);
            } else {
              window.scrollBy(0, step);
            }
            await new Promise((resolve) => setTimeout(resolve, intervalMs));
          }

          scroller = scroller || findScroller();
          const after = scroller ? scroller.scrollTop : Math.round(window.scrollY);
          return {
            ok: true,
            moved: after !== before,
            scrollTop: Math.round(after),
            scrollHeight: scroller ? scroller.scrollHeight : document.documentElement.scrollHeight,
            clientHeight: scroller ? scroller.clientHeight : window.innerHeight,
          };
        },
        args: [dy, selector, times, intervalMs],
      })
      .then(([injection]) => ({
        ok: true,
        data: injection && injection.result ? injection.result : { ok: true },
      }))
      .catch((err) => ({ ok: false, error: String(err && err.message) }));
  });
}

/**
 * 在页面主世界执行一段 JS：code 作为 async 函数体，可以写 return 和 await
 * 用 executeScript 注入主世界，因此能读到页面自己的全局变量（如 SSR 写入的 window.__INITIAL_STATE__）
 * 也能直接调用页面的工具函数（如接口签名函数），再用页面身份发请求
 * 返回值要过结构化克隆，函数、DOM 节点、循环引用拿不回来，这里统一做 JSON 安全化
 * 页面 CSP 若不允许 unsafe-eval，new Function 会抛 EvalError，错误原样回传给调用方
 */
export function runJs(payload) {
  const code = String(payload.code || '');
  if (!code.trim()) return Promise.resolve({ ok: false, error: 'code required' });

  const timeoutMs = Math.min(Math.max(Number(payload.timeoutMs) || 10000, 100), 900000);
  const allFrames = payload.allFrames === true;

  return resolveTabId(payload.tabId).then((tabId) => {
    if (!tabId) return { ok: false, error: 'no active tab' };

    return chrome.scripting
      .executeScript({
        target: allFrames ? { tabId, allFrames: true } : { tabId },
        world: 'MAIN',
        // 注入函数会被序列化到页面执行，不能引用模块作用域的变量，参数只能走 args
        func: async (source, limitMs) => {
          // undefined 走结构化克隆会变成空，统一包成 {value, type} 让调用方能区分
          const safe = (value) => {
            if (value === undefined) return { value: null, type: 'undefined' };
            try {
              return { value: JSON.parse(JSON.stringify(value)), type: typeof value };
            } catch (err) {
              return { value: String(value), type: 'string' };
            }
          };

          let runner;
          try {
            runner = new Function('return (async () => {' + source + '\n})()');
          } catch (err) {
            return { ok: false, error: 'eval failed: ' + String(err && err.message) };
          }

          // 页面里的死循环或长时间 await 由这里兜底掐断，避免后端等到通道超时
          const expired = new Promise((_, reject) => {
            setTimeout(() => reject(new Error('eval timeout after ' + limitMs + 'ms')), limitMs);
          });

          try {
            const result = await Promise.race([runner(), expired]);
            return Object.assign({ ok: true }, safe(result));
          } catch (err) {
            return { ok: false, error: String((err && err.message) || err) };
          }
        },
        args: [code, timeoutMs],
      })
      .then((injections) => {
        const results = (injections || []).map(
          (one) => (one && one.result) || { ok: false, error: 'no result' }
        );
        if (allFrames) return { ok: true, data: { allFrames: true, results } };

        const one = results[0] || { ok: false, error: 'no result' };
        if (one.ok === false) return { ok: false, error: one.error };
        return { ok: true, data: { value: one.value, type: one.type } };
      })
      .catch((err) => ({ ok: false, error: String(err && err.message) }));
  });
}

// 取图指令的默认上限：单图 5 MB、读取 15 秒
const IMAGE_MAX_BYTES = 5 * 1024 * 1024;
const IMAGE_MAX_BYTES_LIMIT = 8 * 1024 * 1024;
const IMAGE_DEFAULT_TIMEOUT_MS = 15000;

/**
 * 取页面上的图片并回传后端：给 url 直接用，给 selector 则从元素里解析地址
 * 用 currentSrc 而不是 src —— 响应式图片下 currentSrc 才是浏览器实际渲染的那张
 * fetch 带 cache:'force-cache' 优先命中浏览器缓存；跨域图多为 ACAO:*，带凭证会被拦，所以 omit
 * 图片字节以 base64 回传，超过上限直接报错，不截断
 */
export function saveImage(payload) {
  const url = String(payload.url || '').trim();
  const selector = String(payload.selector || '').trim();
  if (!url && !selector) return Promise.resolve({ ok: false, error: 'url 或 selector 至少给一个' });

  const maxBytes = Math.min(
    Math.max(Number(payload.maxBytes) || IMAGE_MAX_BYTES, 1024),
    IMAGE_MAX_BYTES_LIMIT
  );
  const timeoutMs = Math.min(Math.max(Number(payload.timeoutMs) || IMAGE_DEFAULT_TIMEOUT_MS, 1000), 60000);

  return resolveTabId(payload.tabId).then((tabId) => {
    if (!tabId) return { ok: false, error: 'no active tab' };

    return chrome.scripting
      .executeScript({
        target: { tabId },
        world: 'MAIN',
        func: async (rawUrl, rawSelector, limitBytes, limitMs) => {
          // 解析图片地址：选中的是 img 就用它，否则取它内部第一个 img
          const pickSrc = () => {
            if (rawUrl) return { ok: true, src: rawUrl };
            const el = document.querySelector(rawSelector);
            if (!el) return { ok: false, error: 'selector not found: ' + rawSelector };
            const img = el.tagName === 'IMG' ? el : el.querySelector('img');
            if (!img) return { ok: false, error: 'selector 里没有图片' };
            const src = img.currentSrc || img.src || '';
            if (!src) return { ok: false, error: '图片还没有 src，可能尚未加载' };
            return { ok: true, src };
          };

          const picked = pickSrc();
          if (!picked.ok) return picked;

          const expired = new Promise((_, reject) => {
            setTimeout(() => reject(new Error('读取图片超时')), limitMs);
          });

          try {
            const res = await Promise.race([
              fetch(picked.src, { credentials: 'omit', cache: 'force-cache' }),
              expired,
            ]);
            if (!res.ok) return { ok: false, error: '图片请求失败：HTTP ' + res.status };

            const contentType = res.headers.get('content-type') || '';
            const buffer = await res.arrayBuffer();
            if (buffer.byteLength > limitBytes) {
              return {
                ok: false,
                error: '图片超过体积上限：' + buffer.byteLength + ' > ' + limitBytes,
              };
            }

            // 分块转 base64，避免大图一次性铺开参数导致爆栈
            const bytes = new Uint8Array(buffer);
            let binary = '';
            const chunkSize = 0x8000;
            for (let offset = 0; offset < bytes.length; offset += chunkSize) {
              binary += String.fromCharCode.apply(null, bytes.subarray(offset, offset + chunkSize));
            }

            // transferSize 为 0 说明这次直接吃了浏览器缓存，没走网络
            let fromCache = false;
            try {
              const entries = performance.getEntriesByName(picked.src);
              const last = entries[entries.length - 1];
              fromCache = !!last && last.transferSize === 0;
            } catch (err) {
              fromCache = false;
            }

            return {
              ok: true,
              url: picked.src,
              contentType,
              bytes: buffer.byteLength,
              fromCache,
              base64: btoa(binary),
            };
          } catch (err) {
            return { ok: false, error: String((err && err.message) || err) };
          }
        },
        args: [url, selector, maxBytes, timeoutMs],
      })
      .then(([injection]) => {
        const one = (injection && injection.result) || { ok: false, error: 'no result' };
        if (one.ok === false) return { ok: false, error: one.error };
        // 内层 ok 已经体现在外层，去掉它让调用方拿到的数据结构更干净
        const { ok: _ignored, ...payload } = one;
        return { ok: true, data: payload };
      })
      .catch((err) => ({ ok: false, error: String(err && err.message) }));
  });
}
