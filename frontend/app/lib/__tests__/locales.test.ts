import { describe, expect, it } from "vitest";
import { isLocale, translate } from "@/lib/locales";

describe("translate", () => {
  it("never throws for an unknown locale", () => {
    expect(translate("Settings", "fr" as never)).toBe("Settings");
  });

  it("translates known keys", () => {
    expect(translate("Settings", "vi")).toBe("Cài đặt");
  });
});

describe("isLocale", () => {
  it("accepts only supported locales", () => {
    expect(isLocale("vi")).toBe(true);
    expect(isLocale("fr")).toBe(false);
    expect(isLocale(undefined)).toBe(false);
  });
});
