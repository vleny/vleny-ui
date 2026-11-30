/*
 * Vleny UI — site behaviour
 *
 * Progressive enhancement only: every page reads fully without JavaScript.
 * This file adds copy buttons, catalog filtering, the current section in the
 * sidebar, Go syntax highlighting, a back-to-top button and the footer year.
 * No dependencies, no build step.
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

  // Documentation code cards get a copy button without repeating its markup
  // in every example. A page without JavaScript still shows the code.
  function copyButton() {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "copy";
    button.setAttribute("aria-label", "复制代码");
    button.title = "复制";
    button.innerHTML = `
      <svg class="icon-copy" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">
        <rect width="14" height="14" x="8" y="8" rx="2" ry="2"/>
        <path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>
      </svg>
      <svg class="icon-done" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">
        <path d="M20 6 9 17l-5-5"/>
      </svg>`;
    return button;
  }

  for (const head of document.querySelectorAll(".doc-code .code-head")) {
    if (!head.querySelector(".copy")) head.append(copyButton());
  }

  for (const button of document.querySelectorAll("[data-copy], .doc-code .copy")) {
    const label = button.querySelector(".copy-text");
    const original = label ? label.textContent : "";
    let timer;

    button.addEventListener("click", async () => {
      const selector = button.dataset.copy;
      const target = selector
        ? document.querySelector(selector)
        : button.closest(".code-card")?.querySelector("pre code");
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

  /* ------------------------------- highlight ------------------------------- */

  // A small Go highlighter for documentation examples. It runs on the text
  // content, so the static HTML is already complete and escaped; without this
  // script the same code is still readable, just uncoloured.
  const goTokens =
    /(\/\/[^\n]*|\/\*[\s\S]*?\*\/)|(`[^`]*`|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')|\b(package|import|func|var|const|type|struct|interface|map|chan|go|defer|return|if|else|for|range|switch|case|default|select|break|continue|fallthrough|goto|nil|true|false|iota)\b|\b(\d+(?:\.\d+)?)\b|([A-Z][A-Za-z0-9_]*)(?=\s*\()/g;

  function highlightGo(code) {
    const source = code.textContent;
    if (!source) return;

    const fragment = document.createDocumentFragment();
    let last = 0;
    let match;

    while ((match = goTokens.exec(source)) !== null) {
      if (match.index > last) {
        fragment.append(document.createTextNode(source.slice(last, match.index)));
      }

      const span = document.createElement("span");
      if (match[1]) span.className = "tok-c";
      else if (match[2]) span.className = "tok-s";
      else if (match[3]) span.className = "tok-k";
      else if (match[4]) span.className = "tok-n";
      else span.className = "tok-f";
      span.textContent = match[0];
      fragment.append(span);
      last = goTokens.lastIndex;
    }

    if (last < source.length) {
      fragment.append(document.createTextNode(source.slice(last)));
    }
    code.replaceChildren(fragment);
  }

  for (const code of document.querySelectorAll("code.language-go")) {
    highlightGo(code);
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

      // Keep the family navigation honest while a filter is active. Links to
      // other pages have no hash and are left alone.
      for (const link of document.querySelectorAll(".side-link, .family-jump a")) {
        if (!link.hash) continue;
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

  /* ---------------------------- old anchor links ---------------------------- */

  // A family page used to hold every component as an in-page section, so old
  // links look like buttons.html#splitbutton. Send them to the component page
  // when this family has one under that id.
  const legacyId = window.location.hash.slice(1);

  if (legacyId !== "") {
    for (const link of document.querySelectorAll(".docs-main .entry-name")) {
      if (link.getAttribute("href").endsWith(`/${legacyId}.html`)) {
        window.location.replace(link.href);
        break;
      }
    }
  }

  /* ------------------------------ sidebar state ------------------------------ */

  const sideLinks = Array.from(document.querySelectorAll(".side-link")).filter(
    (link) => link.hash.length > 1,
  );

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

  /* ---------------------------------- to top -------------------------------- */

  const toTop = document.querySelector(".to-top");

  if (toTop) {
    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");

    const sync = () => {
      toTop.hidden = window.scrollY < 600;
    };

    sync();
    window.addEventListener("scroll", sync, { passive: true });
    toTop.addEventListener("click", () => {
      window.scrollTo({ top: 0, behavior: reduced.matches ? "auto" : "smooth" });
    });
  }

  /* ---------------------------------- year ---------------------------------- */

  for (const year of document.querySelectorAll("[data-year]")) {
    year.textContent = String(new Date().getFullYear());
  }
})();
