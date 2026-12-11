import { describe, expect, it } from "vitest";
import { acceleratorFromEvent, displayAccelerator } from "@/lib/accelerator";

const key = (init: KeyboardEventInit) => new KeyboardEvent("keydown", init);

describe("acceleratorFromEvent", () => {
  it("maps the platform command key to CmdOrCtrl", () => {
    expect(acceleratorFromEvent(key({ key: " ", code: "Space", metaKey: true, shiftKey: true }), "mac")).toBe("CmdOrCtrl+Shift+Space");
    expect(acceleratorFromEvent(key({ key: "k", code: "KeyK", ctrlKey: true }), "windows")).toBe("CmdOrCtrl+K");
  });

  it("keeps Ctrl distinct from ⌘ on macOS and supports Alt", () => {
    expect(acceleratorFromEvent(key({ key: "j", code: "KeyJ", ctrlKey: true, altKey: true }), "mac")).toBe("Ctrl+Alt+J");
  });

  it("uses the physical key so Alt/Shift symbols don't leak in", () => {
    expect(acceleratorFromEvent(key({ key: "∆", code: "KeyJ", altKey: true }), "mac")).toBe("Alt+J");
    expect(acceleratorFromEvent(key({ key: "!", code: "Digit1", ctrlKey: true, shiftKey: true }), "windows")).toBe("CmdOrCtrl+Shift+1");
    expect(acceleratorFromEvent(key({ key: "F5", code: "F5", altKey: true }), "windows")).toBe("Alt+F5");
  });

  it("needs a modifier and a non-modifier key", () => {
    expect(acceleratorFromEvent(key({ key: "k", code: "KeyK" }), "mac")).toBeNull();
    expect(acceleratorFromEvent(key({ key: "Shift", code: "ShiftLeft", shiftKey: true }), "mac")).toBeNull();
  });
});

describe("displayAccelerator", () => {
  it("renders per platform", () => {
    expect(displayAccelerator("CmdOrCtrl+Shift+Space", "mac")).toBe("⌘⇧Space");
    expect(displayAccelerator("CmdOrCtrl+Shift+Space", "windows")).toBe("Ctrl+Shift+Space");
    expect(displayAccelerator("Ctrl+Alt+J", "mac")).toBe("⌃⌥J");
  });
});
