import SegmentPayload from "../../models/segmentPayload";
import { copySegmentPath } from "./segmentLookup";

export function moveSegmentUp(list: SegmentPayload[], id: string): SegmentPayload[] {
    const found = copySegmentPath(list, id);
    if (!found) return list;

    const { root, siblings, index } = found;

    if (index <= 0) {
        return list;
    }

    [siblings[index - 1], siblings[index]] = [siblings[index], siblings[index - 1]];

    return root;
}

export function moveSegmentDown(list: SegmentPayload[], id: string): SegmentPayload[] {
    const found = copySegmentPath(list, id);
    if (!found) return list;

    const { root, siblings, index } = found;

    if (index >= siblings.length - 1) {
        return list;
    }

    [siblings[index], siblings[index + 1]] = [siblings[index + 1], siblings[index]];

    return root;
}
