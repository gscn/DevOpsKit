/**
 * 深色/浅色主题切换，持久化到 localStorage
 */
(function () {
  var STORAGE_KEY = 'devops_kit_theme';
  var LIGHT = 'light';
  var DARK = 'dark';

  function getStored() {
    try {
      return localStorage.getItem(STORAGE_KEY);
    } catch (e) {
      return null;
    }
  }

  function setStored(theme) {
    try {
      if (theme) localStorage.setItem(STORAGE_KEY, theme);
      else localStorage.removeItem(STORAGE_KEY);
    } catch (e) { }
  }

  function apply(theme) {
    var root = document.documentElement;
    if (theme === LIGHT) {
      root.setAttribute('data-theme', LIGHT);
    } else {
      root.removeAttribute('data-theme');
    }
    return theme || DARK;
  }

  function current() {
    var t = document.documentElement.getAttribute('data-theme');
    return t === LIGHT ? LIGHT : DARK;
  }

  function updateThemeToggle() {
    var checkbox = document.getElementById('themeToggle');
    if (!checkbox) return;
    checkbox.checked = (current() === LIGHT);
  }

  function toggle() {
    var next = current() === DARK ? LIGHT : DARK;
    apply(next);
    setStored(next);
    updateThemeToggle();
    return next;
  }

  function init() {
    var saved = getStored();
    if (saved === LIGHT || saved === DARK) {
      apply(saved);
    }
    updateThemeToggle();
    var checkbox = document.getElementById('themeToggle');
    if (checkbox) {
      checkbox.addEventListener('change', function () {
        var next = checkbox.checked ? LIGHT : DARK;
        apply(next);
        setStored(next);
      });
    }
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }

  window.themeToggle = toggle;
  window.themeCurrent = current;
})();
