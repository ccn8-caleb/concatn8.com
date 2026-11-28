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
