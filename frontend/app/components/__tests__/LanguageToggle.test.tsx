import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it } from "vitest";
import { LanguageToggle } from "@/components/LanguageToggle";
import { useI18nStore } from "@/context/I18nContext";

describe("LanguageToggle", () => {
  beforeEach(() => useI18nStore.setState(useI18nStore.getInitialState(), true));

  it("shows the active language and switches from the menu", async () => {
    render(<LanguageToggle />);
    const trigger = screen.getByRole("button", { name: "Select language" });
    expect(trigger).toHaveTextContent("EN");

    await userEvent.click(trigger);
    await userEvent.click(await screen.findByRole("menuitem", { name: /Tiếng Việt/ }));

    expect(useI18nStore.getState().locale).toBe("vi");
    expect(screen.getByRole("button", { name: "Chọn ngôn ngữ" })).toHaveTextContent("VI");
  });
});
