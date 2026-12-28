import SegmentPayload from "../../models/segmentPayload";

export function addTime(total: number, value: number): number {
    return value < 0 ? total : total + value;
}

// A group has a time only when every child has that comparison.
function sumChildren(children: SegmentPayload[], field: "average" | "pb" | "gold") {
    let sum = 0;
    for (const child of children) {
        if (child[field] < 0) return -1;
        sum += child[field];
    }
    return sum;
}

export function withParentTimes(segments: SegmentPayload[]): SegmentPayload[] {
    return segments.map((segment) => {
        if (!segment.children.length) return segment;
        const children = withParentTimes(segment.children);
        return {
            ...segment,
            children,
            average: sumChildren(children, "average"),
            pb: sumChildren(children, "pb"),
            gold: sumChildren(children, "gold"),
        };
    });
}
