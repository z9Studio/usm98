/**
 * Where the UI runs: inside the Wails desktop app, or in a plain browser
 * served by the headless server (cmd/server). Same checks Wails' runtime uses
 * to find its native message channel.
 */
export function isDesktop(): boolean {
  if (typeof window === "undefined") return false;
  const w = window as unknown as {
    chrome?: { webview?: { postMessage?: unknown } };
    webkit?: { messageHandlers?: { external?: { postMessage?: unknown } } };
  };
  return Boolean(w.chrome?.webview?.postMessage || w.webkit?.messageHandlers?.external?.postMessage);
}
