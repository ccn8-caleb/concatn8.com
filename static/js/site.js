// Theme switch and scroll reveal. No dependencies, ~1 KB.
(() => {
  const root = document.documentElement;

  // Theme: starts from the OS preference; a click stores an explicit choice.
  const btn = document.querySelector(".theme-switch");
  const media = matchMedia("(prefers-color-scheme: dark)");
  const isDark = () => (root.dataset.theme || (media.matches ? "dark" : "light")) === "dark";
  const sync = () => btn && btn.setAttribute("aria-checked", String(isDark()));
  let fadeTimer;
  btn?.addEventListener("click", () => {
    root.classList.add("theme-fade");
    clearTimeout(fadeTimer);
    fadeTimer = setTimeout(() => root.classList.remove("theme-fade"), 400);
    root.dataset.theme = isDark() ? "light" : "dark";
    try { localStorage.setItem("theme", root.dataset.theme); } catch {}
    sync();
  });
  media.addEventListener("change", sync);
  sync();

  // Language: the switch is plain links to the same page in each language;
  // clicking one also remembers the choice for the next visit.
  for (const a of document.querySelectorAll(".lang-switch a")) {
    a.addEventListener("click", () => {
      try { localStorage.setItem("lang", a.dataset.lang); } catch {}
    });
  }

  // Showcases: CloudFormation deploy replay and pipeline graphs.
  const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const onView = (el, fn) => {
    if (reduce || !("IntersectionObserver" in window)) return;
    const io = new IntersectionObserver((es) => {
      if (es.some((e) => e.isIntersecting)) { io.disconnect(); fn(); }
    }, { threshold: 0.3 });
    io.observe(el);
  };
  const mmss = (s) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, "0")}`;
  for (const cfn of document.querySelectorAll(".cfn")) {
    const dur = Number(cfn.dataset.duration);
    const nodes = [...cfn.querySelectorAll(".res")];
    const events = [...cfn.querySelectorAll(".ev")];
    const list = cfn.querySelector(".cfn-events");
    const clock = cfn.querySelector(".cfn-clock");
    const done = clock.textContent;
    const btn = cfn.querySelector(".cfn-play");
    const render = (t) => {
      for (const n of nodes) {
        const start = Number(n.dataset.start), end = Number(n.dataset.end);
        n.classList.toggle("wait", t < start);
        n.classList.toggle("busy", t >= start && t < end);
        n.classList.toggle("done", t >= end);
      }
      for (const ev of events) ev.hidden = Number(ev.dataset.t) > t;
      list.scrollTop = list.scrollHeight;
    };
    let raf;
    const play = () => {
      cancelAnimationFrame(raf);
      const speed = Math.max(dur / 9, 1); // the whole deploy in about 9 seconds
      const t0 = performance.now();
      cfn.classList.add("playing");
      const tick = (now) => {
        const t = Math.min(dur, ((now - t0) / 1000) * speed);
        render(t);
        clock.textContent = t < dur ? `CREATE_IN_PROGRESS · ${mmss(t)}` : done;
        if (t < dur) raf = requestAnimationFrame(tick);
        else cfn.classList.remove("playing");
      };
      raf = requestAnimationFrame(tick);
    };
    btn.hidden = false;
    btn.addEventListener("click", play);
    onView(cfn, play);

    const detail = cfn.querySelector(".cfn-detail");
    const select = (id) => {
      for (const d of detail.querySelectorAll(".cfn-res")) d.hidden = d.dataset.for !== id;
      detail.querySelector(".cfn-hint").hidden = true;
      for (const n of nodes) n.classList.toggle("sel", n.dataset.id === id);
      for (const p of cfn.querySelectorAll(".edges path")) {
        p.classList.toggle("hot", p.dataset.to === id || p.dataset.from === id);
      }
    };
    for (const n of nodes) {
      n.addEventListener("click", () => select(n.dataset.id));
      n.addEventListener("keydown", (e) => {
        if (e.key === "Enter" || e.key === " ") { e.preventDefault(); select(n.dataset.id); }
      });
    }
  }
  for (const pipe of document.querySelectorAll(".pipe")) {
    if (reduce || !("IntersectionObserver" in window)) continue;
    pipe.classList.add("armed"); // jobs wait, then appear column by column
    onView(pipe, () => pipe.classList.add("play"));
  }

  // Reveal: only sections that start below the fold, so nothing visible on
  // load ever blinks out. CSS skips the effect under prefers-reduced-motion.
  if (!("IntersectionObserver" in window) || matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  const io = new IntersectionObserver((entries) => {
    for (const e of entries) {
      if (e.isIntersecting) {
        e.target.classList.add("in");
        io.unobserve(e.target);
      }
    }
  }, { rootMargin: "0px 0px -8% 0px" });

  for (const s of document.querySelectorAll("main section:not(.hero)")) {
    if (s.parentElement.closest("section")) continue; // reveal outer sections only
    if (s.getBoundingClientRect().top < innerHeight) continue;
    s.querySelectorAll(".grid > *, .milestones > *").forEach((el, i) => {
      el.style.setProperty("--i", Math.min(i, 8));
    });
    s.classList.add("reveal");
    io.observe(s);
  }
})();
