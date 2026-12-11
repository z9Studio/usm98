import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { SpotlightPalette } from "@/components/spotlight/SpotlightPalette";
import type { SpotlightCommand } from "@/components/spotlight/spotlightTypes";

vi.mock("@/context/wailsBridge", () => ({ wailsBridge: { platform: () => "mac" as const,} }));

const run = { home: vi.fn(), settings: vi.fn(), toggle: vi.fn() };
const commands = (darkOn = false): SpotlightCommand[] => [
  { id: "home", group: "Go to", title: "Home", description: "Start page", run: run.home },
  { id: "settings", group: "Go to", title: "Settings", keywords: ["preferences"], run: run.settings },
  {
    id: "dark",
    group: "Appearance",
    title: "Dark mode",
    toggle: { checked: darkOn, onToggle: run.toggle },
    run: () => run.toggle(!darkOn),
  },
];
const host = { navigate: vi.fn(), close: vi.fn() };

function renderPalette(list = commands()) {
  render(<SpotlightPalette host={host} commands={list} title="Demo Spotlight" />);
  return screen.getByRole("combobox");
}
const selected = () => screen.getByRole("option", { selected: true });

describe("SpotlightPalette", () => {
  beforeEach(() => vi.clearAllMocks());

  it("focuses the search box and lists commands under their groups", () => {
    const input = renderPalette();

    expect(input).toHaveFocus();
    expect(screen.getAllByRole("option")).toHaveLength(3);
    expect(within(screen.getByRole("listbox")).getByText("Appearance")).toBeInTheDocument();
    expect(selected()).toHaveTextContent("Home");
    expect(selected()).toHaveTextContent("Start page");
  });

  it("filters as you type and highlights the match", async () => {
    const input = renderPalette();

    await userEvent.type(input, "sett");

    expect(screen.getAllByRole("option")).toHaveLength(1);
    expect(selected().querySelector("mark")).toHaveTextContent("Sett");
  });

  it("moves the selection with arrow keys, wrapping around", async () => {
    const input = renderPalette();

    await userEvent.type(input, "{ArrowDown}{ArrowDown}");
    expect(selected()).toHaveTextContent("Dark mode");
    await userEvent.type(input, "{ArrowDown}");
    expect(selected()).toHaveTextContent("Home");
    await userEvent.type(input, "{ArrowUp}");
    expect(selected()).toHaveTextContent("Dark mode");
  });

  it("runs the selected command on Enter, then closes", async () => {
    const input = renderPalette();

    await userEvent.type(input, "{ArrowDown}{Enter}");

    expect(run.settings).toHaveBeenCalled();
    await waitFor(() => expect(host.close).toHaveBeenCalled());
  });

  it("flips a toggle without closing the palette", async () => {
    const input = renderPalette();

    await userEvent.type(input, "dark{Enter}");
    expect(run.toggle).toHaveBeenCalledWith(true);

    await userEvent.click(screen.getByRole("switch", { name: "Dark mode" }));
    expect(run.toggle).toHaveBeenCalledTimes(2);
    expect(host.close).not.toHaveBeenCalled();
  });

  it("filters by category chip, with counts", async () => {
    renderPalette();

    expect(screen.getByRole("button", { name: "All 3" })).toHaveAttribute("aria-pressed", "true");
    await userEvent.click(screen.getByRole("button", { name: "Appearance 1" }));

    expect(screen.getAllByRole("option")).toHaveLength(1);
    expect(selected()).toHaveTextContent("Dark mode");
  });

  it("clears the query with the clear button", async () => {
    const input = renderPalette();
    await userEvent.type(input, "zzz");

    await userEvent.click(screen.getByRole("button", { name: "Clear search" }));

    expect(input).toHaveValue("");
    expect(screen.getAllByRole("option")).toHaveLength(3);
  });

  it("shows the result count and title in the footer", async () => {
    const input = renderPalette();
    expect(screen.getByText("3 results")).toBeInTheDocument();
    expect(screen.getByText("Demo Spotlight")).toBeInTheDocument();

    await userEvent.type(input, "home");
    expect(screen.getByText("1 result")).toBeInTheDocument();
  });

  it("runs a command on click", async () => {
    renderPalette();

    await userEvent.click(screen.getByRole("option", { name: /Settings/ }));

    expect(run.settings).toHaveBeenCalled();
  });

  it("closes on Escape", async () => {
    const input = renderPalette();

    await userEvent.type(input, "{Escape}");

    expect(host.close).toHaveBeenCalled();
  });

  it("shows an empty state naming the query", async () => {
    const input = renderPalette();

    await userEvent.type(input, "zzz");

    expect(screen.queryAllByRole("option")).toHaveLength(0);
    expect(screen.getByText(/No results found for/)).toHaveTextContent("“zzz”");
  });
});
