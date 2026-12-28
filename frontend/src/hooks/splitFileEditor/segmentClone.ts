import SegmentPayload from "../../models/segmentPayload";

/** SegmentPayload also constructs each descendant. */
export function cloneSegments(list: SegmentPayload[]): SegmentPayload[] {
    return list.map((segment) => new SegmentPayload(segment));
}
