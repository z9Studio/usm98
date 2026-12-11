import { act, renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { useI18n, useI18nStore } from "@/context/I18nContext";

describe("useI18n", () => {
  beforeEach(() => {
    localStorage.clear();
    useI18nStore.setState(useI18nStore.getInitialState(), true);
  });

  it("returns the source text in English", () => {
    const { result } = renderHook(() => useI18n());

    expect(result.current.locale).toBe("en");
    expect(result.current.t("Settings")).toBe("Settings");
  });

  it("translates after switching to Vietnamese", () => {
    const { result } = renderHook(() => useI18n());

    act(() => result.current.setLocale("vi"));

    expect(result.current.t("Settings")).toBe("Cài đặt");
    expect(document.documentElement.lang).toBe("vi");
  });

  it("falls back to the source text when a key is untranslated", () => {
    useI18nStore.getState().setLocale("vi");

    expect(useI18nStore.getState().t("No such key")).toBe("No such key");
  });

  it("remembers the chosen locale across restarts", () => {
    useI18nStore.getState().setLocale("vi");

    expect(localStorage.getItem("app.locale")).toContain('"vi"');
  });

  it("falls back to English when a saved locale is no longer supported", async () => {
    localStorage.setItem("app.locale", JSON.stringify({ state: { locale: "fr" }, version: 0 }));

    await useI18nStore.persist.rehydrate();

    expect(useI18nStore.getState().locale).toBe("en");
    expect(useI18nStore.getState().t("Settings")).toBe("Settings");
  });
});

