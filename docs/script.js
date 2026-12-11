/* CHEST docs — small interface behaviors: mobile rail, install ports,
   copy buttons, anchor scrolling, and manual index tracking. */

(function () {
  'use strict';

  document.addEventListener('DOMContentLoaded', function () {
    initLucide();
    initNavToggle();
    initInstallTabs();
    initCopyButtons();
    initAnchorScroll();
    initSidebarTracking();
  });

  function initLucide() {
    if (window.lucide && typeof window.lucide.createIcons === 'function') {
      window.lucide.createIcons();
    }
  }

  function initNavToggle() {
    var toggle = document.getElementById('nav-toggle');
    var links = document.getElementById('site-nav');
    if (!toggle || !links) return;

    function setOpen(open) {
      links.classList.toggle('is-open', open);
      toggle.setAttribute('aria-expanded', String(open));
      toggle.setAttribute('aria-label', open ? 'Close navigation' : 'Open navigation');
    }

    toggle.addEventListener('click', function () {
      setOpen(!links.classList.contains('is-open'));
    });
    links.addEventListener('click', function (event) {
      if (event.target.closest('a')) setOpen(false);
    });
    document.addEventListener('keydown', function (event) {
      if (event.key === 'Escape') setOpen(false);
    });
  }

  function initInstallTabs() {
    var tabs = document.querySelectorAll('.install-tab-btn');
    var command = document.getElementById('install-cmd-text');
    var caption = document.getElementById('install-caption-text');
    var prompt = document.getElementById('install-prompt-symbol');
    var copy = document.getElementById('install-copy-btn');
    if (!tabs.length || !command) return;

    var presets = {
      go: {
        symbol: '$',
        command: 'go install github.com/Aswanidev-vs/chest/cmd/chest@latest',
        caption: 'Requires Go 1.22 or newer. Compiles into $(go env GOBIN) or $(go env GOPATH)/bin.'
      },
      unix: {
        symbol: '$',
        command: 'curl -sSL https://raw.githubusercontent.com/Aswanidev-vs/chest/main/install.sh | bash',
        caption: 'Automated installer for Linux and macOS: checks Go, builds the binary, and reports PATH.'
      },
      win: {
        symbol: '>',
        command: 'irm https://raw.githubusercontent.com/Aswanidev-vs/chest/main/install.ps1 | iex',
        caption: 'Automated PowerShell installer for Windows 10/11 and PowerShell 7+.'
      }
    };

    tabs.forEach(function (tab) {
      tab.addEventListener('click', function () {
        var preset = presets[tab.getAttribute('data-tab')];
        if (!preset) return;

        tabs.forEach(function (other) {
          other.classList.remove('active');
          other.setAttribute('aria-selected', 'false');
        });
        tab.classList.add('active');
        tab.setAttribute('aria-selected', 'true');

        command.textContent = preset.command;
        if (caption) caption.textContent = preset.caption;
        if (prompt) prompt.textContent = preset.symbol;
        if (copy) copy.setAttribute('data-copy', preset.command);
      });
    });
  }

  function initCopyButtons() {
    document.querySelectorAll('[data-copy-btn]').forEach(function (button) {
      button.addEventListener('click', function () {
        var text = button.getAttribute('data-copy');
        if (!text) {
          var wrapper = button.closest('.code-block-wrapper');
          var code = wrapper && wrapper.querySelector('code, pre');
          if (code) text = code.innerText.replace(/^[>$]\s+/gm, '').trim();
        }
        if (!text) return;

        writeClipboard(text).then(function () {
          var original = button.innerHTML;
          button.classList.add('copied');
          button.innerHTML = '<i data-lucide="check"></i><span>Copied</span>';
          initLucide();
          window.setTimeout(function () {
            button.classList.remove('copied');
            button.innerHTML = original;
            initLucide();
          }, 1600);
        });
      });
    });
  }

  function writeClipboard(text) {
    if (navigator.clipboard && window.isSecureContext) {
      return navigator.clipboard.writeText(text);
    }
    return new Promise(function (resolve, reject) {
      var area = document.createElement('textarea');
      area.value = text;
      area.setAttribute('readonly', '');
      area.style.position = 'fixed';
      area.style.opacity = '0';
      document.body.appendChild(area);
      area.select();
      var ok = document.execCommand('copy');
      document.body.removeChild(area);
      if (ok) resolve();
      else reject(new Error('copy failed'));
    });
  }

  function initAnchorScroll() {
    document.querySelectorAll('a[href^="#"]').forEach(function (link) {
      link.addEventListener('click', function (event) {
        var id = link.getAttribute('href').slice(1);
        var target = id && document.getElementById(id);
        if (!target) return;
        event.preventDefault();
        var top = target.getBoundingClientRect().top + window.scrollY - 88;
        window.scrollTo({ top: top, behavior: 'smooth' });
      });
    });
  }

  function initSidebarTracking() {
    var links = document.querySelectorAll('.docs-nav-link[href^="#"]');
    if (!links.length) return;

    var targets = [];
    links.forEach(function (link) {
      var element = document.getElementById(link.getAttribute('href').slice(1));
      if (element) targets.push({ element: element, link: link });
    });

    function track() {
      var line = window.scrollY + 120;
      var active = null;
      targets.forEach(function (target) {
        if (target.element.getBoundingClientRect().top + window.scrollY <= line) {
          active = target.link;
        }
      });
      links.forEach(function (link) { link.classList.remove('is-active'); });
      if (active) active.classList.add('is-active');
    }

    window.addEventListener('scroll', track, { passive: true });
    track();
  }
})();
