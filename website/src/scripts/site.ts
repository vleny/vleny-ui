/*
 * Vleny UI — site behaviour
 *
 * Progressive enhancement only: every page reads fully without JavaScript.
 * Adds the theme switch, copy buttons, code card headers, Pagefind search,
 * the catalog filter and the back-to-top button.
 */

(() => {
  "use strict";

  /* --------------------------------- theme --------------------------------- */

  const root = document.documentElement;
  const toggle = document.querySelector<HTMLButtonElement>("[data-theme-toggle]");

  function syncThemeLabel() {
    if (!toggle) return;
    const isDark = root.dataset.theme === "dark";
    const label = isDark ? "切换到亮色主题" : "切换到暗色主题";
    toggle.title = label;
    toggle.setAttribute("aria-label", label);
  }

  root.dataset.theme ??= matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  syncThemeLabel();

  toggle?.addEventListener("click", () => {
    const next = root.dataset.theme === "dark" ? "light" : "dark";
    root.dataset.theme = next;
    try {
      localStorage.setItem("vleny-theme", next);
    } catch {
      // A blocked storage still switches the current page.
    }
    syncThemeLabel();
  });

  /* ------------------------------- clipboard ------------------------------- */

  const live = document.createElement("p");
  live.className = "visually-hidden";
  live.setAttribute("aria-live", "polite");
  document.body.append(live);

  async function writeClipboard(text: string) {
    if (navigator.clipboard && window.isSecureContext) {
      try {
        await navigator.clipboard.writeText(text);
        return;
      } catch {
        // A denied clipboard permission takes the same path as an old browser.
      }
    }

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

  function copyIcon() {
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.setAttribute("fill", "none");
    svg.setAttribute("stroke", "currentColor");
    svg.setAttribute("stroke-width", "2");
    svg.setAttribute("stroke-linecap", "round");
    svg.setAttribute("stroke-linejoin", "round");
    svg.setAttribute("aria-hidden", "true");
    svg.classList.add("icon-copy");
    svg.innerHTML = '<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>';
    return svg;
  }

  function doneIcon() {
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.setAttribute("fill", "none");
    svg.setAttribute("stroke", "currentColor");
    svg.setAttribute("stroke-width", "2");
    svg.setAttribute("stroke-linecap", "round");
    svg.setAttribute("stroke-linejoin", "round");
    svg.setAttribute("aria-hidden", "true");
    svg.classList.add("icon-done");
    svg.innerHTML = '<path d="M20 6 9 17l-5-5"/>';
    return svg;
  }

  function copyButton(label = "复制代码") {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "copy";
    button.setAttribute("aria-label", label);
    button.title = "复制";
    button.append(copyIcon(), doneIcon());
    return button;
  }

  function targetFor(button: HTMLElement): HTMLElement | null {
    const selector = button.dataset.copy;
    if (selector) return document.querySelector<HTMLElement>(selector);
    return button.closest(".code-card")?.querySelector<HTMLElement>("pre code") ?? null;
  }

  function bindCopy(button: HTMLButtonElement) {
    const label = button.querySelector(".copy-text");
    const original = label?.textContent ?? "";
    let timer: number | undefined;

    button.addEventListener("click", async () => {
      const target = targetFor(button);
      if (!target) return;

      try {
        await writeClipboard((target.textContent ?? "").trim());
      } catch {
        live.textContent = "复制失败，请手动选择";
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

  for (const button of document.querySelectorAll<HTMLButtonElement>("[data-copy]")) {
    bindCopy(button);
  }

  /* ------------------------------ code cards ------------------------------- */

  // Markdown emits a bare pre; a title in the fence meta is enough to rebuild
  // the card header the hand-written pages used to spell out.
  for (const pre of document.querySelectorAll<HTMLPreElement>("pre.astro-code[data-title]")) {
    if (pre.closest(".code-card")) continue;

    const card = document.createElement("div");
    card.className = "code-card";

    const head = document.createElement("div");
    head.className = "code-head";
    const file = document.createElement("span");
    file.className = "file";
    file.textContent = pre.dataset.title ?? "";
    const button = copyButton();
    bindCopy(button);
    head.append(file, button);

    const body = document.createElement("div");
    body.className = "code-body";

    pre.replaceWith(card);
    body.append(pre);
    card.append(head, body);
  }

  /* --------------------------------- search -------------------------------- */

  const dialog = document.querySelector<HTMLDialogElement>("#search-dialog");
  const input = document.querySelector<HTMLInputElement>("#search-input");
  const status = document.querySelector<HTMLElement>("#search-status");
  const results = document.querySelector<HTMLUListElement>("#search-results");

  type Pagefind = {
    options: (options: Record<string, unknown>) => Promise<void>;
    search: (query: string) => Promise<{
      results: Array<{ data: () => Promise<SearchResult> }>;
    }>;
  };

  type SearchResult = {
    url: string;
    excerpt: string;
    meta: { title?: string };
  };

  let pagefind: Promise<Pagefind | null> | undefined;

  function loadPagefind(): Promise<Pagefind | null> {
    pagefind ??= import(/* @vite-ignore */ "/pagefind/pagefind.js")
      .then(async (module: Pagefind) => {
        await module.options({ excerptLength: 24 });
        return module;
      })
      .catch(() => null);
    return pagefind;
  }

  function openSearch() {
    if (!dialog || !input) return;
    if (!dialog.open) dialog.showModal();
    input.focus();
    input.select();
    void loadPagefind();
  }

  for (const trigger of document.querySelectorAll("[data-search-open]")) {
    trigger.addEventListener("click", openSearch);
  }

  for (const closer of document.querySelectorAll("[data-search-close]")) {
    closer.addEventListener("click", () => dialog?.close());
  }

  // The dialog fills the viewport and the card is `.search-panel` inside it,
  // so a tap outside the card has the dialog itself as its target. Esc closes
  // a modal dialog already; this is the pointer path for touch screens.
  const panel = dialog?.querySelector(".search-panel");
  dialog?.addEventListener("click", (event) => {
    if (!panel?.contains(event.target as Node)) dialog.close();
  });

  document.addEventListener("keydown", (event) => {
    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
      event.preventDefault();
      openSearch();
    }
  });

  function renderResults(items: SearchResult[], query: string) {
    if (!results || !status) return;
    results.replaceChildren();

    if (query === "") {
      status.textContent = "输入组件名、参数或说明开始搜索。";
      return;
    }

    if (items.length === 0) {
      status.textContent = `没有匹配“${query}”的结果。`;
      return;
    }

    status.textContent = `${items.length} 项结果`;

    for (const item of items) {
      const entry = document.createElement("li");
      const link = document.createElement("a");
      link.className = "search-result";
      link.href = item.url;

      const title = document.createElement("strong");
      title.textContent = (item.meta.title ?? item.url).replace(/\s+—\s+Vleny UI.*$/, "");
      const path = document.createElement("span");
      path.className = "search-url";
      path.textContent = item.url;
      const excerpt = document.createElement("p");
      excerpt.innerHTML = item.excerpt;

      link.append(title, path, excerpt);
      entry.append(link);
      results.append(entry);
    }
  }

  let searchTimer: number | undefined;

  input?.addEventListener("input", () => {
    const query = input.value.trim();
    window.clearTimeout(searchTimer);
    searchTimer = window.setTimeout(async () => {
      const module = await loadPagefind();
      if (!module) {
        if (status) status.textContent = "搜索索引尚未生成；请在构建后的站点中使用。";
        return;
      }
      if (query === "") {
        renderResults([], "");
        return;
      }
      const found = await module.search(query);
      const items = await Promise.all(found.results.slice(0, 10).map((result) => result.data()));
      renderResults(items, query);
    }, 120);
  });

  input?.addEventListener("keydown", (event) => {
    if (!results) return;
    const links = Array.from(results.querySelectorAll<HTMLAnchorElement>("a"));
    if (links.length === 0) return;
    const index = links.indexOf(document.activeElement as HTMLAnchorElement);
    if (event.key === "ArrowDown") {
      event.preventDefault();
      links[Math.min(index + 1, links.length - 1)].focus();
    } else if (event.key === "ArrowUp") {
      event.preventDefault();
      links[Math.max(index - 1, 0)].focus();
    }
  });

  dialog?.addEventListener("close", () => {
    if (status) status.textContent = "";
    results?.replaceChildren();
  });

  /* -------------------------------- catalog -------------------------------- */

  const filter = document.querySelector<HTMLInputElement>("#catalog-search");

  if (filter) {
    const entries = Array.from(document.querySelectorAll<HTMLElement>(".entry"));
    const families = Array.from(document.querySelectorAll<HTMLElement>(".family"));
    const count = document.querySelector<HTMLElement>("#catalog-count");
    const empty = document.querySelector<HTMLElement>("#catalog-empty");
    // Cards answer the first screen; a query filters them alongside the list,
    // so a family with no matching card row still shows its list entries.
    const cards = Array.from(document.querySelectorAll<HTMLElement>(".family-card"));
    // List rows and card rows both point at a page, and one page can match
    // through either, so hits are counted as unique pages: the counter keeps
    // the same scale as the unfiltered total.
    const pageOf = (link: HTMLAnchorElement | null) => (link ? link.href.split("#")[0] : null);
    const text = entries.map((entry) => entry.textContent?.toLowerCase() ?? "");
    const entryPages = entries.map((entry) => pageOf(entry.querySelector<HTMLAnchorElement>("a[href]")));
    const rowPages = cards.map((card) =>
      Array.from(card.querySelectorAll<HTMLElement>(".family-card-picks tr")).map((row) =>
        pageOf(row.querySelector<HTMLAnchorElement>("a[href]")),
      ),
    );
    const total = new Set(
      [...entryPages, ...rowPages.flat()].filter((page): page is string => page !== null),
    ).size;

    const apply = () => {
      const query = filter.value.trim().toLowerCase();
      const hits = new Set<string>();

      entries.forEach((entry, index) => {
        const match = query === "" || text[index].includes(query);
        entry.hidden = !match;
        const page = entryPages[index];
        if (match && page) hits.add(page);
      });

      for (const family of families) {
        family.hidden = family.querySelector(".entry:not([hidden])") === null;
      }

      cards.forEach((card, index) => {
        const rows = Array.from(card.querySelectorAll<HTMLElement>(".family-card-picks tr"));
        let any = false;
        rows.forEach((row, rowIndex) => {
          const match = query === "" || (row.textContent ?? "").toLowerCase().includes(query);
          row.hidden = !match;
          any = any || match;
          const page = rowPages[index][rowIndex];
          if (match && page) hits.add(page);
        });
        card.hidden = !any;
      });

      // Jump links point at the family card, but a query can leave only the
      // family's list visible; send the link there instead of at a hidden card.
      for (const link of document.querySelectorAll<HTMLAnchorElement>(".family-jump a, .catalog-side .side-link")) {
        const original = link.dataset.href ?? link.getAttribute("href") ?? "";
        link.dataset.href = original;
        const hash = original.split("#")[1];
        if (!hash) continue;
        const target = document.getElementById(hash);
        if (!target) continue;
        link.setAttribute("href", original);
        if (!target.matches(".family-card")) {
          link.hidden = target.hidden;
          continue;
        }
        const list = document.querySelector<HTMLElement>(`.family[id="${target.id}-list"]`);
        if (!target.hidden) {
          link.hidden = false;
        } else if (list && !list.hidden) {
          link.setAttribute("href", `#${list.id}`);
          link.hidden = false;
        } else {
          link.hidden = true;
        }
      }

      const shown = hits.size;
      if (count) count.textContent = query === "" ? `共 ${total} 项` : `显示 ${shown} / ${total}`;
      empty?.classList.toggle("is-visible", shown === 0);
    };

    apply();
    filter.addEventListener("input", apply);
    filter.addEventListener("keydown", (event) => {
      if (event.key === "Escape") {
        filter.value = "";
        apply();
      }
    });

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
      filter.focus();
      filter.select();
    });
  }

  /* --------------------------------- to top -------------------------------- */

  const toTop = document.querySelector<HTMLButtonElement>(".to-top");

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
})();
