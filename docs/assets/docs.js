(() => {
  const themeSelect = document.getElementById('docs-theme');
  const languageSelect = document.getElementById('docs-language');
  const allowedThemes = new Set(['system', 'light', 'dark']);

  if (themeSelect) {
    let initialTheme = 'system';
    try {
      const savedTheme = window.localStorage.getItem('pure-erp.docs-theme');
      if (savedTheme && allowedThemes.has(savedTheme)) initialTheme = savedTheme;
    } catch {
      // The system preference remains available when browser storage is disabled.
    }

    const applyTheme = (theme) => {
      const selectedTheme = allowedThemes.has(theme) ? theme : 'system';
      document.documentElement.dataset.docTheme = selectedTheme;
      themeSelect.value = selectedTheme;
      try {
        window.localStorage.setItem('pure-erp.docs-theme', selectedTheme);
      } catch {
        // Theme selection still applies for the current page.
      }
    };

    applyTheme(initialTheme);
    themeSelect.addEventListener('change', () => applyTheme(themeSelect.value));
  }

  if (languageSelect) {
    languageSelect.addEventListener('change', () => {
      const destination = languageSelect.value;
      if (destination) window.location.assign(destination);
    });
  }
})();
