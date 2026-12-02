// The documentation site is a static Astro build. Content lives in
// src/content; navigation is derived from that content and src/data.
import path from "node:path";
import { fileURLToPath } from "node:url";
import type { AstroIntegration, ShikiConfig } from "astro";
import { defineConfig } from "astro/config";
import sitemap from "@astrojs/sitemap";
import { createIndex, close } from "pagefind";

// Shiki keeps the raw fence meta on the transformer, so a title can become an
// attribute the stylesheet renders as the code card header.
const codeTitle: NonNullable<ShikiConfig["transformers"]>[number] = {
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
const pagefind: AstroIntegration = {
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
  integrations: [sitemap(), pagefind],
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
