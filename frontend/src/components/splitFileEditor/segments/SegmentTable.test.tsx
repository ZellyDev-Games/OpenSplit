import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it } from "vitest";

import { useSegmentEditor } from "../../../hooks/splitFileEditor/useSegmentEditor";
import SegmentPayload from "../../../models/segmentPayload";
import SegmentTable from "./SegmentTable";

function Editor({ initial }: { initial: SegmentPayload[] }) {
    const editor = useSegmentEditor(initial);
    const [showMilliseconds, setShowMilliseconds] = useState(false);
    return (
        <SegmentTable
            {...editor}
            showMilliseconds={showMilliseconds}
            setShowMilliseconds={setShowMilliseconds}
            onAddSegment={editor.addSegment}
            onDeleteSegment={editor.deleteSegment}
            onUpdateSegment={editor.updateSegment}
        />
    );
}

describe("editing comparison times", () => {
    it("starts blank, accepts multi-digit input, and clears a time without restoring zeroes", () => {
        render(<Editor initial={[]} />);
        fireEvent.click(screen.getByText("Add Segment"));
        const fields = screen.getAllByPlaceholderText("SS");
        for (const field of fields) expect(field).toHaveValue("");
        fireEvent.change(fields[0], { target: { value: "1" } });
        fireEvent.change(fields[0], { target: { value: "12" } });
        fireEvent.blur(fields[0]);
        expect(fields[0]).toHaveValue("12");
        fireEvent.change(fields[0], { target: { value: "" } });
        fireEvent.blur(fields[0]);
        for (const field of screen.getAllByPlaceholderText(/^(H|MM|SS|cc)$/)) expect(field).toHaveValue("");
    });

    it("shows live parent totals and stores cumulative edits as durations", () => {
        const group = new SegmentPayload({
            children: [
                new SegmentPayload({ average: 10000 }),
                new SegmentPayload({ average: 5000, pb: 4000, gold: 3000 }),
            ],
        });
        render(<Editor initial={[group]} />);
        expect(screen.getByText("15.00")).toBeInTheDocument();
        fireEvent.click(screen.getByText("Show Cumulative Times"));
        const fields = screen.getAllByPlaceholderText("SS");
        expect(fields).toHaveLength(6);
        expect(fields[3]).toHaveValue("15");
        fireEvent.change(fields[3], { target: { value: "18" } });
        fireEvent.blur(fields[3]);
        expect(screen.getByText("18.00")).toBeInTheDocument();
        fireEvent.click(screen.getByText("Show Segment Times"));
        expect(fields[3]).toHaveValue("8");
        expect(fields[4]).toHaveValue("4");
        expect(fields[5]).toHaveValue("3");
    });

    it("preserves hidden precision when changing seconds and accepts three fractional digits", () => {
        render(<Editor initial={[new SegmentPayload({ pb: 1057 })]} />);
        const seconds = screen.getAllByPlaceholderText("SS")[1];
        fireEvent.change(seconds, { target: { value: "2" } });
        fireEvent.blur(seconds);
        fireEvent.click(screen.getByLabelText("Show milliseconds"));
        const fraction = screen.getAllByPlaceholderText("mmm")[1];
        expect(fraction).toHaveValue("057");
        for (const value of ["0", "01", "012"]) fireEvent.change(fraction, { target: { value } });
        fireEvent.blur(fraction);
        expect(fraction).toHaveValue("012");
    });
});
