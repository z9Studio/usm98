import { useCallback } from "react";
import { create } from "zustand";
import { persist } from "zustand/middleware";
import { STORAGE_KEYS } from "@/lib/storageKeys";
import { isLocale, translate, type Locale } from "@/lib/locales";

interface I18nState {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: (text: string) => string;
}

export const useI18nStore = create<I18nState>()(
  persist(
    (set, get) => ({
      locale: "en",
      setLocale: (locale) => {
        set({ locale });
        document.documentElement.lang = locale;
      },
      t: (text) => translate(text, get().locale),
    }),
    {
      name: STORAGE_KEYS.locale,
      partialize: (s) => ({ locale: s.locale }),
      // localStorage may hold a locale this build no longer ships: fall back to English.
      merge: (persisted, current) => {
        const locale = (persisted as { locale?: unknown } | undefined)?.locale;
        return { ...current, locale: isLocale(locale) ? locale : current.locale };
      },
      onRehydrateStorage: () => (state) => {
        if (state) document.documentElement.lang = state.locale;
      },
    },
  ),
);

/** Re-renders only when the locale changes. */
export function useI18n() {
  const locale = useI18nStore((s) => s.locale);
  const setLocale = useI18nStore((s) => s.setLocale);
  const t = useCallback((text: string) => translate(text, locale), [locale]);
  return { locale, setLocale, t };
}
