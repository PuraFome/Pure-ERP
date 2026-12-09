(() => {
  const themeSelect = document.getElementById('docs-theme');
  const languageSelect = document.getElementById('docs-language');
  const allowedThemes = new Set(['system', 'light', 'dark']);
  const shots = [...document.querySelectorAll('.docs-shot')];
  const systemDark = window.matchMedia('(prefers-color-scheme: dark)');
  const setShotTheme = (shot, theme) => {
    const image = shot.querySelector('img');
    if (!image) return;
    image.src = theme === 'dark' ? shot.dataset.darkSrc : shot.dataset.lightSrc;
    for (const button of shot.querySelectorAll('[data-shot-theme]')) {
      button.setAttribute('aria-pressed', String(button.dataset.shotTheme === theme));
    }
  };
  const syncShots = (theme) => {
    const resolved = theme === 'system' ? (systemDark.matches ? 'dark' : 'light') : theme;
    for (const shot of shots) if (shot.dataset.manualTheme !== 'true') setShotTheme(shot, resolved);
  };
  for (const shot of shots) {
    for (const button of shot.querySelectorAll('[data-shot-theme]')) {
      button.addEventListener('click', () => {
        shot.dataset.manualTheme = 'true';
        setShotTheme(shot, button.dataset.shotTheme);
      });
    }
  }
  systemDark.addEventListener('change', () => syncShots(themeSelect?.value ?? 'system'));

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
      syncShots(selectedTheme);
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
