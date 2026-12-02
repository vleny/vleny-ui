// The documentation site is a static Astro build. Content lives in
// src/content; navigation is derived from that content and src/data.
import { defineConfig } from "astro/config";
import sitemap from "@astrojs/sitemap";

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

export default defineConfig({
  site: "https://ui.vleny.com",
  trailingSlash: "always",
  build: {
    format: "directory",
  },
  integrations: [sitemap()],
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
