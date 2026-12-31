import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it } from "vitest";

import SegmentPayload from "../../models/segmentPayload";
import VariableSelector from "./metadata/VariableSelector";
import SegmentNameCell from "./segments/cells/SegmentNameCell";
import { SelectedVariable } from "./types/variables";

function NameEditor() {
    const [segment, setSegment] = useState(() => new SegmentPayload());
    return (
        <table>
            <tbody>
                <tr>
                    <SegmentNameCell segment={segment} depth={0} onUpdate={(_, update) => setSegment(update)} />
                </tr>
            </tbody>
        </table>
    );
}

function Variables() {
    const [selected, setSelected] = useState<Record<string, SelectedVariable>>({});
    const variables = Array.from({ length: 6 }, (_, index) => ({
        id: String(index),
        name: `Name ${index}`,
        options: [{ id: "a", label: "A" }],
    }));

    return <VariableSelector variables={variables} selectedVariables={selected} setSelectedVariables={setSelected} />;
}

describe("split editor fields", () => {
    it("allows wrapping while keeping segment names on one line in the split file", () => {
        render(<NameEditor />);
        const field = screen.getByRole("textbox", { name: "Segment name" });
        const name = "A long segment name ".repeat(10);
        fireEvent.change(field, { target: { value: name + "first\nsecond" } });
        expect(field).toHaveValue(name + "first second");
        expect(field).toHaveProperty("wrap", "soft");
    });

    it("labels each dropdown and keeps its selection independent", () => {
        render(<Variables />);
        expect(screen.getByRole("group", { name: "Variables" })).toBeInTheDocument();
        const last = screen.getByRole("combobox", { name: "Name 5" });
        fireEvent.change(last, { target: { value: "a" } });
        expect(last).toHaveValue("a");
        expect(screen.getByRole("combobox", { name: "Name 0" })).toHaveValue("");
    });
});
