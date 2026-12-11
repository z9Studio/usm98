import { describe, expect, it } from "vitest";
import { filterCommands } from "@/components/spotlight/filterCommands";
import type { SpotlightCommand } from "@/components/spotlight/spotlightTypes";

const cmd = (id: string, title: string, keywords: string[] = []): SpotlightCommand => ({
  id,
  title,
  group: "Test",
  keywords,
  run: () => {},
});

const COMMANDS = [
  cmd("home", "Trang chủ", ["home", "dashboard"]),
  cmd("settings", "Cài đặt", ["settings", "preferences"]),
  cmd("dark", "Switch to Dark mode", ["theme", "appearance"]),
  cmd("darkly", "Open dark settings"),
];
const ids = (list: SpotlightCommand[]) => list.map((c) => c.id);

describe("filterCommands", () => {
  it("returns everything for an empty query", () => {
    expect(ids(filterCommands(COMMANDS, "  "))).toEqual(["home", "settings", "dark", "darkly"]);
  });

  it("ignores Vietnamese diacritics and case", () => {
    expect(ids(filterCommands(COMMANDS, "cai dat"))).toEqual(["settings"]);
    expect(ids(filterCommands(COMMANDS, "TRANG CHU"))).toEqual(["home"]);
  });

  it("matches keywords", () => {
    expect(ids(filterCommands(COMMANDS, "preferences"))).toEqual(["settings"]);
  });

  it("requires every word to match", () => {
    expect(ids(filterCommands(COMMANDS, "dark theme"))).toEqual(["dark"]);
  });

  it("ranks title-prefix matches first", () => {
    expect(ids(filterCommands(COMMANDS, "open"))).toEqual(["darkly"]);
    expect(ids(filterCommands(COMMANDS, "switch d"))).toEqual(["dark"]);
    expect(ids(filterCommands([cmd("b", "Open dark"), cmd("a", "Dark mode")], "dark"))).toEqual(["a", "b"]);
  });
});
