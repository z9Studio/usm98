/**
 * Browser transport to the headless server (internal/web): calls go to
 * POST /api/rpc, events arrive over one shared Server-Sent Events stream.
 * Authentication is the HttpOnly session cookie set by the sign-in page.
 */

/** Calls a backend method ("<service>.<Method>"); rejects with the server's message. */
export async function rpc<T>(method: string, ...args: unknown[]): Promise<T> {
  const res = await fetch("/api/rpc", {
    method: "POST",
    credentials: "same-origin",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ method, args }),
  });
  if (res.status === 401) {
    window.location.assign("/login");
    throw new Error("Signed out");
  }
  const body: unknown = await res.json().catch(() => undefined);
  if (!res.ok) {
    const message = (body as { error?: string } | undefined)?.error;
    throw new Error(message || `${method} failed (${res.status})`);
  }
  return body as T;
}

let stream: EventSource | null = null;
let subscribers = 0;

/** Listens to a server event; returns unsubscribe. The stream closes with the last listener. */
export function onServerEvent<T>(name: string, cb: (data: T) => void): () => void {
  stream ??= new EventSource("/api/events");
  const es = stream;
  subscribers++;
  const handler = (e: MessageEvent<string>) => {
    try {
      cb(JSON.parse(e.data) as T);
    } catch {
      // malformed frame: ignore, the next event will carry full state
    }
  };
  es.addEventListener(name, handler as EventListener);
  let active = true;
  return () => {
    if (!active) return;
    active = false;
    es.removeEventListener(name, handler as EventListener);
    if (--subscribers === 0) {
      es.close();
      stream = null;
    }
  };
}
