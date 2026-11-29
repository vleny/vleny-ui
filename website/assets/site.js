/*
 * Vleny UI — site behaviour
 *
 * Progressive enhancement only: both pages read fully without JavaScript.
 * This file adds copy buttons, catalog filtering, the current family in the
 * sidebar, and the footer year. No dependencies, no build step.
 */

(() => {
  "use strict";

  /* ------------------------------- clipboard ------------------------------- */

  // A small announcement region, so a copy is not silent to screen readers.
  const live = document.createElement("p");
  live.className = "visually-hidden";
  live.setAttribute("aria-live", "polite");
  document.body.append(live);

  async function writeClipboard(text) {
    if (navigator.clipboard && window.isSecureContext) {
      try {
        await navigator.clipboard.writeText(text);
        return;
      } catch {
        // A denied clipboard permission takes the same path as an old browser.
      }
    }

    // Fallback for file:// previews, denied permission and older browsers.
    const helper = document.createElement("textarea");
    helper.className = "clipboard-helper";
    helper.value = text;
    helper.setAttribute("readonly", "");
    document.body.append(helper);
    helper.select();
    const copied = document.execCommand("copy");
    helper.remove();
    if (!copied) throw new Error("copy failed");
  }

  for (const button of document.querySelectorAll("[data-copy]")) {
    const label = button.querySelector(".copy-text");
    const original = label ? label.textContent : "";
    let timer;

    button.addEventListener("click", async () => {
      const target = document.querySelector(button.dataset.copy);
      if (!target) return;

      try {
        await writeClipboard(target.textContent.trim());
      } catch {
        live.textContent = "复制失败，请手动选择";
        if (label) {
          label.textContent = "复制失败";
          window.setTimeout(() => {
            label.textContent = original;
          }, 1600);
        }
        return;
      }

      button.classList.add("is-copied");
      if (label) label.textContent = "已复制";
      live.textContent = "已复制到剪贴板";

      window.clearTimeout(timer);
      timer = window.setTimeout(() => {
        button.classList.remove("is-copied");
        if (label) label.textContent = original;
        live.textContent = "";
      }, 1600);
    });
  }

  /* -------------------------------- catalog -------------------------------- */

  const search = document.getElementById("catalog-search");

  if (search) {
    const entries = Array.from(document.querySelectorAll(".entry"));
    const families = Array.from(document.querySelectorAll(".family"));
    const count = document.getElementById("catalog-count");
    const empty = document.getElementById("catalog-empty");
    const text = entries.map((entry) => entry.textContent.toLowerCase());
    const total = entries.length;

    const apply = () => {
      const query = search.value.trim().toLowerCase();
      let shown = 0;

      entries.forEach((entry, index) => {
        const match = query === "" || text[index].includes(query);
        entry.hidden = !match;
        if (match) shown += 1;
      });

      for (const family of families) {
        family.hidden = family.querySelector(".entry:not([hidden])") === null;
      }

      // Keep the family navigation honest while a filter is active.
      for (const link of document.querySelectorAll(".side-link, .family-jump a")) {
        const target = document.querySelector(link.hash);
        if (target === null || !target.classList.contains("family")) continue;
        link.hidden = target.hidden;
        if (target.hidden) {
          link.classList.remove("is-active");
          link.removeAttribute("aria-current");
        }
      }

      count.textContent = query === "" ? `${total} 项` : `显示 ${shown} / ${total}`;
      empty.classList.toggle("is-visible", shown === 0);
    };

    apply();
    search.addEventListener("input", apply);
    search.addEventListener("keydown", (event) => {
      if (event.key === "Escape") {
        search.value = "";
        apply();
      }
    });

    // "/" focuses the filter, the way most documentation sites behave.
    document.addEventListener("keydown", (event) => {
      if (event.key !== "/" || event.ctrlKey || event.metaKey || event.altKey) return;
      const target = event.target;
      if (target instanceof HTMLElement) {
        const typing =
          target.tagName === "INPUT" ||
          target.tagName === "TEXTAREA" ||
          target.isContentEditable;
        if (typing) return;
      }
      event.preventDefault();
      search.focus();
      search.select();
    });
  }

  /* ------------------------------ sidebar state ------------------------------ */

  const sideLinks = Array.from(document.querySelectorAll(".side-link"));

  if (sideLinks.length > 0 && "IntersectionObserver" in window) {
    const sections = sideLinks
      .map((link) => document.getElementById(link.hash.slice(1)))
      .filter((section) => section !== null);
    const visible = new Set();

    const observer = new IntersectionObserver(
      (records) => {
        for (const record of records) {
          if (record.isIntersecting) visible.add(record.target.id);
          else visible.delete(record.target.id);
        }

        const active = sections.find((section) => visible.has(section.id));

        for (const link of sideLinks) {
          const isActive = active !== undefined && link.hash === `#${active.id}`;
          link.classList.toggle("is-active", isActive);
          if (isActive) link.setAttribute("aria-current", "true");
          else link.removeAttribute("aria-current");
        }
      },
      { rootMargin: "-88px 0px -65% 0px" },
    );

    for (const section of sections) observer.observe(section);
  }

  /* ---------------------------------- year ---------------------------------- */

  for (const year of document.querySelectorAll("[data-year]")) {
    year.textContent = String(new Date().getFullYear());
  }
})();
