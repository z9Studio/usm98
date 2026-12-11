import { existsSync } from "node:fs";
import { fileURLToPath } from "node:url";
import type { Plugin } from "vite";

const PKG = "@tabler/icons-react";
const IMPORT_RE = /import\s+\{([^}]+)\}\s+from\s+["']@tabler\/icons-react["'];?/g;

/**
 * Rewrites `import { IconX } from "@tabler/icons-react"` into one import per icon
 * module, so dev mode doesn't load the ~5000-icon barrel (same idea as kora-os).
 * Only names whose module file exists are rewritten; everything else (aliases
 * like Icon123, helpers like createReactComponent) stays on the package entry.
 * `import type { ... }` is never touched. Returns null when nothing changes.
 */
export function rewriteTablerImports(code: string, iconExists: (name: string) => boolean): string | null {
  if (!code.includes(PKG)) return null;
  let changed = false;

  const out = code.replace(IMPORT_RE, (_match: string, specifiers: string) => {
    const direct: string[] = [];
    const rest: string[] = [];
    for (const spec of specifiers.split(",").map((s) => s.trim()).filter(Boolean)) {
      const [name, alias] = spec.split(/\s+as\s+/).map((s) => s.trim());
      if (!spec.startsWith("type ") && iconExists(name)) {
        direct.push(`import ${alias ?? name} from "${PKG}/icons/${name}";`);
      } else {
        rest.push(spec);
      }
    }
    if (direct.length === 0) return _match;
    changed = true;
    return [...direct, ...(rest.length ? [`import { ${rest.join(", ")} } from "${PKG}";`] : [])].join("\n");
  });

  return changed ? out : null;
}

export function tablerIconsPlugin(): Plugin {
  const iconsDir = fileURLToPath(new URL("./node_modules/@tabler/icons-react/dist/esm/icons/", import.meta.url));
  const iconExists = (name: string) => /^Icon\w+$/.test(name) && existsSync(`${iconsDir}${name}.mjs`);

  return {
    name: "tabler-icons-direct",
    enforce: "pre",
    transform(code, id) {
      if (id.includes("node_modules")) return null;
      const out = rewriteTablerImports(code, iconExists);
      return out === null ? null : { code: out, map: null };
    },
  };
}
