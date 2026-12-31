import { act, render, screen } from "@testing-library/react";
import { Events, Window } from "@wailsio/runtime";
import { expect, it, vi } from "vitest";

import App, { AppView } from "./App";

vi.mock("@bindings/skin/service", () => ({
    GetSkinAddress: vi.fn().mockResolvedValue("/skin.css"),
}));

it("requests the initial view and applies the Wails window settings before displaying it", async () => {
    const { unmount } = render(<App />);
    expect(Events.Emit).toHaveBeenCalledWith("ui:ready");

    const listener = vi.mocked(Events.On).mock.calls.find(([name]) => name === "ui:model")?.[1];
    expect(listener).toBeDefined();

    await act(async () => {
        await listener!({
            name: "ui:model",
            data: {
                view: AppView.Welcome,
                window: { width: 320, height: 580, positioned: true, x: 42, y: 24, resizable: false },
            },
        });
    });

    expect(Window.SetSize).toHaveBeenCalledWith(320, 580);
    expect(Window.SetPosition).toHaveBeenCalledWith(42, 24);
    expect(Window.SetMinSize).toHaveBeenLastCalledWith(320, 580);
    expect(Window.SetMaxSize).toHaveBeenLastCalledWith(320, 580);
    expect(screen.getByRole("button", { name: "Load Split File" })).toBeInTheDocument();
    unmount();
});
