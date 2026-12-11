import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { onServerEvent, rpc } from "@/context/webTransport";

function jsonResponse(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

describe("rpc", () => {
  beforeEach(() => vi.stubGlobal("fetch", vi.fn()));
  afterEach(() => vi.unstubAllGlobals());

  it("POSTs the method and arguments and returns the decoded result", async () => {
    vi.mocked(fetch).mockResolvedValue(jsonResponse(200, { theme: "dark" }));

    await expect(rpc("settings.Update", { theme: "dark" })).resolves.toEqual({ theme: "dark" });

    const [url, init] = vi.mocked(fetch).mock.calls[0];
    expect(url).toBe("/api/rpc");
    expect(init?.method).toBe("POST");
    expect(JSON.parse(init?.body as string)).toEqual({ method: "settings.Update", args: [{ theme: "dark" }] });
  });

  it("rejects with the server's error message", async () => {
    vi.mocked(fetch).mockResolvedValue(jsonResponse(500, { error: "invalid theme" }));

    await expect(rpc("settings.Update", {})).rejects.toThrow("invalid theme");
  });

  it("sends the browser to the sign-in page when the session is gone", async () => {
    const assign = vi.fn();
    vi.stubGlobal("location", { ...window.location, assign });
    vi.mocked(fetch).mockResolvedValue(jsonResponse(401, { error: "unauthorized" }));

    await expect(rpc("settings.Get")).rejects.toThrow();
    expect(assign).toHaveBeenCalledWith("/login");
  });
});

class FakeEventSource {
  static instances: FakeEventSource[] = [];
  listeners = new Map<string, Set<(e: MessageEvent) => void>>();
  closed = false;
  constructor(public url: string) {
    FakeEventSource.instances.push(this);
  }
  addEventListener(name: string, cb: (e: MessageEvent) => void) {
    if (!this.listeners.has(name)) this.listeners.set(name, new Set());
    this.listeners.get(name)!.add(cb);
  }
  removeEventListener(name: string, cb: (e: MessageEvent) => void) {
    this.listeners.get(name)?.delete(cb);
  }
  close() {
    this.closed = true;
  }
  emit(name: string, data: unknown) {
    this.listeners.get(name)?.forEach((cb) => cb(new MessageEvent(name, { data: JSON.stringify(data) })));
  }
}

describe("onServerEvent", () => {
  beforeEach(() => {
    FakeEventSource.instances = [];
    vi.stubGlobal("EventSource", FakeEventSource);
  });
  afterEach(() => vi.unstubAllGlobals());

  it("shares one stream, delivers parsed payloads, and closes after the last unsubscribe", () => {
    const a = vi.fn();
    const b = vi.fn();
    const offA = onServerEvent("settings:changed", a);
    const offB = onServerEvent("update:available", b);

    expect(FakeEventSource.instances).toHaveLength(1);
    const es = FakeEventSource.instances[0];
    expect(es.url).toBe("/api/events");

    es.emit("settings:changed", { theme: "dark" });
    expect(a).toHaveBeenCalledWith({ theme: "dark" });
    expect(b).not.toHaveBeenCalled();

    offA();
    expect(es.closed).toBe(false);
    offB();
    expect(es.closed).toBe(true);
  });
});
