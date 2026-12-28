import SegmentPayload from "../../models/segmentPayload";

type SegmentPath = {
    root: SegmentPayload[];
    topIndex: number;
    siblings: SegmentPayload[];
    index: number;
};

/**
 * Copy only the arrays and ancestors along the path to the segment.
 * Callers can edit root and siblings, but must replace shared nodes before changing them.
 */
export function copySegmentPath(list: SegmentPayload[], id: string): SegmentPath | null {
    for (let i = 0; i < list.length; i++) {
        const segment = list[i];
        if (segment.id === id) {
            const siblings = list.slice();
            return { root: siblings, topIndex: i, siblings, index: i };
        }

        if (!segment.children?.length) continue;

        const found = copySegmentPath(segment.children, id);
        if (found) {
            const root = list.slice();
            root[i] = { ...segment, children: found.root };
            return { ...found, root, topIndex: i };
        }
    }

    return null;
}
