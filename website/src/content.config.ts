import { defineCollection, z } from "astro:content";
import { glob } from "astro/loaders";

// One Markdown file per component. The id is "<family>/<component>", so the
// family never has to be repeated in the frontmatter.
const docs = defineCollection({
  loader: glob({ pattern: "**/*.md", base: "./src/content/docs" }),
  schema: z.object({
    title: z.string(),
    summary: z.string(),
    kind: z.string(),
    order: z.number().int().nonnegative(),
    source: z.string().url().optional(),
    api: z.string().url().optional(),
  }),
});

// Family intros keep the editorial prose; order and names live in
// src/data/families.ts so the sidebar has one source for the family list.
const families = defineCollection({
  loader: glob({ pattern: "**/*.md", base: "./src/content/families" }),
  schema: ({ image }) =>
    z.object({
      preview: image(),
      previewAlt: z.string(),
      previewCaption: z.string(),
      leadHtml: z.string(),
      noteHtml: z.string(),
    }),
});

export const collections = { docs, families };
