// The site's only script: the back-to-top button on every page, and the topic and order controls on /writing/.
// Pages are complete without it.
(() => {
  const button = document.querySelector('.to-top');
  if (button) {
    // Shown once the reader has scrolled past 10% of the page's full height.
    const THRESHOLD = 0.1;
    const update = () => {
      const visible = window.scrollY > document.documentElement.scrollHeight * THRESHOLD;
      button.classList.toggle('visible', visible);
      button.tabIndex = visible ? 0 : -1;
      button.setAttribute('aria-hidden', String(!visible));
    };
    let frame = 0;
    const onScroll = () => {
      if (frame) return;
      frame = requestAnimationFrame(() => {
        frame = 0;
        update();
      });
    };
    update();
    window.addEventListener('scroll', onScroll, { passive: true });
    window.addEventListener('resize', onScroll, { passive: true });
    button.addEventListener('click', () => {
      const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      window.scrollTo({ top: 0, behavior: reduce ? 'auto' : 'smooth' });
      const main = document.getElementById('main');
      if (main) {
        main.setAttribute('tabindex', '-1');
        main.focus({ preventScroll: true });
        main.addEventListener('blur', () => main.removeAttribute('tabindex'), { once: true });
      }
    });
  }

  const controls = document.querySelector('[data-writing-controls]');
  const list = document.querySelector('[data-writing-list]');
  const count = document.querySelector('[data-count]');
  if (controls && list && count) {
    const items = [...list.children];
    const chips = [...controls.querySelectorAll('[data-topic]')];
    const order = controls.querySelector('[data-order]');
    let topic = '';
    let newestFirst = true;
    const render = () => {
      const shown = items.filter((li) => !topic || li.dataset.topic === topic);
      for (const li of items) li.hidden = !shown.includes(li);
      for (const li of newestFirst ? items : [...items].reverse()) list.appendChild(li);
      for (const chip of chips) chip.setAttribute('aria-pressed', String(chip.dataset.topic === topic));
      order.textContent = newestFirst ? 'Newest first' : 'Oldest first';
      count.textContent = `${shown.length} of ${items.length}`;
    };
    for (const chip of chips) chip.addEventListener('click', () => { topic = chip.dataset.topic; render(); });
    order.addEventListener('click', () => { newestFirst = !newestFirst; render(); });
  }
})();
