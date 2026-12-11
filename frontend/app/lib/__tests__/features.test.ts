import { describe, expect, it } from "vitest";
import flags from "@features";
import { isEnabled } from "@/lib/features";

describe("features", () => {
  it("reads the same features.json the Go binary embeds", () => {
    for (const [name, on] of Object.entries(flags)) {
      expect(isEnabled(name as keyof typeof flags)).toBe(on);
    }
  });
});
