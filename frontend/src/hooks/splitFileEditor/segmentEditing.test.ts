import { describe, expect, it } from "vitest";

import SegmentPayload from "../../models/segmentPayload";
import { groupIntoPreviousSibling, ungroupToTopLevel } from "./segmentGroup";
import { moveSegmentDown, moveSegmentUp } from "./segmentMove";
import { updateSegmentRecursive } from "./segmentUpdate";

function makeSegments() {
    return [
        new SegmentPayload({
            id: "group",
            children: [new SegmentPayload({ id: "first" }), new SegmentPayload({ id: "second" })],
        }),
        new SegmentPayload({ id: "last" }),
    ];
}

describe("segment editing", () => {
    it("shares unchanged branches across nested edits and removals", () => {
        const original = makeSegments();
        const edited = updateSegmentRecursive(original, "second", (segment) => ({ ...segment, name: "New" }));

        expect(edited[0].children[1].name).toBe("New");
        expect(original[0].children[1].name).toBe("");
        expect(edited[0].children[0]).toBe(original[0].children[0]);
        expect(edited[1]).toBe(original[1]);

        const removed = updateSegmentRecursive(edited, "second", () => null);
        expect(removed[0].children).toEqual([original[0].children[0]]);
        expect(edited[0].children).toHaveLength(2);
        expect(removed[1]).toBe(original[1]);
    });

    it("moves siblings without recreating them or changing the original order", () => {
        const original = makeSegments();
        const [first, second] = original[0].children;
        const moved = moveSegmentUp(original, "second");

        expect(moved[0].children[0]).toBe(second);
        expect(moved[0].children[1]).toBe(first);
        expect(moved[1]).toBe(original[1]);
        expect(original[0].children[0]).toBe(first);
        expect(moveSegmentDown(moved, "second")).toEqual(original);
        expect(moveSegmentUp(original, "first")).toBe(original);
    });

    it("ungroups a nested segment immediately after its top-level ancestor", () => {
        const original = makeSegments();
        const [first, second] = original[0].children;
        const grouped = groupIntoPreviousSibling(original, "second");
        const ungrouped = ungroupToTopLevel(grouped, "second");

        expect(first.children).toHaveLength(0);
        expect(grouped[0].children[0].children[0]).toBe(second);
        expect(ungrouped[0].children).toEqual([first]);
        expect(ungrouped[1]).toBe(second);
        expect(ungrouped[2]).toBe(original[1]);
        expect(ungroupToTopLevel(original, "group")).toBe(original);
    });
});
