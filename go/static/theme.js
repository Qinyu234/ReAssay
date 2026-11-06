// Minimal theme toggle. Default dark (user requires dark to avoid eye strain).
// Preference persisted in localStorage; click handler bound on DOMContentLoaded.
(function () {
  var KEY = 'reassay-theme';
  var root = document.documentElement;
  function current() { return root.getAttribute('data-theme') || 'dark'; }
  function paint(t) {
    root.setAttribute('data-theme', t);
    var b = document.getElementById('themeToggle');
    if (b) b.textContent = (t === 'dark') ? 'Light' : 'Dark';
  }
  // Apply stored / system preference (the inline head script may have run already;
  // this is the authoritative re-apply for when theme.js loads later).
  try {
    var stored = localStorage.getItem(KEY);
    if (stored === 'light' || stored === 'dark') paint(stored);
    else paint(window.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark');
  } catch (e) { paint('dark'); }

  document.addEventListener('DOMContentLoaded', function () {
    var b = document.getElementById('themeToggle');
    if (!b) return;
    b.addEventListener('click', function () {
      var next = (current() === 'dark') ? 'light' : 'dark';
      try { localStorage.setItem(KEY, next); } catch (e) {}
      paint(next);
    });
  });
})();
