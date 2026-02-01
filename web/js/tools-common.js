/**
 * 纯前端工具页公共封装
 * 提供结果渲染、复制、Tab 切换等
 */
(function () {
  'use strict';

  /** 纯文本/预格式化结果渲染 */
  window.renderTextResult = function (resultEl, text, summary) {
    if (!resultEl) return;
    window.lastResultText = text || '';
    var sv = resultEl.querySelector('.result-summary');
    var tv = resultEl.querySelector('.result-table-view');
    if (sv) {
      sv.innerHTML = (summary ? '<span class="badge badge-success">完成</span> ' + escapeHtml(summary) : '');
      sv.style.display = summary ? '' : 'none';
    }
    if (tv) {
      tv.innerHTML = '<pre class="result-pre">' + escapeHtml(text || '') + '</pre>';
      tv.classList.remove('placeholder');
      tv.style.display = '';
    }
    resultEl.className = 'result-box success';
    resultEl.setAttribute('aria-live', 'polite');
  };

  /** 键值对表格渲染 */
  window.renderKvTable = function (resultEl, kv, summary) {
    if (!resultEl) return;
    var sv = resultEl.querySelector('.result-summary');
    var tv = resultEl.querySelector('.result-table-view');
    if (sv) {
      sv.innerHTML = (summary ? '<span class="badge badge-success">完成</span> ' + escapeHtml(summary) : '');
      sv.style.display = '';
    }
    if (tv) {
      var html = '<table><thead><tr><th>名称</th><th>值</th></tr></thead><tbody>';
      for (var k in kv) {
        if (Object.prototype.hasOwnProperty.call(kv, k)) {
          html += '<tr><td>' + escapeHtml(k) + '</td><td>' + escapeHtml(String(kv[k])) + '</td></tr>';
        }
      }
      html += '</tbody></table>';
      tv.innerHTML = html;
      tv.classList.remove('placeholder');
      tv.style.display = '';
    }
    resultEl.className = 'result-box success';
    resultEl.setAttribute('aria-live', 'polite');
  };

  /** 设置工具页复制按钮（复制纯文本） */
  window.setupToolCopy = function (btnSelector, getTextFn) {
    document.querySelectorAll(btnSelector).forEach(function (btn) {
      btn.addEventListener('click', function () {
        var text = (typeof getTextFn === 'function' ? getTextFn() : window.lastResultText) || '';
        if (!text) return;
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(text).then(function () {
            var old = btn.textContent;
            btn.textContent = '已复制';
            btn.disabled = true;
            setTimeout(function () { btn.textContent = old; btn.disabled = false; }, 1500);
          }).catch(function () { });
        } else {
          var ta = document.createElement('textarea');
          ta.value = text;
          ta.style.position = 'fixed';
          ta.style.opacity = '0';
          document.body.appendChild(ta);
          ta.select();
          try {
            document.execCommand('copy');
            btn.textContent = '已复制';
            setTimeout(function () { btn.textContent = '复制结果'; }, 1500);
          } catch (e) { }
          document.body.removeChild(ta);
        }
      });
    });
  };

  /** HTML 转义 */
  function escapeHtml(s) {
    if (s === undefined || s === null) return '';
    return String(s)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  /** 标准 Tab 切换（与现有页面一致） */
  window.setupTabs = function (tabListSelector, panelPrefix) {
    document.querySelectorAll(tabListSelector + ' button').forEach(function (btn) {
      btn.addEventListener('click', function () {
        var name = btn.getAttribute('data-tab');
        document.querySelectorAll(tabListSelector + ' button').forEach(function (b) {
          b.classList.toggle('active', b.getAttribute('data-tab') === name);
          b.setAttribute('aria-selected', b.getAttribute('data-tab') === name ? 'true' : 'false');
        });
        document.querySelectorAll('.tab-panel').forEach(function (panel) {
          panel.classList.toggle('active', panel.id === (panelPrefix || 'panel-') + name);
        });
      });
    });
  };


  /** 设置一键清空按钮 [data-clear-target="#selector"] */
  window.setupClearButtons = function () {
    document.querySelectorAll('[data-clear-target]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        var target = document.querySelector(btn.getAttribute('data-clear-target'));
        if (target) {
          target.value = '';
          target.focus();
        }
        var hintId = btn.getAttribute('data-clear-hint');
        if (hintId) {
          var hint = document.getElementById(hintId);
          if (hint) hint.textContent = '';
        }
      });
    });
  };
})();
