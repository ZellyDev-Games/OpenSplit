import SegmentPayload from "../../models/segmentPayload";
import { copySegmentPath } from "./segmentLookup";

export function groupIntoPreviousSibling(list: SegmentPayload[], id: string): SegmentPayload[] {
    const found = copySegmentPath(list, id);
    if (!found) {
        return list;
    }

    const { root, siblings, index } = found;

    if (index <= 0) {
        return list;
    }

    const node = siblings[index];
    const previous = siblings[index - 1];

    siblings.splice(index, 1);

    siblings[index - 1] = { ...previous, children: [...previous.children, node] };

    return root;
}

export function ungroupToTopLevel(list: SegmentPayload[], id: string): SegmentPayload[] {
    const found = copySegmentPath(list, id);
    if (!found) {
        return list;
    }

    const { root, siblings, index, topIndex } = found;

    if (siblings === root) {
        return list;
    }

    const [node] = siblings.splice(index, 1);
    root.splice(topIndex + 1, 0, node);

    return root;
}
