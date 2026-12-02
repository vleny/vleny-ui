// The documentation site is a static Astro build. Content lives in
// src/content; navigation is derived from that content and src/data.
import { writeFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig } from "astro/config";
import sitemap from "@astrojs/sitemap";
import { createIndex, close } from "pagefind";
import { legacyRedirects } from "./src/data/legacy-redirects.mjs";

// Concept pages replaced one page per symbol; the old address for each symbol
// is served as a 301 to the page covering it. The list is checked in because
// the old slugs no longer exist in the content collection.
const redirects = {
  name: "legacy-redirects",
  hooks: {
    "astro:build:done": async ({ dir, logger }) => {
      if (legacyRedirects.length === 0) return;
      await writeFile(new URL("_redirects", dir), legacyRedirects.join("\n") + "\n");
      logger.info(`wrote ${legacyRedirects.length} legacy redirects`);
    },
  },
};

// Shiki keeps the raw fence meta on the transformer, so a title can become an
// attribute the stylesheet renders as the code card header.
const codeTitle = {
  name: "code-title",
  pre(node) {
    const raw = this.options.meta?.__raw ?? "";
    const match = raw.match(/title="([^"]*)"/);
    if (match) node.properties["data-title"] = match[1];
  },
};

// The search index is a build step of `astro build`, not a separate command:
// whatever runs the build also ships the index, so a site can never go out
// without search.
const pagefind = {
  name: "pagefind",
  hooks: {
    "astro:build:done": async ({ dir, logger }) => {
      const outDir = fileURLToPath(dir);
      try {
        const { index, errors: createErrors } = await createIndex();
        if (!index) {
          throw new Error(`Pagefind could not create an index: ${createErrors.join("; ")}`);
        }

        const { page_count, errors: addErrors } = await index.addDirectory({ path: outDir });
        if (addErrors.length > 0) {
          throw new Error(`Pagefind could not index the pages: ${addErrors.join("; ")}`);
        }

        const { outputPath, errors: writeErrors } = await index.writeFiles({
          outputPath: path.join(outDir, "pagefind"),
        });
        if (writeErrors.length > 0) {
          throw new Error(`Pagefind could not write the index: ${writeErrors.join("; ")}`);
        }

        logger.info(`Pagefind indexed ${page_count} pages into ${outputPath}`);
      } finally {
        await close();
      }
    },
  },
};

export default defineConfig({
  site: "https://ui.vleny.com",
  trailingSlash: "always",
  build: {
    format: "directory",
  },
  integrations: [sitemap(), redirects, pagefind],
  markdown: {
    shikiConfig: {
      themes: {
        light: "github-light",
        dark: "github-dark",
      },
      transformers: [codeTitle],
    },
  },
});
