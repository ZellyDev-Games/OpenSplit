import SegmentPayload from "../../models/segmentPayload";
import { copySegmentPath } from "./segmentLookup";

/** Copy only the path to the edited segment. Returning null removes it. */
export function updateSegmentRecursive(
    segments: SegmentPayload[],
    id: string,
    updater: (segment: SegmentPayload) => SegmentPayload | null,
): SegmentPayload[] {
    const found = copySegmentPath(segments, id);
    if (!found) return segments;

    const { root, siblings, index } = found;
    const updated = updater(siblings[index]);
    if (updated === siblings[index]) return segments;

    if (updated === null) {
        siblings.splice(index, 1);
    } else {
        siblings[index] = updated;
    }

    return root;
}
