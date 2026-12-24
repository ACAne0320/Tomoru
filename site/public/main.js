(() => {
  const t = JSON.parse(document.getElementById('strings').textContent);

  const ua = navigator.userAgent;
  const plat = (navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || '';
  const offer = (os, label) => {
    document.querySelectorAll('[data-platform]').forEach((el) => { el.textContent = label; });
    document.querySelectorAll('[data-download]').forEach((a) => { a.href = `/download/${os}`; });
    document.querySelectorAll('[data-alt]').forEach((p) => {
      p.querySelectorAll('[data-from]').forEach((a) => { a.href = `/download/${os}?from=${a.dataset.from}`; });
      p.hidden = false;
    });
  };
  const arm = { windows: ['windows-arm64', t.forWindowsArm], linux: ['linux-arm64', t.forLinuxArm] };
  let os = '';
  if (/iPhone|iPad|Android/i.test(ua)) os = '';
  else if (/Mac/i.test(plat) || /Macintosh/.test(ua)) os = 'mac', offer(os, t.forMac);
  else if (/Win/i.test(plat) || /Windows/.test(ua)) os = 'windows', offer(os, t.forWindows);
  else if (/Linux/i.test(plat) || /Linux/.test(ua)) os = 'linux', offer(os, t.forLinux);
  if (os === 'linux' && /aarch64|arm64/i.test(`${navigator.platform} ${ua}`)) offer(...arm.linux);
  if (arm[os] && navigator.userAgentData && navigator.userAgentData.getHighEntropyValues) {
    navigator.userAgentData.getHighEntropyValues(['architecture'])
      .then(({ architecture }) => { if (architecture === 'arm') offer(...arm[os]); })
      .catch(() => {});
  }

  document.querySelectorAll('[data-copy]').forEach((btn) => {
    const code = btn.parentElement.querySelector('code');
    const text = btn.querySelector('span');
    const idle = text.textContent;
    let timer;
    btn.addEventListener('click', async () => {
      try {
        await navigator.clipboard.writeText(code.textContent);
      } catch {
        getSelection().selectAllChildren(code);
        return;
      }
      btn.classList.add('done');
      text.textContent = t.copied;
      clearTimeout(timer);
      timer = setTimeout(() => { btn.classList.remove('done'); text.textContent = idle; }, 2000);
    });
  });

  const stars = document.querySelector('[data-stars]');
  if (stars) {
    fetch('/stars')
      .then((res) => (res.ok ? res.json() : Promise.reject(res.status)))
      .then(({ count }) => {
        const lang = document.documentElement.lang;
        stars.textContent = new Intl.NumberFormat(lang, { notation: 'compact', maximumFractionDigits: 1 }).format(count);
        stars.parentElement.setAttribute('aria-label', t.githubStars.replace('{n}', count.toLocaleString(lang)));
      })
      .catch(() => stars.remove());
  }

  const still = matchMedia('(prefers-reduced-motion: reduce)');
  const menu = document.querySelector('.lang-menu');
  if (menu) {
    const list = menu.querySelector('ul');
    const hover = matchMedia('(hover: hover) and (pointer: fine)');
    let shutting = null;
    let inside = false;
    let timer;
    const summary = menu.querySelector('summary');
    const close = () => {
      clearTimeout(timer);
      if (!menu.open || shutting) return;
      if (still.matches) { menu.open = false; return; }
      const anim = list.animate([{ clipPath: 'inset(0)' }, { clipPath: 'inset(0 0 100% 0)' }], { duration: 160, easing: 'ease-in', fill: 'forwards' });
      shutting = anim;
      anim.finished.then(() => {
        if (shutting !== anim) return;
        shutting = null;
        menu.open = false;
        anim.cancel();
      }, () => {});
    };
    const reopen = () => {
      shutting?.cancel();
      shutting = null;
    };
    menu.addEventListener('pointerenter', (e) => {
      if (e.pointerType !== 'mouse' || !hover.matches) return;
      inside = true;
      clearTimeout(timer);
      reopen();
      menu.open = true;
    });
    menu.addEventListener('pointerleave', (e) => {
      if (e.pointerType !== 'mouse' || !hover.matches) return;
      inside = false;
      timer = setTimeout(close, 200);
    });
    summary.addEventListener('click', (e) => {
      if (!menu.open) return;
      e.preventDefault();
      if (shutting) reopen();
      else if (!inside || e.detail === 0) close();
    });
    menu.addEventListener('focusout', (e) => { if (!inside && !menu.contains(e.relatedTarget)) close(); });
    document.addEventListener('click', (e) => { if (!menu.contains(e.target)) close(); });
    document.addEventListener('keydown', (e) => {
      if (e.key !== 'Escape' || !menu.open) return;
      if (menu.contains(document.activeElement)) summary.focus();
      close();
    });
    let switching = false;
    menu.addEventListener('click', (e) => {
      const link = e.target.closest('a[hreflang]');
      if (!link || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
      document.cookie = `lang=${link.hreflang}; path=/; max-age=31536000; samesite=lax`;
      if (!link.hasAttribute('aria-current')) switching = true;
    });
    addEventListener('pageswap', (e) => { if (!switching) e.viewTransition?.skipTransition(); switching = false; });
  }

  const reveal = document.querySelectorAll('.section-head, .tile, .feature-copy, .feature-stage, .use, .card, .steps li, .start-stage, .mascot-grid');
  const seen = new IntersectionObserver((entries) => {
    entries.filter((e) => e.isIntersecting).forEach((e, i) => {
      e.target.style.setProperty('--d', `${Math.min(i, 7) * 40}ms`);
      e.target.addEventListener('transitionend', () => e.target.style.removeProperty('--d'), { once: true });
      e.target.classList.add('in-view');
      seen.unobserve(e.target);
    });
  }, { rootMargin: '0px 0px -8% 0px', threshold: 0.12 });
  reveal.forEach((el) => { el.classList.add('rv'); seen.observe(el); });

  const play = new IntersectionObserver((entries) => {
    for (const e of entries) e.target.classList.toggle('playing', e.isIntersecting);
  }, { threshold: 0.2 });
  document.querySelectorAll('[data-anim]').forEach((el) => play.observe(el));
})();
