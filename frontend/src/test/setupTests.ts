import "@testing-library/jest-dom";

import { vi } from "vitest";

vi.mock("@wailsio/runtime", () => ({
    Call: { ByID: vi.fn() },
    Events: { On: vi.fn(() => vi.fn()), Emit: vi.fn() },
    Window: {
        Center: vi.fn(),
        Position: vi.fn().mockResolvedValue({ x: 0, y: 0 }),
        Size: vi.fn().mockResolvedValue({ width: 320, height: 580 }),
        SetPosition: vi.fn(),
        SetSize: vi.fn(),
        SetMinSize: vi.fn(),
        SetMaxSize: vi.fn(),
    },
}));
