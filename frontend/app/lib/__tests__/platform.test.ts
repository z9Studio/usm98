import { describe, expect, it } from "vitest";
import { formatShortcut } from "@/lib/platform";

describe("formatShortcut", () => {
  it("uses macOS glyphs on mac", () => {
    expect(formatShortcut("Mod+K", "mac")).toBe("⌘K");
    expect(formatShortcut("Mod+Shift+Space", "mac")).toBe("⌘⇧Space");
    expect(formatShortcut("Mod+,", "mac")).toBe("⌘,");
  });

  it("spells out Ctrl/Shift elsewhere", () => {
    expect(formatShortcut("Mod+K", "windows")).toBe("Ctrl+K");
    expect(formatShortcut("Mod+Shift+Space", "windows")).toBe("Ctrl+Shift+Space");
    expect(formatShortcut("Mod+,", "linux")).toBe("Ctrl+,");
  });
});
