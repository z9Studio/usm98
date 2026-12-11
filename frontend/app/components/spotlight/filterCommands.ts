import type { SpotlightCommand } from "./spotlightTypes";

/** Lowercase, strip diacritics (incl. Vietnamese đ) so "cai dat" finds "Cài đặt". */
export function normalize(text: string): string {
  return text
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .replace(/đ/g, "d")
    .replace(/Đ/g, "D")
    .toLowerCase();
}

/**
 * Keeps commands where every query word appears in the title or keywords,
 * ranked: title starts with the query > title contains it > keyword-only.
 * Stable within a rank, so callers control the default order.
 */
export function filterCommands(commands: SpotlightCommand[], query: string): SpotlightCommand[] {
  const q = normalize(query.trim());
  if (!q) return commands;
  const words = q.split(/\s+/);

  const ranked: { cmd: SpotlightCommand; rank: number; index: number }[] = [];
  commands.forEach((cmd, index) => {
    const title = normalize(cmd.title);
    const haystack = `${title} ${normalize((cmd.keywords ?? []).join(" "))}`;
    if (!words.every((w) => haystack.includes(w))) return;
    const rank = title.startsWith(q) ? 0 : words.every((w) => title.includes(w)) ? 1 : 2;
    ranked.push({ cmd, rank, index });
  });

  return ranked.sort((a, b) => a.rank - b.rank || a.index - b.index).map((r) => r.cmd);
}
