/**
 * 网络请求记录：主世界 hook fetch 与 XHR
 * 由 background/net.js 以 world: MAIN + run_at: document_start 动态注入，覆盖所有 http/https 页面
 * 每条记录完成后通过 window.postMessage 交给隔离世界的 bridge.js，由扩展上报后端落库
 * 只记录业务接口（fetch / XHR），不含 img、script、css 等资源加载
 * 注入只做旁路记录：原函数照常调用、返回值与 this 均不改变
 */
(function () {
  if (window.__zxmNetHooked) return;
  window.__zxmNetHooked = true;

  let seq = 0;

  /** 生成随机 UUID 作为记录唯一键，非安全上下文没有 crypto.randomUUID 时退回 getRandomValues */
  function makeUUID() {
    try {
      if (window.crypto && typeof window.crypto.randomUUID === 'function') return window.crypto.randomUUID();
    } catch (err) {
      // 忽略，继续走下面的手写实现
    }
    const bytes = new Uint8Array(16);
    try {
      if (window.crypto && typeof window.crypto.getRandomValues === 'function') {
        window.crypto.getRandomValues(bytes);
      } else {
        for (let i = 0; i < bytes.length; i += 1) bytes[i] = Math.floor(Math.random() * 256);
      }
    } catch (err) {
      for (let i = 0; i < bytes.length; i += 1) bytes[i] = Math.floor(Math.random() * 256);
    }
    return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
  }

  // 页面实例标识：每次注入（每次页面加载）生成一次，刷新后变化，用于区分同 tabId 的不同页面
  const pageId = makeUUID();

  /** Headers 实例转普通对象，便于结构化克隆回传给扩展 */
  function headersToObject(headers) {
    const out = {};
    try {
      headers.forEach((value, key) => {
        out[key] = value;
      });
    } catch (err) {
      // 部分实现的 Headers 不支持 forEach，保持空对象
    }
    return out;
  }

  /** XHR 的原始响应头字符串转对象 */
  function parseRawHeaders(raw) {
    const out = {};
    String(raw || '')
      .trim()
      .split(/[\r\n]+/)
      .forEach((line) => {
        const idx = line.indexOf(':');
        if (idx > 0) out[line.slice(0, idx).trim().toLowerCase()] = line.slice(idx + 1).trim();
      });
    return out;
  }

  /** 请求体统一成字符串：支持 string、URLSearchParams、FormData、普通对象 */
  function bodyToText(body) {
    if (body == null) return '';
    if (typeof body === 'string') return body;
    try {
      if (body instanceof URLSearchParams) return body.toString();
      if (typeof FormData !== 'undefined' && body instanceof FormData) {
        const pairs = [];
        body.forEach((value, key) => {
          pairs.push(key + '=' + (typeof value === 'string' ? value : '[file]'));
        });
        return pairs.join('&');
      }
      if (typeof body === 'object') return JSON.stringify(body);
    } catch (err) {
      // 序列化失败留空，不影响请求本身
    }
    return String(body);
  }

  function newRecord(kind, method, url) {
    const id = ++seq;
    return {
      id,
      seq: id,
      uuid: makeUUID(),
      pageId,
      kind,
      method: String(method || 'GET').toUpperCase(),
      url: String(url || ''),
      pageUrl: location.href,
      startAt: Date.now(),
      durationMs: 0,
      status: 0,
      statusText: '',
      reqHeaders: {},
      reqBody: '',
      resHeaders: {},
      resBody: '',
      error: '',
    };
  }

  /** 记录完成后发给隔离世界的 bridge.js；主世界不能直接调扩展 API，只能走 postMessage */
  function emit(rec) {
    try {
      window.postMessage({ source: 'zxm-net-hook', record: Object.assign({}, rec) }, '*');
    } catch (err) {
      // 上报失败不影响页面请求
    }
  }

  function setResBody(rec, text) {
    rec.resBody = String(text == null ? '' : text);
  }

  /** 只对文本类响应读 body，二进制响应只留标记，避免白白占用内存 */
  function isTextual(contentType) {
    return /json|text|javascript|xml|x-www-form-urlencoded/i.test(contentType || '');
  }

  // ---------- fetch ----------
  const origFetch = window.fetch;
  if (typeof origFetch === 'function') {
    window.fetch = function (input, init) {
      let url = '';
      let method = 'GET';
      try {
        if (typeof input === 'string') {
          url = input;
        } else if (input && input.url) {
          url = input.url;
          method = input.method || 'GET';
        }
      } catch (err) {
        // 取不到 URL 时记录仍保留空串，方便排查
      }

      const rec = newRecord('fetch', (init && init.method) || method, url);
      try {
        const headers = init && init.headers;
        if (headers) {
          if (typeof Headers !== 'undefined' && headers instanceof Headers) rec.reqHeaders = headersToObject(headers);
          else if (Array.isArray(headers)) headers.forEach((pair) => { rec.reqHeaders[String(pair[0]).toLowerCase()] = String(pair[1]); });
          else rec.reqHeaders = Object.assign({}, headers);
        }
        rec.reqBody = bodyToText(init && init.body);
      } catch (err) {
        // 头部或请求体取值失败不影响请求
      }

      const promise = origFetch.apply(this, arguments);
      promise
        .then((res) => {
          rec.status = res.status;
          rec.statusText = res.statusText || '';
          rec.resHeaders = headersToObject(res.headers);
          rec.durationMs = Date.now() - rec.startAt;
          const type = res.headers.get('content-type') || '';
          if (isTextual(type)) {
            res
              .clone()
              .text()
              .then((text) => {
                setResBody(rec, text);
                emit(rec);
              })
              .catch((err) => {
                rec.error = 'body: ' + String(err && err.message);
                emit(rec);
              });
          } else {
            rec.resBody = '[skipped: ' + (type || 'unknown content-type') + ']';
            emit(rec);
          }
          return res;
        })
        .catch((err) => {
          rec.error = String(err && err.message);
          rec.durationMs = Date.now() - rec.startAt;
          emit(rec);
        });
      return promise;
    };
  }

  // ---------- XMLHttpRequest ----------
  const proto = window.XMLHttpRequest && window.XMLHttpRequest.prototype;
  if (proto) {
    // 按实例暂存 open 阶段的参数，用 WeakMap 避免污染页面对象
    const pendings = new WeakMap();
    const origOpen = proto.open;
    const origSend = proto.send;
    const origSetHeader = proto.setRequestHeader;

    proto.open = function (method, url) {
      pendings.set(this, {
        method: String(method || 'GET').toUpperCase(),
        url: String(url || ''),
        reqHeaders: {},
      });
      return origOpen.apply(this, arguments);
    };

    proto.setRequestHeader = function (name, value) {
      const pending = pendings.get(this);
      if (pending) pending.reqHeaders[String(name).toLowerCase()] = String(value);
      return origSetHeader.apply(this, arguments);
    };

    proto.send = function (body) {
      const pending = pendings.get(this);
      const xhr = this;
      if (pending) {
        const rec = newRecord('xhr', pending.method, pending.url);
        rec.reqHeaders = pending.reqHeaders;
        rec.reqBody = bodyToText(body);
        xhr.addEventListener('loadend', () => {
          rec.status = xhr.status;
          rec.statusText = xhr.statusText || '';
          rec.resHeaders = parseRawHeaders(xhr.getAllResponseHeaders());
          rec.durationMs = Date.now() - rec.startAt;
          try {
            if (!xhr.responseType || xhr.responseType === 'text') setResBody(rec, xhr.responseText);
            else if (xhr.responseType === 'json') setResBody(rec, JSON.stringify(xhr.response));
            else setResBody(rec, '[' + xhr.responseType + ' response, skipped]');
          } catch (err) {
            rec.error = 'body: ' + String(err && err.message);
          }
          emit(rec);
        });
      }
      return origSend.apply(this, arguments);
    };
  }
})();
