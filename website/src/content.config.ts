import { defineCollection, z } from "astro:content";
import { glob } from "astro/loaders";

// One Markdown file per concept, not per exported symbol: a thin wrapper such
// as PrimaryButton lives on the Button page. The id is "<family>/<concept>",
// so the family never has to be repeated in the frontmatter; entries name the
// Go symbols the page covers and drive its old-address redirects.
const docs = defineCollection({
  loader: glob({ pattern: "**/*.md", base: "./src/content/docs" }),
  schema: z.object({
    title: z.string(),
    summary: z.string(),
    entries: z.array(z.string()).nonempty(),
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
