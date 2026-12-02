import { getCollection, type CollectionEntry } from "astro:content";

export type Doc = CollectionEntry<"docs">;

export function splitId(id: string): { family: string; component: string } {
  const [family, ...rest] = id.split("/");
  return { family, component: rest.join("/") };
}

// One page per concept, grouped by family and sorted by the explicit order in
// the frontmatter. The sidebar, the catalogs and llms.txt read this one map.
export async function docsByFamily(): Promise<Map<string, Doc[]>> {
  const docs = await getCollection("docs");
  const groups = new Map<string, Doc[]>();
  for (const doc of docs) {
    const { family } = splitId(doc.id);
    const list = groups.get(family) ?? [];
    list.push(doc);
    groups.set(family, list);
  }
  for (const list of groups.values()) {
    list.sort((a, b) => a.data.order - b.data.order);
  }
  return groups;
}

export function componentURL(family: string, component: string): string {
  return `/components/${family}/${component}/`;
}

export function familyURL(family: string): string {
  return `/components/${family}/`;
}

export function siblings(list: Doc[], id: string): { prev?: Doc; next?: Doc } {
  const index = list.findIndex((doc) => doc.id === id);
  if (index === -1) return {};
  return {
    prev: index > 0 ? list[index - 1] : undefined,
    next: index + 1 < list.length ? list[index + 1] : undefined,
  };
}

export function entriesLine(doc: Doc): string {
  return doc.data.entries.join(" · ");
}

// The id Markdown gives a heading, so the entry list can link into the page.
export function slugify(text: string): string {
  return text
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s-]/gu, "")
    .trim()
    .replace(/\s+/g, "-");
}
