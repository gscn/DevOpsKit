/**
 * DevOps Kit 前端请求封装，自动解析请求根地址。
 */
(function () {
  function detectBase() {
    try {
      if (typeof localStorage !== 'undefined' && localStorage.getItem('api_base'))
        return localStorage.getItem('api_base').trim().replace(/\/$/, '');
    } catch (e) { }
    if (typeof window !== 'undefined' && window.location && window.location.protocol === 'file:')
      return 'http://localhost:8080';
    return '';
  }

  window.API_BASE = detectBase();

  window.apiPost = function (path, body, query) {
    var url = window.API_BASE + path + (query ? '?' + new URLSearchParams(query).toString() : '');
    return fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    }).then(function (res) {
      var contentType = res.headers.get('Content-Type') || '';
      return (contentType.indexOf('application/json') !== -1 ? res.json() : res.text().then(function (t) { return { _raw: t }; })).then(function (data) {
        if (!res.ok) {
          var err = new Error('Request failed');
          err.code = '';
          err.status = res.status;
          err.body = data;
          if (data && typeof data === 'object' && !data._raw && data.error) {
            err.message = data.error.message || err.message;
            err.code = data.error.code || '';
          } else if (data && typeof data === 'object' && data._raw)
            err.message = String(data._raw).slice(0, 200);
          else if (data && typeof data === 'object')
            err.message = (data.error && data.error.message) ? data.error.message : err.message;
          throw err;
        }
        return data;
      });
    });
  };

  window.lastResult = null;

  window.renderJson = function (el, data) {
    if (!el) return;
    window.lastResult = data;
    el.textContent = JSON.stringify(data, null, 2);
    el.className = 'result-box success';
    el.setAttribute('aria-live', 'polite');
    updateCopyButton(el);
  };

  /** 成功时渲染：摘要在上、表格在下，仅表格区域滚动 */
  window.renderResult = function (el, data) {
    if (!el) return;
    window.lastResult = data;
    var summaryView = el.querySelector ? el.querySelector('.result-summary') : null;
    var tableView = el.querySelector ? el.querySelector('.result-table-view') : null;
    var out = window.renderResultTable && window.renderResultTable(data);
    if (tableView && out && typeof out === 'object' && 'summary' in out && 'table' in out) {
      if (summaryView) {
        var badge = '<span class="badge badge-success">查询成功</span>';
        summaryView.innerHTML = badge + (out.summary ? ' ' + out.summary : '');
        summaryView.style.display = '';
      }
      tableView.innerHTML = out.table || '';
      tableView.classList.remove('placeholder');
      tableView.style.display = '';
    } else if (tableView) {
      tableView.innerHTML = (typeof out === 'string' ? out : (out && out.table) || '') || '';
      tableView.classList.remove('placeholder');
      tableView.style.display = '';
      if (summaryView) { summaryView.innerHTML = ''; summaryView.style.display = 'none'; }
    } else {
      el.textContent = JSON.stringify(data, null, 2);
    }
    el.className = 'result-box success';
    el.setAttribute('aria-live', 'polite');
    updateCopyButton(el);
  };

  window.renderError = function (el, err) {
    if (!el) return;
    window.lastResult = null;
    var msg = (err && err.code ? '[' + err.code + '] ' : '') + (err && err.message ? err.message : 'Unknown error');
    var summaryView = el.querySelector ? el.querySelector('.result-summary') : null;
    var tableView = el.querySelector ? el.querySelector('.result-table-view') : null;
    if (summaryView) {
      summaryView.innerHTML = '<span class="badge badge-error">查询失败</span>';
      summaryView.style.display = '';
    }
    if (tableView) {
      tableView.textContent = msg;
      tableView.classList.remove('placeholder');
      tableView.style.display = '';
    } else {
      el.textContent = msg;
    }
    el.className = 'result-box error';
    el.setAttribute('aria-live', 'assertive');
    updateCopyButton(el);
  };

  window.renderToolError = function (el, msg) {
    window.renderError(el, { message: msg });
  };

  function updateCopyButton(resultEl) {
    document.querySelectorAll('[data-copy-json]').forEach(function (b) {
      b.style.display = window.lastResult != null ? 'inline-block' : 'none';
      b.disabled = window.lastResult == null;
    });
  }

  function copyText(text, btn, doneLabel) {
    if (!text) return;
    doneLabel = doneLabel || '已复制';
    var old = btn.textContent;
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(function () {
        btn.textContent = doneLabel;
        btn.disabled = true;
        setTimeout(function () { btn.textContent = old; btn.disabled = false; }, 1500);
      }).catch(function () { fallbackCopy(text, btn); });
    } else
      fallbackCopy(text, btn);
  }

  window.setupCopyButtons = function () {
    document.querySelectorAll('[data-copy-json]').forEach(function (btn) {
      btn.style.display = window.lastResult != null ? 'inline-block' : 'none';
      btn.addEventListener('click', function () {
        if (window.lastResult == null) return;
        copyText(JSON.stringify(window.lastResult, null, 2), btn);
      });
    });
  };

  function fallbackCopy(text, btn) {
    var ta = document.createElement('textarea');
    ta.value = text;
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.select();
    try {
      document.execCommand('copy');
      btn.textContent = '已复制';
      btn.disabled = true;
      setTimeout(function () { btn.textContent = '复制为 JSON'; btn.disabled = false; }, 1500);
    } catch (e) { }
    document.body.removeChild(ta);
  }

  window.getResultEl = function (id) {
    return document.getElementById(id || 'result');
  };

  /** 设置结果区为加载态 */
  window.setResultLoading = function (el) {
    if (!el) return;
    el.className = 'result-box loading';
    var sv = el.querySelector('.result-summary');
    var tv = el.querySelector('.result-table-view');
    if (sv) { sv.innerHTML = ''; sv.style.display = 'none'; }
    if (tv) {
      tv.textContent = '请求中…';
      tv.style.display = '';
      tv.classList.remove('placeholder');
    }
  };

  /** 单段 0-255 正则 */
  var OCTET = '(?:25[0-5]|2[0-4]\\d|1\\d{2}|[1-9]?\\d)';
  /** 从任意文本中提取有效 IPv4，去重、排序后返回数组 */
  window.extractIPv4FromText = function (text) {
    if (!text || typeof text !== 'string') return [];
    var re = new RegExp('\\b' + OCTET + '\\.' + OCTET + '\\.' + OCTET + '\\.' + OCTET + '\\b', 'g');
    var seen = {};
    var list = [];
    var m;
    while ((m = re.exec(text)) !== null) {
      if (!seen[m[0]]) {
        seen[m[0]] = true;
        list.push(m[0]);
      }
    }
    list.sort();
    return list;
  };

  /** 从任意文本中提取有效 IPv4 与 CIDR（a.b.c.d 或 a.b.c.d/0-32），去重、排序。返回 { ips: [], cidrs: [] } */
  window.extractIPAndCIDRFromText = function (text) {
    if (!text || typeof text !== 'string') return { ips: [], cidrs: [] };
    var ipRe = new RegExp('\\b(' + OCTET + '\\.' + OCTET + '\\.' + OCTET + '\\.' + OCTET + ')(?:/([0-9]|[12][0-9]|3[0-2]))?\\b', 'g');
    var ipsSeen = {};
    var cidrsSeen = {};
    var ips = [];
    var cidrs = [];
    var m;
    while ((m = ipRe.exec(text)) !== null) {
      var full = m[0];
      var prefix = m[2];
      if (prefix !== undefined && prefix !== '') {
        if (!cidrsSeen[full]) {
          cidrsSeen[full] = true;
          cidrs.push(full);
        }
      } else {
        if (!ipsSeen[full]) {
          ipsSeen[full] = true;
          ips.push(full);
        }
      }
    }
    cidrs.sort();
    ips.sort();
    return { cidrs: cidrs, ips: ips };
  };

  window.parseList = function (s) {
    if (!s || !s.trim()) return [];
    return s.split(/[\s,]+/).map(function (x) { return x.trim(); }).filter(Boolean);
  };
  window.parseLines = function (s) {
    if (!s || !s.trim()) return [];
    return s.split(/\n/).map(function (x) { return x.trim(); }).filter(Boolean);
  };
  window.splitComma = function (s) {
    if (!s || !s.trim()) return [];
    return s.split(',').map(function (x) { return x.trim(); }).filter(Boolean);
  };
})();
