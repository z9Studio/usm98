import { describe, expect, it } from "vitest";
import { rewriteTablerImports } from "../vite.tabler";

// Only these icon files "exist" in this fake package.
const exists = (name: string) => ["IconHome", "IconSettings", "IconNumber123"].includes(name);

describe("rewriteTablerImports", () => {
  it("imports each icon from its own module", () => {
    const out = rewriteTablerImports(`import { IconHome, IconSettings as Gear } from "@tabler/icons-react";`, exists);

    expect(out).toBe(
      `import IconHome from "@tabler/icons-react/icons/IconHome";\n` +
        `import Gear from "@tabler/icons-react/icons/IconSettings";`,
    );
  });

  it("keeps non-icon and alias exports on the package entry", () => {
    const out = rewriteTablerImports(
      `import { IconHome, createReactComponent, Icon123 } from "@tabler/icons-react";`,
      exists,
    );

    expect(out).toBe(
      `import IconHome from "@tabler/icons-react/icons/IconHome";\n` +
        `import { createReactComponent, Icon123 } from "@tabler/icons-react";`,
    );
  });

  it("leaves type-only imports untouched", () => {
    const code = `import type { IconProps } from "@tabler/icons-react";`;

    expect(rewriteTablerImports(code, exists)).toBeNull();
  });

  it("returns null when there is nothing to rewrite", () => {
    expect(rewriteTablerImports(`import { useState } from "react";`, exists)).toBeNull();
  });
});
