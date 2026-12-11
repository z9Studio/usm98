import { useEffect } from "react";
import { wailsBridge } from "@/context/wailsBridge";

const EXTERNAL_PROTOCOLS = new Set(["http:", "https:", "mailto:", "tel:"]);

/**
 * A desktop window has no back button: following an external <a href> would
 * replace the whole app UI. Intercept those clicks and open them in the
 * system browser / mail client instead.
 */
export function ExternalLinkGuard() {
  useEffect(() => {
    const onClick = (event: MouseEvent) => {
      const anchor = (event.target as Element | null)?.closest?.("a[href]");
      if (!(anchor instanceof HTMLAnchorElement)) return;

      const url = new URL(anchor.href, window.location.href);
      if (!EXTERNAL_PROTOCOLS.has(url.protocol) || url.origin === window.location.origin) return;

      event.preventDefault();
      wailsBridge.openExternal(url.href).catch((err: unknown) => console.error("openExternal failed", err));
    };

    document.addEventListener("click", onClick, true);
    return () => document.removeEventListener("click", onClick, true);
  }, []);

  return null;
}
