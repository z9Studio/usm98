import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { SectionErrorBoundary } from "@/components/SectionErrorBoundary";
import { useI18nStore } from "@/context/I18nContext";

let shouldThrow = true;
function Flaky() {
  if (shouldThrow) throw new Error("kaboom");
  return <p>recovered</p>;
}

describe("SectionErrorBoundary", () => {
  beforeEach(() => {
    shouldThrow = true;
    useI18nStore.setState(useI18nStore.getInitialState(), true);
    vi.spyOn(console, "error").mockImplementation(() => {}); // React logs caught errors
  });
  afterEach(() => vi.restoreAllMocks());

  it("contains a crash to its section and shows the error", () => {
    render(
      <>
        <nav>sidebar</nav>
        <SectionErrorBoundary>
          <Flaky />
        </SectionErrorBoundary>
      </>,
    );

    expect(screen.getByText("sidebar")).toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent("kaboom");
  });

  it("retries on demand", async () => {
    render(
      <SectionErrorBoundary>
        <Flaky />
      </SectionErrorBoundary>,
    );

    shouldThrow = false;
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));

    expect(screen.getByText("recovered")).toBeInTheDocument();
  });

  it("resets when the reset key changes (e.g. navigation)", () => {
    function Harness() {
      const [key, setKey] = useState("a");
      return (
        <>
          <button onClick={() => setKey("b")}>navigate</button>
          <SectionErrorBoundary resetKey={key}>
            <Flaky />
          </SectionErrorBoundary>
        </>
      );
    }
    render(<Harness />);

    shouldThrow = false;
    act(() => screen.getByText("navigate").click());

    expect(screen.getByText("recovered")).toBeInTheDocument();
  });

  it("translates its fallback when the language changes", () => {
    render(
      <SectionErrorBoundary>
        <Flaky />
      </SectionErrorBoundary>,
    );

    act(() => useI18nStore.getState().setLocale("vi"));

    expect(screen.getByRole("button", { name: "Thử lại" })).toBeInTheDocument();
  });
});
