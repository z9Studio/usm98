import { VI_DICT } from "./vi";

export type Locale = "en" | "vi";

export const LOCALE_OPTIONS: { value: Locale; label: string; badge: string }[] = [
  { value: "en", label: "English", badge: "EN" },
  { value: "vi", label: "Tiếng Việt", badge: "VI" },
];

/** English is the source language, so it has no dictionary. */
const DICTIONARIES: Record<Exclude<Locale, "en">, Record<string, string>> = { vi: VI_DICT };

export function isLocale(value: unknown): value is Locale {
  return LOCALE_OPTIONS.some((o) => o.value === value);
}

export function translate(text: string, locale: Locale): string {
  if (locale === "en") return text;
  // Defensive lookup: a bad locale must degrade to English, never crash rendering.
  return (DICTIONARIES as Record<string, Record<string, string> | undefined>)[locale]?.[text] ?? text;
}
